import type { PipelineStep } from 'api/collectors';

import {
	changedFields,
	describeChange,
	diffPipeline,
	fieldInQuery,
	textsOf,
} from '../review/diff';
import {
	freeName,
	missingInSource,
	parseList,
	summarizeCounts,
	summarizeSpec,
	toSourceFormValues,
	toSourceSpec,
} from '../sources/form';
import { parseTargetLabelsInput, toTargetLabelsInput } from '../utils';
import { source } from './fixtures';

describe('Changes of a version', () => {
	const parse = { type: 'parse' as const, format: 'json' };
	const drop = { type: 'drop' as const, where: "level = 'debug'" };
	const mask = { type: 'mask' as const, data: ['email'] };

	it('shows a step once when it stayed, and in the order of the new version', () => {
		const lines = diffPipeline(
			'logs',
			{ filter: "a = 'b'", steps: [parse, drop] },
			{ filter: "a = 'b'", steps: [parse, mask, { ...drop, disabled: true }] },
		);
		expect(lines.map(({ sign, title }) => `${sign}${title}`)).toStrictEqual([
			'Filter',
			'Parse',
			'−Drop',
			'+Mask',
			'+Drop',
		]);
		expect(lines[4].text).toContain('(off)');
	});

	it('names a change by its signal', () => {
		expect(
			describeChange({
				kind: 'pipeline',
				signal: 'logs',
				name: 'checkout',
				action: 'changed',
			}),
		).toStrictEqual({ title: 'Logs pipeline checkout', action: 'changed' });
	});

	it('finds an alert that reads a changed field, by whole names only', () => {
		const [{ signal, fields }] = changedFields([
			{
				kind: 'pipeline',
				signal: 'traces',
				action: 'changed',
				after: { steps: [{ type: 'remove', fields: [{ from: 'name' }] }] },
			},
		]);
		expect([signal, fields]).toStrictEqual(['traces', ['name']]);
		const query = (expression: string): string =>
			textsOf({ queries: [{ name: 'A', filter: { expression } }] }).join('\n');

		expect(fieldInQuery(query("service.name = 'a'"), fields)).toBeUndefined();
		expect(fieldInQuery(query("name = 'GET /'"), fields)).toBe('name');
	});

	it('knows when a changed step touches fields that it does not name', () => {
		const hasMore = (before: PipelineStep[], after: PipelineStep[]): boolean =>
			changedFields([
				{
					kind: 'pipeline',
					signal: 'logs',
					action: 'changed',
					before: { steps: before },
					after: { steps: after },
				},
			])[0].hasMore;
		const mask: PipelineStep = { type: 'mask', data: ['email'] };
		const drop: PipelineStep = { type: 'drop', where: "a = 'b'" };

		expect(hasMore([drop], [drop, mask])).toBe(true);
		expect(hasMore([mask], [mask, drop])).toBe(false);
		expect(hasMore([], [{ type: 'remove', fields: [], pattern: '^a' }])).toBe(
			true,
		);
	});
});

describe('Source form', () => {
	it('splits addresses by commas and lines', () => {
		expect(parseList('api:9090, worker:9091\n  db:9187  ')).toStrictEqual([
			'api:9090',
			'worker:9091',
			'db:9187',
		]);
	});

	it('sends only the fields of the chosen authentication', () => {
		const values = toSourceFormValues(source, []);
		expect(toSourceSpec(values, source.spec)).toStrictEqual(source.spec);
		expect(
			toSourceSpec({ ...values, authKind: 'none' }, source.spec),
		).not.toHaveProperty('secretName');
	});

	it('sends only what the kind of source uses', () => {
		const values = {
			...toSourceFormValues(null, ['c1']),
			targets: 'db:5432',
			username: 'signoz',
			secretName: 'db-password',
			paths: '/var/log/*.log',
		};
		expect(
			toSourceSpec({
				...values,
				kind: 'postgresql',
				tls: true,
				databases: 'orders, analytics_*',
				excludeDatabases: '_dodb',
			}),
		).toStrictEqual({
			scrapeInterval: '30s',
			targets: ['db:5432'],
			tls: true,
			username: 'signoz',
			secretName: 'db-password',
			databases: ['orders', 'analytics_*'],
			excludeDatabases: ['_dodb'],
		});
		expect(toSourceSpec({ ...values, kind: 'log_files' })).toMatchObject({
			paths: ['/var/log/*.log'],
		});
		expect(toSourceSpec({ ...values, kind: 'log_files' })).not.toHaveProperty(
			'targets',
		);
	});

	it('asks for what is missing', () => {
		const values = { ...toSourceFormValues(null, []), name: 'db' };
		expect(missingInSource({ ...values, kind: 'log_files' })).toBe(
			'Enter the path of a log file',
		);
		expect(
			missingInSource({ ...values, kind: 'postgresql', targets: 'db:5432' }),
		).toBe('Enter the user');
		const mongo = { ...values, kind: 'mongodb' as const, targets: 'db:27017' };
		expect(missingInSource(mongo)).toBeNull();
		expect(missingInSource({ ...mongo, username: 'signoz' })).toBe(
			'Choose the password of the user',
		);
		expect(missingInSource({ ...mongo, secretName: 'db' })).toBe(
			'Enter the user of the password',
		);
		expect(
			missingInSource({ ...mongo, kind: 'redis', secretName: 'db' }),
		).toBeNull();
		expect(missingInSource({ ...values, kind: 'host_metrics' })).toBeNull();
	});

	it('tells reads that fail from no data', () => {
		const counts = {
			name: 'db',
			kind: 'postgresql' as const,
			signal: 'metrics' as const,
			received: 0,
			refused: 0,
			errors: 3,
		};
		expect(summarizeCounts(source, counts, 'done').label).toBe('Cannot read');
		expect(
			summarizeCounts(source, { ...counts, received: 9 }, 'done').label,
		).toBe('Some reads fail');
		expect(summarizeCounts(source, undefined, 'done').label).toBe('No data');
		expect(summarizeCounts(source, undefined, 'failed').label).toBe(
			'Check failed',
		);
	});

	it('finds a free name for a source that one click adds', () => {
		expect(freeName('host_metrics', ['host-metrics', 'host-metrics-2'])).toBe(
			'host-metrics-3',
		);
	});

	it('sends CA file and skip verify with basic auth and database TLS', () => {
		const promValues = {
			...toSourceFormValues(null, ['c1']),
			kind: 'prometheus' as const,
			targets: 'api:9090',
			scheme: 'https' as const,
			authKind: 'basic' as const,
			username: 'metrics',
			secretName: 'prom-pass',
			caFile: '/etc/signoz-secrets/ca.pem',
			insecureSkipVerify: true,
		};
		expect(toSourceSpec(promValues)).toMatchObject({
			authKind: 'basic',
			username: 'metrics',
			secretName: 'prom-pass',
			caFile: '/etc/signoz-secrets/ca.pem',
			insecureSkipVerify: true,
		});

		const dbValues = {
			...toSourceFormValues(null, ['c1']),
			kind: 'postgresql' as const,
			targets: 'db-1:5432\ndb-2:5432',
			username: 'metrics',
			secretName: 'db-pass',
			tls: true,
			caFile: '/etc/signoz-secrets/db-ca.pem',
			insecureSkipVerify: true,
			labels: 'db.cluster.name=core',
			targetLabels: 'db-1:5432 db.role=primary\ndb-2:5432 db.role=replica',
		};
		expect(toSourceSpec(dbValues)).toStrictEqual({
			scrapeInterval: '30s',
			targets: ['db-1:5432', 'db-2:5432'],
			labels: { 'db.cluster.name': 'core' },
			targetLabels: {
				'db-1:5432': { 'db.role': 'primary' },
				'db-2:5432': { 'db.role': 'replica' },
			},
			tls: true,
			caFile: '/etc/signoz-secrets/db-ca.pem',
			insecureSkipVerify: true,
			username: 'metrics',
			secretName: 'db-pass',
		});
	});

	it('round-trips per-target labels with host:port addresses', () => {
		const parsed = parseTargetLabelsInput(
			'db-1:5432 db.role=primary, env=prod\ndb-2:5432 db.role=replica',
		);
		expect(parsed).toStrictEqual({
			'db-1:5432': { 'db.role': 'primary', env: 'prod' },
			'db-2:5432': { 'db.role': 'replica' },
		});
		expect(toTargetLabelsInput(parsed)).toBe(
			'db-1:5432 db.role=primary, env=prod\ndb-2:5432 db.role=replica',
		);
	});

	it('supports Kubernetes pod discovery for Prometheus sources', () => {
		const k8sValues = {
			...toSourceFormValues(null, ['c1']),
			name: 'workers',
			kind: 'prometheus' as const,
			discoveryMode: 'kubernetes_pods' as const,
			podNamespaces: 'prod, staging',
			podSelector: 'app=worker',
			podPort: '',
		};
		expect(missingInSource(k8sValues)).toBe('Enter a pod port name or number');
		expect(missingInSource({ ...k8sValues, podPort: '9090' })).toBeNull();
		const spec = toSourceSpec({ ...k8sValues, podPort: '9090' });
		expect(spec.kubernetesPods).toStrictEqual({
			namespaces: ['prod', 'staging'],
			labelSelector: 'app=worker',
			port: '9090',
		});
		expect(spec.targets).toBeUndefined();
		expect(summarizeSpec({ ...source, spec })).toBe(
			'Pods :9090 in prod, staging (app=worker)',
		);
		const reloaded = toSourceFormValues({ ...source, spec }, []);
		expect(reloaded.discoveryMode).toBe('kubernetes_pods');
		expect(reloaded.podPort).toBe('9090');
		expect(reloaded.podNamespaces).toBe('prod, staging');
		expect(reloaded.podSelector).toBe('app=worker');
	});
});
