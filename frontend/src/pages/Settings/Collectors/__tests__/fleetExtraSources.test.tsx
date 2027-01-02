import {
	NO_DELAY_USER_EVENT,
	render,
	screen,
	userEvent,
	waitFor,
} from 'tests/test-utils';
import * as collectorsApi from 'api/collectors';
import { USER_ROLES } from 'types/roles';

import ClusterRows from '../components/ClustersTab/ClusterRows';
import { parseFleetQuery } from '../fleet/querySyntax';
import {
	missingInSource,
	summarizeSpec,
	toSourceFormValues,
	toSourceSpec,
} from '../sources/form';
import { cluster } from './fixtures';

jest.mock('api/collectors');

const api = jest.mocked(collectorsApi);

describe('PR F extra sources, Prometheus enhancements, and cluster support bundle', () => {
	const user = userEvent.setup(NO_DELAY_USER_EVENT);

	beforeEach(() => {
		jest.resetAllMocks();
	});

	it('serializes and validates all 6 new OTel 0.167.0 source kinds cleanly', () => {
		// 1. journald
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

		// 2. syslog TCP with TLS + client CA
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

		// 3. sql_query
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

		// 4. kafka_metrics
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

		// 5. docker_stats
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

		// 6. haproxy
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

	it('serializes Prometheus K8s service SD, annotationScrape, sampleLimit, and metricRelabelConfigs', () => {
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
		expect(spec.sampleLimit).toBe(25000);
		expect(spec.metricRelabelConfigs).toEqual([
			{ action: 'drop', sourceLabels: ['__name__'], regex: 'go_gc_.*' },
		]);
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
		await user.click(screen.getByTestId(`support-bundle-${cluster.name}`));

		await waitFor(() => {
			expect(api.getClusterSupportBundle).toHaveBeenCalledWith(cluster.id);
		});
		expect(createObjectURL).toHaveBeenCalledTimes(1);
		expect(revokeObjectURL).toHaveBeenCalledWith('blob:mock-bundle');
	});
});
