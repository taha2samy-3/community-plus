import {
	NO_DELAY_USER_EVENT,
	render,
	screen,
	userEvent,
	waitFor,
	within,
} from 'tests/test-utils';
import * as collectorsApi from 'api/collectors';
import { rest, server } from 'mocks-server/server';
import { USER_ROLES } from 'types/roles';

import ClustersTab from '../components/ClustersTab/ClustersTab';
import SecretsTab from '../components/SecretsTab/SecretsTab';
import SourcesTab from '../components/SourcesTab/SourcesTab';
import CollectorsPage from '../index';
import {
	cluster,
	collector,
	pipeline,
	preview,
	secret,
	source,
	status,
	telemetry,
	version,
} from './fixtures';

jest.mock('api/collectors');

const api = jest.mocked(collectorsApi);

const open = (query = '', role: string = USER_ROLES.ADMIN): void => {
	render(<CollectorsPage />, undefined, { role, initialRoute: `/?${query}` });
};

describe('Collectors', () => {
	const user = userEvent.setup(NO_DELAY_USER_EVENT);

	beforeEach(() => {
		jest.resetAllMocks();
		api.listClusters.mockResolvedValue([cluster]);
		api.listSources.mockResolvedValue([source]);
		api.listSecrets.mockResolvedValue([secret]);
		api.getSourceStatus.mockResolvedValue(status);
		api.getCluster.mockResolvedValue(cluster);
		api.getTelemetry.mockResolvedValue(telemetry);
		api.listPipelines.mockResolvedValue([]);
		api.listBundles.mockResolvedValue([]);
		api.listClusterVersions.mockResolvedValue([version]);
	});

	it('does not ask for secrets or offer changes to a viewer', async () => {
		open('tab=clusters', USER_ROLES.VIEWER);

		expect(await screen.findByTestId('cluster-prod-eu')).toBeInTheDocument();
		expect(screen.queryByTestId('add-cluster')).not.toBeInTheDocument();
		expect(screen.queryByTestId('cluster-menu-prod-eu')).not.toBeInTheDocument();
		expect(api.listSecrets).not.toHaveBeenCalled();
	});

	it('shows how many records each pipeline dropped', async () => {
		api.listPipelines.mockImplementation(async (signal) =>
			signal === 'logs' ? [pipeline] : [],
		);
		open();

		const flow = await screen.findByTestId('flow-logs');
		await waitFor(() => expect(flow).toHaveTextContent('checkout600'));
		expect(screen.getByTestId('flow-traces')).toHaveTextContent('No spans went');
	});

	it('adds a cluster with what it reads, and gives the command once', async () => {
		const added = {
			...cluster,
			id: 'c2',
			name: 'staging',
			token: 'sgz_col_once',
		};
		api.createCluster.mockResolvedValue(added);
		api.applyClusterConfig.mockResolvedValue(version);
		api.createSource.mockImplementation(async ({ kind }) => {
			if (kind === 'kubernetes_events') {
				throw new Error('refused');
			}
			return source;
		});
		open('view=add');

		await user.click(await screen.findByTestId('cluster-name-field'));
		await user.paste('staging');
		await user.click(screen.getByTestId('cluster-labels-field'));
		await user.paste('region=eu\nteam=infra');
		await user.click(screen.getByTestId('collect-kubernetes_logs'));
		await user.click(screen.getByTestId('create-cluster'));

		expect(await screen.findByTestId('install-command')).toHaveTextContent(
			'Authorization: Bearer sgz_col_once',
		);
		expect(api.createCluster.mock.calls[0][0]).toStrictEqual({
			name: 'staging',
			dataEndpoint: 'http://host.docker.internal:4318',
			labels: { region: 'eu', team: 'infra' },
		});
		expect(api.createSource.mock.calls.map(([{ kind }]) => kind)).toStrictEqual([
			'kubernetes_metrics',
			'kubernetes_events',
			'kubernetes_cluster_metrics',
		]);
		expect(api.applyClusterConfig).toHaveBeenCalledWith('c2');
		expect(screen.getByTestId('install-failed-sources')).toHaveTextContent(
			'Cluster events',
		);
	});

	it('does not give a command for a port that cannot be used', async () => {
		api.getCluster.mockResolvedValue({ ...cluster, collectors: [collector] });
		open('view=add&cluster=c1');

		await user.click(await screen.findByTestId('platform-docker'));
		await user.click(screen.getByTestId('cluster-token-field'));
		await user.paste('sgz_col_saved');
		const command = await screen.findByTestId('install-command');
		// Another collector of the cluster reads the addresses already.
		expect(command).toHaveTextContent('role=machine');

		const port = screen.getByTestId('install-http-port-field');
		await user.clear(port);
		await user.paste('99999');
		expect(screen.queryByTestId('install-command')).not.toBeInTheDocument();
	});

	it('shows why a collector refused its settings', async () => {
		api.getCluster.mockResolvedValue({
			...cluster,
			collectors: [
				{ ...collector, configState: 'failed', configError: 'unknown receiver' },
			],
		});
		open('view=collector&cluster=c1&collector=uid-1');

		expect(await screen.findByTestId('collector-problem')).toHaveTextContent(
			'unknown receiver',
		);
	});

	it('finds a collector by its host', async () => {
		api.getCluster.mockResolvedValue({
			...cluster,
			collectors: [
				collector,
				{
					...collector,
					id: 'i2',
					instanceUid: 'uid-2',
					details: { role: 'machine', host: 'web-01' },
				},
			],
		});
		render(<ClustersTab clusters={[cluster]} isAdmin />);

		expect(await screen.findByTestId('collector-uid-2')).toBeInTheDocument();
		await user.type(screen.getByTestId('search-collectors-field'), 'db-');
		expect(screen.getByTestId('collector-uid-1')).toBeInTheDocument();
		expect(screen.queryByTestId('collector-uid-2')).not.toBeInTheDocument();
	});

	it('shows what changes before it applies', async () => {
		api.listClusters.mockResolvedValue([{ ...cluster, unappliedChanges: true }]);
		api.getClusterChanges.mockResolvedValue({
			fromVersion: 1,
			toVersion: 0,
			rounds: [1, 1],
			revision: 'r1',
			changes: [
				{
					kind: 'pipeline',
					action: 'changed',
					signal: 'logs',
					name: 'checkout',
					before: { steps: [{ type: 'parse', format: 'json' }] },
					after: {
						steps: [
							{ type: 'parse', format: 'json' },
							{ type: 'mask', data: ['email'] },
						],
					},
				},
			],
		});
		api.applyClusterConfig.mockResolvedValue({ ...version, version: 2 });
		open('view=review&cluster=c1');

		const changes = await screen.findByTestId('version-changes');
		expect(changes).toHaveTextContent('Logs pipeline checkout');
		expect(changes).toHaveTextContent('+Maskemail');
		expect(api.applyClusterConfig).not.toHaveBeenCalled();

		await user.click(screen.getByTestId('apply-changes'));
		await waitFor(() =>
			expect(api.applyClusterConfig).toHaveBeenCalledWith('c1', 'r1'),
		);
	});

	it('says that it cannot know every alert, and shows a failed estimate', async () => {
		api.listClusters.mockResolvedValue([{ ...cluster, unappliedChanges: true }]);
		api.listPipelines.mockResolvedValue([pipeline]);
		api.previewPipeline.mockRejectedValue(new Error('too much data'));
		server.use(
			rest.get('http://localhost/api/v3/rules', (_req, res, ctx) =>
				res(ctx.status(500)),
			),
		);
		api.getClusterChanges.mockResolvedValue({
			fromVersion: 1,
			toVersion: 0,
			rounds: [1],
			revision: 'r1',
			changes: [
				{
					kind: 'pipeline',
					action: 'changed',
					signal: 'logs',
					name: 'checkout',
					before: { steps: [] },
					after: { steps: [{ type: 'mask', data: ['email'] }] },
				},
			],
		});
		open('view=review&cluster=c1');

		expect(await screen.findByTestId('no-pipeline-effect')).toHaveTextContent(
			'too much data',
		);
		expect(await screen.findByTestId('unknown-alerts')).toHaveTextContent(
			'could not be loaded',
		);
	});

	it('keeps unsaved changes of a pipeline when another tab is opened', async () => {
		api.listPipelines.mockResolvedValue([pipeline]);
		api.previewPipeline.mockResolvedValue(preview);
		open('tab=pipelines&pipeline=p1');

		await user.type(await screen.findByTestId('pipeline-name-field'), '2');
		await user.click(screen.getByTestId('pipelines-signal-button-metrics'));
		await user.click(await screen.findByTestId('leave-pipeline-cancel'));
		await user.click(screen.getByTestId('collectors-tabs-item-sources'));
		await user.click(await screen.findByTestId('leave-pipeline-cancel'));
		expect(screen.getByTestId('pipeline-name-field')).toHaveValue('checkout2');

		await user.click(screen.getByTestId('collectors-tabs-item-sources'));
		await user.click(await screen.findByTestId('leave-pipeline-confirm'));
		expect(await screen.findByTestId('source-payments')).toBeInTheDocument();
	});

	it('goes back to an older version only from its review', async () => {
		api.getClusterChanges.mockResolvedValue({
			fromVersion: 3,
			toVersion: 1,
			rounds: [1],
			revision: 'r1',
			changes: [],
		});
		api.restoreClusterVersion.mockResolvedValue({ ...version, version: 4 });
		open('view=review&cluster=c1&version=1');

		await user.click(await screen.findByTestId('restore-version'));
		await waitFor(() =>
			expect(api.restoreClusterVersion).toHaveBeenCalledWith('c1', 1),
		);
		expect(api.getClusterChanges).toHaveBeenCalledWith('c1', 1);
	});

	it('keeps the confirmation open when a delete fails', async () => {
		api.deleteCluster.mockRejectedValue(new Error('still in use'));
		render(<ClustersTab clusters={[cluster]} isAdmin />);

		await user.click(screen.getByTestId('cluster-menu-prod-eu'));
		await user.click(await screen.findByTestId('delete-cluster-prod-eu'));
		await user.click(screen.getByTestId('delete-cluster-confirm'));
		expect(await screen.findByTestId('delete-cluster-error')).toHaveTextContent(
			'still in use',
		);
	});

	it('shows the state of a source and the values that arrived', async () => {
		render(<SourcesTab sources={[source]} clusters={[cluster]} isAdmin />);
		await waitFor(() =>
			expect(screen.getByTestId('source-state-payments')).toHaveTextContent(
				'1/1 up',
			),
		);

		await user.click(screen.getByTestId('source-toggle-payments'));
		const samples = await screen.findByTestId('sample-metrics-table');
		expect(within(samples).getByText('http_requests_total')).toBeInTheDocument();
		expect(within(samples).getByText('152')).toBeInTheDocument();
	});

	it('edits a source without losing the fields that the form does not show', async () => {
		api.updateSource.mockResolvedValue(source);
		render(
			<SourcesTab
				sources={[source]}
				clusters={[cluster]}
				secrets={[secret]}
				isAdmin
			/>,
		);

		await user.click(screen.getByTestId('edit-source-payments'));
		const targets = screen.getByTestId('source-targets-field');
		await user.clear(targets);
		await user.click(targets);
		await user.paste('payments-v2:9090');
		await user.click(screen.getByTestId('collectors-form-submit'));

		await waitFor(() =>
			expect(api.updateSource).toHaveBeenCalledWith('s1', {
				name: 'payments',
				enabled: true,
				clusterIds: ['c1'],
				spec: { ...source.spec, targets: ['payments-v2:9090'] },
			}),
		);
	});

	it('turns a source off', async () => {
		api.updateSource.mockResolvedValue({ ...source, enabled: false });
		// Somebody else added a cluster after this page was loaded.
		api.listSources.mockResolvedValue([{ ...source, clusterIds: ['c1', 'c2'] }]);
		render(<SourcesTab sources={[source]} clusters={[cluster]} isAdmin />);

		await user.click(screen.getByTestId('source-enabled-payments'));
		await waitFor(() =>
			expect(api.updateSource).toHaveBeenCalledWith(
				's1',
				expect.objectContaining({
					enabled: false,
					spec: source.spec,
					clusterIds: ['c1', 'c2'],
				}),
			),
		);
	});

	it('replaces a secret and keeps one that is in use', async () => {
		api.replaceSecret.mockResolvedValue(secret);
		render(<SecretsTab secrets={[secret]} />);
		expect(screen.getByTestId('delete-secret-payments-token')).toHaveAttribute(
			'aria-disabled',
			'true',
		);

		await user.click(screen.getByTestId('replace-secret-payments-token'));
		await user.click(screen.getByTestId('secret-value-field'));
		await user.paste('new-value');
		await user.click(screen.getByTestId('collectors-form-submit'));
		await waitFor(() =>
			expect(api.replaceSecret).toHaveBeenCalledWith('sec1', 'new-value'),
		);
	});
});
