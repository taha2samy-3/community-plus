import {
	NO_DELAY_USER_EVENT,
	render,
	screen,
	userEvent,
	waitFor,
	within,
} from 'tests/test-utils';
import * as collectorsApi from 'api/collectors';
import { USER_ROLES } from 'types/roles';

import ClustersTab from '../components/ClustersTab/ClustersTab';
import SecretsTab from '../components/SecretsTab/SecretsTab';
import SourcesTab from '../components/SourcesTab/SourcesTab';
import CollectorsPage from '../index';
import { cluster, secret, source, status, version } from './fixtures';

jest.mock('api/collectors');

const api = jest.mocked(collectorsApi);

describe('Collectors', () => {
	const user = userEvent.setup(NO_DELAY_USER_EVENT);

	beforeEach(() => {
		jest.resetAllMocks();
		api.listClusters.mockResolvedValue([cluster]);
		api.listSources.mockResolvedValue([source]);
		api.listSecrets.mockResolvedValue([secret]);
		api.getSourceStatus.mockResolvedValue(status);
		api.getCluster.mockResolvedValue(cluster);
		api.listClusterVersions.mockResolvedValue([version]);
	});

	it('does not ask for secrets or offer changes to a viewer', async () => {
		render(<CollectorsPage />, undefined, { role: USER_ROLES.VIEWER });

		expect(await screen.findByTestId('cluster-prod-eu')).toBeInTheDocument();
		expect(screen.queryByTestId('add-cluster')).not.toBeInTheDocument();
		expect(
			screen.queryByTestId('delete-cluster-prod-eu'),
		).not.toBeInTheDocument();
		expect(api.listSecrets).not.toHaveBeenCalled();
	});

	it('keeps the token of a new cluster on screen while the list reloads', async () => {
		api.createCluster.mockResolvedValue({
			...cluster,
			id: 'c2',
			name: 'staging',
			token: 'sgz_col_once',
		});
		render(<CollectorsPage />, undefined, { role: USER_ROLES.ADMIN });

		await user.click(await screen.findByTestId('add-cluster'));
		await user.click(screen.getByTestId('cluster-name-field'));
		await user.paste('staging');
		await user.click(screen.getByTestId('cluster-labels-field'));
		await user.paste('region=eu\nteam=infra');
		await user.click(screen.getByTestId('collectors-form-submit'));

		const dialog = await screen.findByTestId('install-dialog');
		await waitFor(() => expect(api.listClusters).toHaveBeenCalledTimes(2));
		expect(api.createCluster.mock.calls[0][0]).toMatchObject({
			name: 'staging',
			labels: { region: 'eu', team: 'infra' },
		});
		expect(within(dialog).getByTestId('code-block-container')).toHaveTextContent(
			'SIGNOZ_CLUSTER_TOKEN=sgz_col_once',
		);
		expect(within(dialog).getByTestId('code-block-container')).toHaveTextContent(
			'SIGNOZ_URL=http://host.docker.internal',
		);
		expect(api.createCluster.mock.calls[0][0].dataEndpoint).toBe(
			'http://host.docker.internal:4318',
		);

		const httpPort = within(dialog).getByTestId('install-http-port-field');
		expect(httpPort).toHaveValue('14318');
		await user.clear(httpPort);
		await user.paste('99999');
		expect(
			within(dialog).queryByTestId('code-block-container'),
		).not.toBeInTheDocument();
		await user.clear(httpPort);
		await user.paste('24318');
		expect(within(dialog).getByTestId('code-block-container')).toHaveTextContent(
			'127.0.0.1:24318:4318',
		);
	});

	it('offers to apply only when something changed', async () => {
		api.applyClusterConfig.mockResolvedValue({ ...version, version: 2 });
		const { rerender } = render(<ClustersTab clusters={[cluster]} isAdmin />);
		expect(screen.queryByTestId('apply-prod-eu')).not.toBeInTheDocument();

		rerender(
			<ClustersTab clusters={[{ ...cluster, unappliedChanges: true }]} isAdmin />,
		);
		await user.click(screen.getByTestId('apply-prod-eu'));
		await waitFor(() =>
			expect(api.applyClusterConfig).toHaveBeenCalledWith('c1'),
		);
	});

	it('offers an admin to retry settings that failed', async () => {
		const failed = { ...cluster, configState: 'failed' as const };
		api.applyClusterConfig.mockResolvedValue({ ...version, version: 2 });
		const { rerender } = render(
			<ClustersTab clusters={[failed]} isAdmin={false} />,
		);
		expect(screen.queryByTestId('apply-prod-eu')).not.toBeInTheDocument();

		rerender(<ClustersTab clusters={[failed]} isAdmin />);
		expect(screen.getByTestId('apply-prod-eu')).toHaveTextContent('Retry');
		await user.click(screen.getByTestId('apply-prod-eu'));
		await waitFor(() =>
			expect(api.applyClusterConfig).toHaveBeenCalledWith('c1'),
		);
	});

	it('shows why a collector refused its settings', async () => {
		api.getCluster.mockResolvedValue({
			...cluster,
			collectors: [
				{
					id: 'i1',
					clusterId: 'c1',
					instanceUid: '019a0000-0000-7000-8000-000000000001',
					version: '0.167.0',
					state: 'connected',
					lastSeenAt: '2027-01-01T00:00:00Z',
					lastError: '',
					configHash: 'delivered-hash',
					configVersion: 7,
					configState: 'failed',
					configError: 'unknown receiver',
				},
			],
		});
		render(<ClustersTab clusters={[cluster]} isAdmin />);

		await user.click(screen.getByTestId('cluster-toggle-prod-eu'));
		const table = await screen.findByTestId('collectors-table');
		expect(within(table).getByText('unknown receiver')).toBeInTheDocument();
		expect(within(table).getByText('v7')).toBeInTheDocument();
	});

	it('asks before it restores an older version', async () => {
		api.listClusterVersions.mockResolvedValue([
			{ ...version, id: 'v2', version: 2 },
			version,
		]);
		api.restoreClusterVersion.mockResolvedValue({ ...version, version: 3 });
		render(<ClustersTab clusters={[cluster]} isAdmin />);

		await user.click(screen.getByTestId('cluster-toggle-prod-eu'));
		await user.click(await screen.findByTestId('restore-v1'));
		expect(api.restoreClusterVersion).not.toHaveBeenCalled();
		expect(screen.queryByTestId('restore-v2')).not.toBeInTheDocument();

		await user.click(screen.getByTestId('restore-version-confirm'));
		await waitFor(() =>
			expect(api.restoreClusterVersion).toHaveBeenCalledWith('c1', 1),
		);
	});

	it('keeps the confirmation open when a delete fails', async () => {
		api.deleteCluster.mockRejectedValue(new Error('still in use'));
		render(<ClustersTab clusters={[cluster]} isAdmin />);

		await user.click(screen.getByTestId('delete-cluster-prod-eu'));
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
		render(<SourcesTab sources={[source]} clusters={[cluster]} isAdmin />);

		await user.click(screen.getByTestId('source-enabled-payments'));
		await waitFor(() =>
			expect(api.updateSource).toHaveBeenCalledWith(
				's1',
				expect.objectContaining({ enabled: false, spec: source.spec }),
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
