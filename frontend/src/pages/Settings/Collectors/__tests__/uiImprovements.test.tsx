import {
	NO_DELAY_USER_EVENT,
	render,
	screen,
	userEvent,
	waitFor,
} from 'tests/test-utils';
import * as collectorsApi from 'api/collectors';
import { USER_ROLES } from 'types/roles';

import ClusterFormDialog from '../components/ClustersTab/ClusterFormDialog';
import PipelinesTab from '../components/PipelinesTab/PipelinesTab';
import SecretsTab from '../components/SecretsTab/SecretsTab';
import SourcesTab from '../components/SourcesTab/SourcesTab';
import CollectorsPage from '../index';
import { countYamlDiffChanges, diffYamlLines } from '../review/yamlDiff';
import { matchesSourceFilter } from '../sources/filter';
import {
	defaultScrapeInterval,
	resetSourceValuesForKind,
	toSourceFormValues,
} from '../sources/form';
import {
	cluster,
	collector,
	secret,
	source,
	status,
	telemetry,
	version,
} from './fixtures';

jest.mock('api/collectors');

const api = jest.mocked(collectorsApi);

describe('Collectors UI/UX helpers and fixes', () => {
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
		api.listClusterVersions.mockResolvedValue([version]);
	});

	it('computes line-by-line YAML diffs cleanly', () => {
		const diff = diffYamlLines(
			'processors:\n  batch: {}\n',
			'processors:\n  batch:\n    send_batch_max_size: 10000\n',
		);
		const counts = countYamlDiffChanges(diff);
		expect(counts).toEqual({ added: 2, removed: 1 });
	});

	it('filters sources by free text and Bindplane-style tokens', () => {
		const pgSource: collectorsApi.CollectorSource = {
			...source,
			id: 's2',
			kind: 'postgresql',
			name: 'orders-db',
			enabled: false,
			spec: { targets: ['pg.internal:5432'] },
		};
		expect(matchesSourceFilter(pgSource, [cluster], 'cluster:prod')).toBe(true);
		expect(matchesSourceFilter(pgSource, [cluster], 'kind:postgresql')).toBe(
			true,
		);
		expect(matchesSourceFilter(pgSource, [cluster], 'state:off')).toBe(true);
		expect(matchesSourceFilter(pgSource, [cluster], 'state:on')).toBe(false);
		expect(matchesSourceFilter(pgSource, [cluster], '-kind:prometheus')).toBe(
			true,
		);
	});

	it('resets incompatible source fields and default interval when changing kind', () => {
		const promValues = toSourceFormValues(source, ['c1']);
		expect(promValues.scrapeInterval).toBe('30s');
		expect(defaultScrapeInterval('postgresql')).toBe('60s');

		const next = resetSourceValuesForKind(promValues, 'postgresql');
		expect(next.kind).toBe('postgresql');
		expect(next.name).toBe(source.name);
		expect(next.clusterIds).toEqual(['c1']);
		expect(next.scrapeInterval).toBe('60s');
		expect(next.targets).toBe('');
		expect(next.secretName).toBe('');
	});

	it('shows the ApplyBar across tabs when a cluster has unapplied changes', async () => {
		api.listClusters.mockResolvedValue([{ ...cluster, unappliedChanges: true }]);
		render(<CollectorsPage />, undefined, {
			role: USER_ROLES.ADMIN,
			initialRoute: '/?tab=sources',
		});

		expect(await screen.findByTestId('pipelines-apply-bar')).toBeInTheDocument();
		expect(screen.getByTestId('pipelines-review-prod-eu')).toHaveAttribute(
			'href',
			expect.stringContaining('from=sources'),
		);
	});

	it('hides the SigNoz logs pipelines link on metrics and traces tabs', () => {
		render(<PipelinesTab />, undefined, {
			role: USER_ROLES.ADMIN,
			initialRoute: '/?tab=pipelines&signal=metrics',
		});
		expect(screen.queryByTestId('open-log-pipelines')).not.toBeInTheDocument();
	});

	it('shows YAML diff toggle on ReviewPage when fromYaml differs from toYaml', async () => {
		api.getClusterChanges.mockResolvedValue({
			fromVersion: 1,
			toVersion: 0,
			rounds: [1],
			revision: 'rev1',
			changes: [],
			fromYaml: 'processors:\n  batch: {}\n',
			toYaml: 'processors:\n  batch:\n    send_batch_max_size: 10000\n',
		});
		render(<CollectorsPage />, undefined, {
			role: USER_ROLES.ADMIN,
			initialRoute: '/?view=review&cluster=c1&from=sources',
		});

		const yamlBtn = await screen.findByTestId('review-yaml');
		expect(yamlBtn).toHaveTextContent('View YAML diff');
		await user.click(yamlBtn);
		expect(await screen.findByTestId('yaml-diff-view')).toBeInTheDocument();
		expect(screen.getByTestId('yaml-diff-counts')).toHaveTextContent(
			'+2 added, −1 removed',
		);
	});

	it('warns when renaming a cluster', async () => {
		render(<ClusterFormDialog cluster={cluster} onClose={jest.fn()} />);

		expect(
			screen.queryByTestId('cluster-rename-warning'),
		).not.toBeInTheDocument();
		await user.type(screen.getByTestId('cluster-name-field'), '-v2');
		expect(screen.getByTestId('cluster-rename-warning')).toBeInTheDocument();
	});

	it('shows deployed cluster usage on secrets', () => {
		render(
			<SecretsTab
				secrets={[{ ...secret, usedBy: [], deployedBy: ['prod-eu'] }]}
			/>,
		);
		expect(
			screen.getByTestId('secret-deployed-payments-token'),
		).toHaveTextContent('Deployed on: prod-eu');
	});

	it('supports filtering and duplicating sources', async () => {
		render(
			<SourcesTab
				sources={[source]}
				clusters={[cluster]}
				secrets={[secret]}
				isAdmin
			/>,
		);

		await user.type(screen.getByTestId('search-sources-field'), 'kind:redis');
		expect(screen.getByTestId('sources-filter-empty')).toBeInTheDocument();

		await user.clear(screen.getByTestId('search-sources-field'));
		await user.click(screen.getByTestId('duplicate-source-payments'));
		expect(screen.getByTestId('source-name-field')).toHaveValue('prometheus');
	});

	it('shows effective YAML and allows removing a disconnected collector', async () => {
		api.getCluster.mockResolvedValue({
			...cluster,
			collectors: [
				{
					...collector,
					state: 'disconnected',
					effectiveYaml: 'processors:\n  batch:\n    send_batch_max_size: 10000\n',
				},
			],
		});
		api.deleteCollectorInstance.mockResolvedValue(undefined);
		render(<CollectorsPage />, undefined, {
			role: USER_ROLES.ADMIN,
			initialRoute: '/?view=collector&cluster=c1&collector=uid-1',
		});

		await user.click(await screen.findByTestId('collector-effective-yaml'));
		expect(
			await screen.findByTestId('collector-yaml-dialog'),
		).toBeInTheDocument();

		await user.click(screen.getByTestId('collector-remove'));
		await user.click(await screen.findByTestId('remove-collector-confirm'));
		await waitFor(() =>
			expect(api.deleteCollectorInstance).toHaveBeenCalledWith('c1', 'uid-1'),
		);
	});
});
