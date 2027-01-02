import {
	NO_DELAY_USER_EVENT,
	render,
	screen,
	userEvent,
	waitFor,
} from 'tests/test-utils';
import * as collectorsApi from 'api/collectors';
import { USER_ROLES } from 'types/roles';

import RotateTokenDialog from '../components/ClustersTab/RotateTokenDialog';
import ClustersTab from '../components/ClustersTab/ClustersTab';
import CollectorPage from '../components/CollectorPage/CollectorPage';
import OverviewTab from '../components/OverviewTab/OverviewTab';
import ReviewPage from '../components/ReviewPage/ReviewPage';
import RolloutOptionsDialog from '../components/ReviewPage/RolloutOptionsDialog';
import {
	buildReadyFleetAlerts,
	describeHealth,
	summarizeClusterTelemetry,
	worstClusterHealth,
} from '../fleet/health';
import {
	extractLabelSuggestions,
	matchesClusterQuery,
	matchesCollectorQuery,
	parseFleetQuery,
} from '../fleet/querySyntax';
import { describeRollout } from '../review/rounds';
import { cluster, collector, telemetry, version } from './fixtures';

jest.mock('api/collectors');

const api = jest.mocked(collectorsApi);

describe('PR D fleet health, rollouts, query syntax, and OpAMP controls', () => {
	const user = userEvent.setup(NO_DELAY_USER_EVENT);

	beforeEach(() => {
		jest.resetAllMocks();
		api.listClusters.mockResolvedValue([cluster]);
		api.getCluster.mockResolvedValue({ ...cluster, collectors: [collector] });
		api.getTelemetry.mockResolvedValue(telemetry);
		api.listPipelines.mockResolvedValue([]);
		api.listClusterVersions.mockResolvedValue([version]);
		api.getClusterChanges.mockResolvedValue({
			fromVersion: 1,
			toVersion: 2,
			changes: [],
			revision: 'rev-1',
			rounds: [1, 2],
		});
		api.checkRestorePreflight.mockResolvedValue({
			ok: true,
			version: 1,
			missingSecrets: [],
		});
	});

	it('parses Bindplane-style query syntax tokens and negations', () => {
		const query = parseFleetQuery(
			'status:error,disconnected platform:linux -version:0.167.0 ephemeral:true prod',
		);
		expect(query.tokens).toHaveLength(4);
		expect(query.terms).toEqual(['prod']);

		const matchingCollector: collectorsApi.CollectorInstance = {
			...collector,
			state: 'disconnected',
			version: '0.166.0',
			ephemeral: true,
			details: { ...collector.details, os: 'linux' },
		};
		expect(matchesCollectorQuery(matchingCollector, cluster, query)).toBe(true);
		expect(
			matchesCollectorQuery(
				{ ...matchingCollector, version: '0.167.0' },
				cluster,
				query,
			),
		).toBe(false);
		expect(
			matchesClusterQuery(
				{
					...cluster,
					health: { state: 'warning', destinationState: 'warning', reasons: [] },
				},
				parseFleetQuery('health:warning label:env=prod'),
			),
		).toBe(false);
	});

	it('extracts autocomplete labels strictly from real clusters and collectors', () => {
		const suggestions = extractLabelSuggestions(
			[{ ...cluster, labels: { region: 'eu', env: 'prod' } }],
			[{ ...collector, labels: { env: 'canary', role: 'gateway' } }],
		);
		expect(suggestions.keys).toEqual(['env', 'region', 'role']);
		expect(suggestions.valuesByKey.env).toEqual(['canary', 'prod']);
		expect(suggestions.valuesByKey.region).toEqual(['eu']);
		expect(suggestions.valuesByKey.role).toEqual(['gateway']);
	});

	it('computes per-cluster telemetry summaries and ready alert links', () => {
		const summary = summarizeClusterTelemetry('c1', [
			{
				instanceUid: 'u1',
				clusterId: 'c1',
				cpu: 0.2,
				memoryBytes: 100,
				queueBytes: 90,
				queueCapacity: 100,
				received: 100,
				sent: 98,
				failed: 2,
			},
			{
				instanceUid: 'u2',
				clusterId: 'c2',
				cpu: 0.1,
				memoryBytes: 50,
				queueBytes: 0,
				queueCapacity: 100,
				received: 100,
				sent: 100,
				failed: 0,
			},
		]);
		expect(summary.dropRatePercent).toBe(2);
		expect(summary.queuePeakPercent).toBe(90);
		expect(
			describeHealth({ state: 'error', destinationState: 'error', reasons: [] }),
		).toEqual({
			label: 'Error',
			color: 'danger',
		});
		expect(
			worstClusterHealth([
				{
					...cluster,
					health: { state: 'healthy', destinationState: 'healthy', reasons: [] },
				},
				{
					...cluster,
					id: 'c2',
					health: { state: 'warning', destinationState: 'warning', reasons: [] },
				},
			]),
		).toBe('warning');

		const alerts = buildReadyFleetAlerts();
		expect(alerts).toHaveLength(3);
		expect(alerts[0].href).toContain('/alerts/new?');
		expect(alerts[0].href).toContain('otelcol_exporter_send_failed');
	});

	it('renders per-cluster health cards and ready fleet alerts on OverviewTab', async () => {
		render(
			<OverviewTab
				clusters={[
					{
						...cluster,
						health: {
							state: 'warning',
							destinationState: 'warning',
							dropRatePercent: 0.4,
							queuePeakPercent: 92,
							reasons: [
								{
									component: 'destination',
									state: 'warning',
									message: 'SigNoz exporter dropped 0.4% of data (queue peak 92%).',
								},
							],
						},
					},
				]}
				isAdmin
			/>,
		);
		expect(
			await screen.findByTestId(`health-card-${cluster.name}`),
		).toHaveTextContent('0.4% dropped');
		expect(screen.getByTestId('ready-fleet-alerts')).toBeInTheDocument();
		expect(screen.getByTestId('ready-alert-export-failures')).toBeInTheDocument();
	});

	it('supports rotating a token with an overlap grace period', async () => {
		api.rotateClusterToken.mockResolvedValue({
			...cluster,
			token: 'sgz_col_new_token',
		});
		render(<RotateTokenDialog cluster={cluster} onClose={jest.fn()} />);

		await user.click(screen.getByTestId('rotate-token-confirm'));
		await waitFor(() =>
			expect(api.rotateClusterToken).toHaveBeenCalledWith(cluster.id, 24),
		);
		expect(
			await screen.findByText(/remains accepted for 24h/),
		).toBeInTheDocument();
	});

	it('sends OpAMP restart from CollectorPage and displays status tags', async () => {
		api.restartCollector.mockResolvedValue(undefined);
		api.getCluster.mockResolvedValue({
			...cluster,
			collectors: [
				{
					...collector,
					state: 'connected',
					ephemeral: true,
					drifted: true,
					incompatible: true,
					missingComponents: ['processors/log_dedup'],
					labels: { tier: 'edge' },
				},
			],
		});
		render(
			<CollectorPage cluster={cluster} uid={collector.instanceUid} isAdmin />,
		);

		expect(await screen.findByText('Ephemeral')).toBeInTheDocument();
		expect(screen.getByText('Drifted')).toBeInTheDocument();
		expect(screen.getByText('Incompatible')).toBeInTheDocument();
		expect(screen.getByText('processors/log_dedup')).toBeInTheDocument();

		await user.click(screen.getByTestId('collector-restart'));
		await waitFor(() =>
			expect(api.restartCollector).toHaveBeenCalledWith(
				cluster.id,
				collector.instanceUid,
			),
		);
	});

	it('blocks restore when preflight reports missing secrets and controls active rollouts', async () => {
		api.checkRestorePreflight.mockResolvedValue({
			ok: false,
			version: 1,
			missingSecrets: ['prom-token'],
		});
		render(<ReviewPage cluster={cluster} version={1} isAdmin />, undefined, {
			role: USER_ROLES.ADMIN,
		});

		expect(
			await screen.findByTestId('restore-preflight-warning'),
		).toHaveTextContent('prom-token');
		expect(screen.getByTestId('restore-version')).toHaveAttribute(
			'aria-disabled',
			'true',
		);

		const stagedCluster: collectorsApi.CollectorCluster = {
			...cluster,
			configVersion: 2,
			rollout: {
				total: 3,
				applied: 1,
				failed: 0,
				waiting: 2,
				stopped: false,
				currentStage: 0,
				stages: [
					{
						name: 'canary',
						total: 1,
						applied: 1,
						failed: 0,
						waiting: 0,
						active: true,
						completed: false,
					},
					{
						name: 'Remaining',
						total: 2,
						applied: 0,
						failed: 0,
						waiting: 2,
						active: false,
						completed: false,
					},
				],
			},
		};
		api.pauseRollout.mockResolvedValue(stagedCluster);
		api.continueRolloutStage.mockResolvedValue(stagedCluster);
		render(<ReviewPage cluster={stagedCluster} isAdmin />, undefined, {
			role: USER_ROLES.ADMIN,
		});

		expect(await screen.findByTestId('rollout-stages')).toHaveTextContent(
			'canary (active)',
		);
		await user.click(screen.getByTestId('rollout-pause'));
		await waitFor(() =>
			expect(api.pauseRollout).toHaveBeenCalledWith(cluster.id),
		);
		await user.click(screen.getByTestId('rollout-continue'));
		await waitFor(() =>
			expect(api.continueRolloutStage).toHaveBeenCalledWith(cluster.id),
		);
		expect(
			describeRollout({
				total: 3,
				applied: 1,
				failed: 0,
				waiting: 2,
				stopped: true,
				paused: true,
			}),
		).toContain('Rollout paused');
	});

	it('saves progressive rollout options using real autocomplete labels', async () => {
		api.updateClusterOptions.mockResolvedValue(cluster);
		render(
			<RolloutOptionsDialog
				cluster={{ ...cluster, labels: { env: 'prod' } }}
				clusters={[{ ...cluster, labels: { env: 'prod' } }]}
				collectors={[{ ...collector, labels: { tier: 'canary' } }]}
				onClose={jest.fn()}
			/>,
		);

		await user.click(screen.getByTestId('rollout-add-stage'));
		await user.type(screen.getByTestId('rollout-stage-name-0-field'), 'canary');
		await user.type(screen.getByTestId('rollout-stage-key-0-field'), 'tier');
		await user.type(screen.getByTestId('rollout-stage-value-0-field'), 'canary');
		await user.click(screen.getByRole('button', { name: 'Save' }));

		await waitFor(() =>
			expect(api.updateClusterOptions).toHaveBeenCalledWith(cluster.id, {
				healthOptions: {},
				rolloutOptions: {
					maxErrors: 0,
					stages: [{ name: 'canary', labels: { tier: 'canary' } }],
				},
			}),
		);
	});

	it('rejects invalid boolean tokens and excludes negated bare terms', () => {
		const invalidBool = parseFleetQuery('incompatible:maybe');
		expect(matchesCollectorQuery(collector, cluster, invalidBool)).toBe(false);

		const excluded = parseFleetQuery('-prod');
		expect(excluded.excludedTerms).toEqual(['prod']);
		expect(matchesClusterQuery({ ...cluster, name: 'prod-eu' }, excluded)).toBe(
			false,
		);
		expect(
			matchesClusterQuery({ ...cluster, name: 'staging-us' }, excluded),
		).toBe(true);
	});

	it('hides clusters excluded by a standalone negated term in ClustersTab', async () => {
		const staging: collectorsApi.CollectorCluster = {
			...cluster,
			id: 'c2',
			name: 'staging-us',
			collectors: [],
		};
		api.getCluster.mockImplementation(async (id) =>
			id === 'c1' ? { ...cluster, collectors: [collector] } : staging,
		);
		render(<ClustersTab clusters={[cluster, staging]} isAdmin />);
		expect(await screen.findByTestId('cluster-prod-eu')).toBeInTheDocument();
		expect(screen.getByTestId('cluster-staging-us')).toBeInTheDocument();

		await user.type(screen.getByTestId('search-collectors-field'), '-prod');
		await waitFor(() =>
			expect(screen.queryByTestId('cluster-prod-eu')).not.toBeInTheDocument(),
		);
		expect(screen.getByTestId('cluster-staging-us')).toBeInTheDocument();
	});

	it('preserves multi-label stages on save and hides rollout controls on historical review', async () => {
		api.updateClusterOptions.mockResolvedValue(cluster);
		render(
			<RolloutOptionsDialog
				cluster={{
					...cluster,
					rolloutOptions: {
						maxErrors: 0,
						stages: [
							{
								name: 'canary',
								labels: { env: 'prod', region: 'eu' },
							},
						],
					},
				}}
				clusters={[cluster]}
				onClose={jest.fn()}
			/>,
		);
		const maxErrorsInput = screen.getByTestId('rollout-max-errors-field');
		await user.clear(maxErrorsInput);
		await user.type(maxErrorsInput, '2');
		await user.click(screen.getByRole('button', { name: 'Save' }));
		await waitFor(() =>
			expect(api.updateClusterOptions).toHaveBeenCalledWith(cluster.id, {
				healthOptions: {},
				rolloutOptions: {
					maxErrors: 2,
					stages: [{ name: 'canary', labels: { env: 'prod', region: 'eu' } }],
				},
			}),
		);

		render(
			<ReviewPage
				cluster={{
					...cluster,
					rollout: {
						total: 3,
						applied: 1,
						failed: 0,
						waiting: 2,
						stopped: false,
						currentStage: 0,
						stages: [
							{
								name: 'canary',
								total: 1,
								applied: 1,
								failed: 0,
								waiting: 0,
								active: true,
								completed: false,
							},
							{
								name: 'Remaining',
								total: 2,
								applied: 0,
								failed: 0,
								waiting: 2,
								active: false,
								completed: false,
							},
						],
					},
				}}
				version={1}
				isAdmin
			/>,
			undefined,
			{ role: USER_ROLES.ADMIN },
		);
		expect(await screen.findByTestId('restore-version')).toBeInTheDocument();
		expect(screen.queryByTestId('rollout-controls')).not.toBeInTheDocument();
		expect(screen.queryByTestId('rollout-stages')).not.toBeInTheDocument();
	});

	it('rejects duplicate label keys within the same rollout stage', async () => {
		api.updateClusterOptions.mockResolvedValue(cluster);
		render(
			<RolloutOptionsDialog
				cluster={{
					...cluster,
					rolloutOptions: {
						maxErrors: 0,
						stages: [{ name: 'canary', labels: { env: 'prod' } }],
					},
				}}
				clusters={[cluster]}
				onClose={jest.fn()}
			/>,
		);
		await user.click(screen.getByTestId('rollout-stage-add-label-0'));
		await user.type(screen.getByTestId('rollout-stage-key-0-1-field'), 'env');
		await user.type(screen.getByTestId('rollout-stage-value-0-1-field'), 'stage');
		await user.click(screen.getByRole('button', { name: 'Save' }));
		expect(await screen.findByTestId('rollout-options-error')).toHaveTextContent(
			'duplicate label key "env"',
		);
		expect(api.updateClusterOptions).not.toHaveBeenCalled();
	});
});
