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

import ClusterRows from '../components/ClustersTab/ClusterRows';
import SourceAddressFields from '../components/SourcesTab/SourceAddressFields';
import { parseFleetQuery } from '../fleet/querySyntax';
import {
	missingInSource,
	summarizeSpec,
	toSourceFormValues,
	toSourceSpec,
} from '../sources/form';
import { sourceKindOf } from '../sources/kinds';
import { cluster } from './fixtures';

jest.mock('api/collectors');

const api = jest.mocked(collectorsApi);

describe('PR F extra sources, Prometheus enhancements, and cluster support bundle', () => {
	const user = userEvent.setup(NO_DELAY_USER_EVENT);

	beforeEach(() => {
		jest.resetAllMocks();
	});

	it('serializes and validates all 6 new OTel 0.167.0 source kinds cleanly', () => {
		const journaldVals = {
			...toSourceFormValues(null, ['c-1']),
			kind: 'journald' as const,
			name: 'sys-journal',
			units: 'sshd\ndocker',
			priority: 'warning',
			fromStart: true,
		};
		expect(missingInSource(journaldVals)).toBeNull();
		expect(toSourceSpec(journaldVals)).toEqual({
			units: ['sshd', 'docker'],
			priority: 'warning',
			fromStart: true,
		});

		const syslogBad = {
			...toSourceFormValues(null, ['c-1']),
			kind: 'syslog' as const,
			name: 'net-syslog',
			listenAddress: '0.0.0.0:54526',
			transport: 'tcp' as const,
			certFile: '/etc/signoz-secrets/server.crt',
			keyFile: '',
		};
		expect(missingInSource(syslogBad)).toContain('certificate and key');
		const syslogGood = {
			...syslogBad,
			keyFile: '/etc/signoz-secrets/server.key',
			caFile: '/etc/signoz-secrets/ca.pem',
			labels: 'source.kind=firewall',
		};
		expect(missingInSource(syslogGood)).toBeNull();
		expect(toSourceSpec(syslogGood)).toEqual({
			listenAddress: '0.0.0.0:54526',
			transport: 'tcp',
			syslogProtocol: 'rfc5424',
			certFile: '/etc/signoz-secrets/server.crt',
			keyFile: '/etc/signoz-secrets/server.key',
			caFile: '/etc/signoz-secrets/ca.pem',
			labels: { 'source.kind': 'firewall' },
		});

		const sqlVals = {
			...toSourceFormValues(null, ['c-1']),
			kind: 'sql_query' as const,
			name: 'orders-sql',
			targets: 'pg.internal:5432',
			username: 'metrics',
			secretName: 'pg-pass',
			sqlDriver: 'postgres' as const,
			sqlDatabase: 'orders',
			tls: true,
			caFile: '/etc/signoz-secrets/ca.pem',
			sqlQueries: [
				{
					sql: 'SELECT count(*) AS cnt FROM orders',
					metricName: 'orders.total',
					valueColumn: 'cnt',
					valueType: 'int' as const,
					attributeColumns: ['status'],
				},
			],
		};
		expect(missingInSource(sqlVals)).toBeNull();
		expect(toSourceSpec(sqlVals)).toMatchObject({
			sqlDriver: 'postgres',
			sqlDatabase: 'orders',
			tls: true,
			caFile: '/etc/signoz-secrets/ca.pem',
			sqlQueries: [
				{
					sql: 'SELECT count(*) AS cnt FROM orders',
					metricName: 'orders.total',
					valueColumn: 'cnt',
					valueType: 'int',
					attributeColumns: ['status'],
				},
			],
		});

		const kafkaVals = {
			...toSourceFormValues(null, ['c-1']),
			kind: 'kafka_metrics' as const,
			name: 'rp-metrics',
			targets: 'rp-0:9092\nrp-1:9092',
			scrapers: ['brokers', 'topics'],
			protocolVersion: '2.0.0',
		};
		expect(missingInSource(kafkaVals)).toBeNull();
		expect(toSourceSpec(kafkaVals)).toMatchObject({
			targets: ['rp-0:9092', 'rp-1:9092'],
			scrapers: ['brokers', 'topics'],
			protocolVersion: '2.0.0',
		});

		const dockerVals = {
			...toSourceFormValues(null, ['c-1']),
			kind: 'docker_stats' as const,
			name: 'docker-local',
			dockerEndpoint: 'unix:///var/run/docker.sock',
			excludedImages: '*pause*',
		};
		expect(missingInSource(dockerVals)).toBeNull();
		expect(toSourceSpec(dockerVals)).toMatchObject({
			dockerEndpoint: 'unix:///var/run/docker.sock',
			excludedImages: ['*pause*'],
		});

		const haproxyVals = {
			...toSourceFormValues(null, ['c-1']),
			kind: 'haproxy' as const,
			name: 'edge-lb',
			targets: 'https://haproxy.internal:8404/stats',
			tls: true,
			caFile: '/etc/signoz-secrets/ca.pem',
		};
		expect(missingInSource(haproxyVals)).toBeNull();
		expect(toSourceSpec(haproxyVals)).toMatchObject({
			targets: ['https://haproxy.internal:8404/stats'],
			tls: true,
			caFile: '/etc/signoz-secrets/ca.pem',
		});
	});

	it('validates Prometheus sampleLimit strictly and blocks incomplete metricRelabelConfigs', () => {
		const base = {
			...toSourceFormValues(null, ['c-1']),
			kind: 'prometheus' as const,
			name: 'prom-valid',
			targets: 'app:9090',
		};
		expect(missingInSource({ ...base, sampleLimit: '' })).toBeNull();
		expect(
			toSourceSpec({ ...base, sampleLimit: '' }).sampleLimit,
		).toBeUndefined();
		expect(missingInSource({ ...base, sampleLimit: '25000' })).toBeNull();
		expect(toSourceSpec({ ...base, sampleLimit: '25000' }).sampleLimit).toBe(
			25000,
		);

		for (const bad of ['0', '-5', '1e5', '12.5', 'abc', '10000001']) {
			expect(missingInSource({ ...base, sampleLimit: bad })).toContain(
				'Sample limit',
			);
			expect(
				toSourceSpec({ ...base, sampleLimit: bad }).sampleLimit,
			).toBeUndefined();
		}

		// Incomplete draft rules must be blocked with row identification.
		expect(
			missingInSource({
				...base,
				metricRelabelConfigs: [{ action: 'drop', sourceLabels: [], regex: '' }],
			}),
		).toContain('Metric relabel rule 1');
		expect(
			missingInSource({
				...base,
				metricRelabelConfigs: [
					{ action: 'drop', sourceLabels: ['__name__'], regex: '' },
				],
			}),
		).toContain('Metric relabel rule 1: enter a regex');
		expect(
			missingInSource({
				...base,
				metricRelabelConfigs: [
					{ action: 'replace', sourceLabels: ['env'], regex: '(.*)' },
				],
			}),
		).toContain('Metric relabel rule 1: enter a target label');

		// labeldrop omits sourceLabels even if leftover labels exist on the object.
		const spec = toSourceSpec({
			...base,
			metricRelabelConfigs: [
				{
					action: 'labeldrop',
					sourceLabels: ['__name__'],
					regex: 'internal_.*',
				},
			],
		});
		expect(spec.metricRelabelConfigs).toEqual([
			{ action: 'labeldrop', regex: 'internal_.*' },
		]);
	});

	it('serializes Prometheus K8s service SD, annotationScrape, and summarizes correctly', () => {
		const promVals = {
			...toSourceFormValues(null, ['c-1']),
			kind: 'prometheus' as const,
			name: 'k8s-services',
			discoveryMode: 'kubernetes_pods' as const,
			k8sRole: 'service' as const,
			k8sAnnotationScrape: true,
			podPort: '',
			podNamespaces: 'prod',
			sampleLimit: '25000',
			metricRelabelConfigs: [
				{
					action: 'drop' as const,
					sourceLabels: ['__name__'],
					regex: 'go_gc_.*',
				},
			],
		};
		expect(missingInSource(promVals)).toBeNull();
		const spec = toSourceSpec(promVals);
		expect(spec.kubernetesPods).toEqual({
			role: 'service',
			namespaces: ['prod'],
			annotationScrape: true,
		});
		expect(
			summarizeSpec({
				id: 's-1',
				orgId: 'o-1',
				kind: 'prometheus',
				name: 'k8s-services',
				enabled: true,
				spec,
				clusterIds: ['c-1'],
				yaml: '',
				createdAt: '',
				updatedAt: '',
			}),
		).toBe('Services (prometheus.io/scrape) in prod');
	});

	it('resets SQL attribute column input when switching source kind away and back', async () => {
		const baseSql = {
			...toSourceFormValues(null, ['c-1']),
			kind: 'sql_query' as const,
			name: 'orders-sql',
		};
		const { rerender } = render(
			<SourceAddressFields
				definition={sourceKindOf('sql_query')}
				values={baseSql}
				change={jest.fn()}
				passwords={[]}
				secrets={[]}
			/>,
		);
		const attrInput = within(screen.getByTestId('sql-query-attrs-0')).getByRole(
			'textbox',
		) as HTMLInputElement;
		await user.type(attrInput, 'status, region');
		expect(attrInput.value).toBe('status, region');

		// Switch away to prometheus, then back to a fresh sql_query form.
		rerender(
			<SourceAddressFields
				definition={sourceKindOf('prometheus')}
				values={{ ...toSourceFormValues(null, ['c-1']), kind: 'prometheus' }}
				change={jest.fn()}
				passwords={[]}
				secrets={[]}
			/>,
		);
		rerender(
			<SourceAddressFields
				definition={sourceKindOf('sql_query')}
				values={baseSql}
				change={jest.fn()}
				passwords={[]}
				secrets={[]}
			/>,
		);
		const freshInput = within(screen.getByTestId('sql-query-attrs-0')).getByRole(
			'textbox',
		) as HTMLInputElement;
		expect(freshInput.value).toBe('');
	});

	it('downloads a redacted support bundle from the cluster menu', async () => {
		const mockBundle: collectorsApi.SupportBundle = {
			schemaVersion: 1,
			generatedAt: '2027-01-02T12:00:00Z',
			cluster,
			collectors: [],
			sources: [],
			pipelines: [],
			versions: [],
			secrets: [],
		};
		api.getCluster.mockResolvedValue({ ...cluster, collectors: [] });
		api.getClusterSupportBundle.mockResolvedValue(mockBundle);

		const createObjectURL = jest.fn(() => 'blob:mock-bundle');
		const revokeObjectURL = jest.fn();
		Object.defineProperty(URL, 'createObjectURL', {
			value: createObjectURL,
			writable: true,
			configurable: true,
		});
		Object.defineProperty(URL, 'revokeObjectURL', {
			value: revokeObjectURL,
			writable: true,
			configurable: true,
		});

		render(
			<table>
				<tbody>
					<ClusterRows
						cluster={cluster}
						usages={[]}
						query={parseFleetQuery('')}
						isAdmin
						onEdit={jest.fn()}
						onDeliveryOptions={jest.fn()}
						onHealthOptions={jest.fn()}
						onRolloutOptions={jest.fn()}
						onRotate={jest.fn()}
						onDelete={jest.fn()}
					/>
				</tbody>
			</table>,
			undefined,
			{ role: USER_ROLES.ADMIN },
		);

		await user.click(screen.getByTestId(`cluster-menu-${cluster.name}`));
		await user.click(await screen.findByTestId(`support-bundle-${cluster.name}`));

		await waitFor(() => {
			expect(api.getClusterSupportBundle).toHaveBeenCalledWith(cluster.id);
		});
		expect(createObjectURL).toHaveBeenCalledTimes(1);
		expect(revokeObjectURL).toHaveBeenCalledWith('blob:mock-bundle');
	});
});
