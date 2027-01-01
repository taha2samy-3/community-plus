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
	toSourceFormValues,
	toSourceSpec,
} from '../sources/form';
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
			toSourceSpec({ ...values, kind: 'postgresql', tls: true }),
		).toStrictEqual({
			scrapeInterval: '30s',
			targets: ['db:5432'],
			tls: true,
			username: 'signoz',
			secretName: 'db-password',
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
		expect(summarizeCounts(source, counts, true).label).toBe('Cannot read');
		expect(summarizeCounts(source, { ...counts, received: 9 }, true).label).toBe(
			'Some reads fail',
		);
		expect(summarizeCounts(source, undefined, true).label).toBe('No data');
	});

	it('finds a free name for a source that one click adds', () => {
		expect(freeName('host_metrics', ['host-metrics', 'host-metrics-2'])).toBe(
			'host-metrics-3',
		);
	});
});
