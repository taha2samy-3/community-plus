import type { PreviewSample } from 'api/collectors';

import { compareFields, isShown, knownFields } from '../pipelines/records';
import {
	addToFilter,
	cleanStep,
	missingIn,
	stepForField,
	summarizeStep,
	toPreviewSpec,
	touchedFields,
} from '../pipelines/steps';

const NOW = '2027-01-01T00:00:00Z';

const sample: PreviewSample = {
	before: {
		timestamp: NOW,
		body: '{"user":"42"}',
		attributes: { pod: 'a' },
		resource: { 'service.name': 'checkout' },
	},
	after: {
		timestamp: NOW,
		body: '{"user":"42"}',
		severityText: 'ERROR',
		attributes: { user: '42', pod: 'a' },
		resource: { 'service.name': 'checkout' },
	},
	events: [
		{ pipelineId: 'p1', step: 1, fields: ['attribute.user'] },
		{ pipelineId: 'p2', pipeline: 'levels', step: 3, fields: ['severity_text'] },
	],
};

describe('Pipeline steps', () => {
	it('says in one line what a step does', () => {
		expect(summarizeStep({ type: 'parse', format: 'json', prefix: 'app.' })).toBe(
			'JSON in body into app.*',
		);
		expect(
			summarizeStep({
				type: 'set',
				fields: [
					{ to: 'team', value: 'pay' },
					{ to: 'copy', from: 'user' },
					{ to: 'token', value: '****', ifExists: 'only' },
				],
				where: "env = 'prod'",
			}),
		).toBe("team = pay, copy = user, hide token where env = 'prod'");
		expect(
			summarizeStep({
				type: 'remove',
				onlyListed: true,
				fields: [{ from: 'a' }, { from: 'b' }, { from: 'c' }, { from: 'd' }],
				combine: 'sum',
			}),
		).toBe('all except a, b, c and 1 more, then sum');
		expect(
			summarizeStep({
				type: 'sample',
				rules: [{ where: 'has_error = true', percent: 100 }],
				percent: 10,
			}),
		).toBe('1 rule, then 10% of the rest');
	});

	it('needs a condition to drop, unless the pipeline has a filter', () => {
		expect(missingIn({ type: 'drop', where: ' ' }, '')).toBe(
			'Enter what to drop',
		);
		expect(missingIn({ type: 'drop' }, "env = 'dev'")).toBeNull();
		expect(missingIn({ type: 'keep' }, "env = 'dev'")).toBe('Enter what to keep');
	});

	it('needs the trace or the span ID to link a log', () => {
		expect(missingIn({ type: 'trace', traceIdFrom: '' }, '')).toBe(
			'Choose the field with the trace ID',
		);
		expect(missingIn({ type: 'trace', spanIdFrom: 'span' }, '')).toBeNull();
		expect(
			summarizeStep({ type: 'trace', traceIdFrom: 'tid', spanIdFrom: 'sid' }),
		).toBe('tid, sid');
	});

	it('needs a layout that is chosen but empty, and a grok pattern', () => {
		expect(missingIn({ type: 'time', from: 'ts', format: '' }, '')).toBe(
			'Enter how it is written',
		);
		expect(missingIn({ type: 'parse', format: 'grok' }, '')).toBe(
			'Enter the pattern',
		);
	});

	it('leaves out empty rows, and reads a map into its own field', () => {
		expect(
			cleanStep({
				type: 'rename',
				where: '  ',
				fields: [
					{ from: 'a', to: 'b' },
					{ from: 'c', to: '' },
				],
			}),
		).toMatchObject({ where: undefined, fields: [{ from: 'a', to: 'b' }] });
		expect(
			cleanStep({ type: 'map', from: 'status', values: [{ from: [], to: 'x' }] }),
		).toMatchObject({ to: 'status', values: [] });
	});

	it('keeps the numbers of steps when some are not ready or come later', () => {
		const drafts = [
			{ id: 1, step: { type: 'keep' as const } },
			{ id: 2, step: { type: 'parse' as const, format: 'json' } },
			{ id: 3, step: { type: 'mask' as const, data: ['email'] } },
		];
		const { filter, steps } = toPreviewSpec(' ', drafts, 2);
		expect(filter).toBeUndefined();
		expect(steps.map(({ disabled }) => Boolean(disabled))).toStrictEqual([
			true,
			false,
			true,
		]);
	});

	it('finds every field that a pipeline touches, except the ones of steps that are off', () => {
		expect(
			touchedFields({
				filter: "service.name = 'a'",
				steps: [
					{ type: 'rename', fields: [{ from: 'old', to: 'new' }] },
					{ type: 'sample', rules: [{ where: 'latency > 5', percent: 1 }] },
					{ type: 'remove', fields: [{ from: 'ignored' }], disabled: true },
					{ type: 'rename_metric', fields: [{ from: 'm1', to: 'm2' }] },
				],
			}),
		).toStrictEqual(['service.name', 'old', 'new', 'latency', 'm1', 'm2']);
	});

	it('adds a clicked value to the filter without changing what it means', () => {
		const action = { kind: 'filter' as const, field: 'user', value: "o'neil" };
		expect(addToFilter('', action)).toBe("user = 'o\\'neil'");
		expect(addToFilter('a = 1 OR b = 2', action)).toBe(
			"(a = 1 OR b = 2) AND user = 'o\\'neil'",
		);
	});

	it('joins the series that a removed label leaves equal', () => {
		const action = { kind: 'remove' as const, field: 'pod', value: 'a' };
		expect(stepForField('metrics', action)).toMatchObject({ combine: 'sum' });
		expect(stepForField('logs', action)).not.toHaveProperty('combine');
	});

	it('hides a clicked field only where it exists', () => {
		expect(
			stepForField('logs', { kind: 'mask', field: 'token', value: 'x' }),
		).toStrictEqual({
			type: 'set',
			fields: [{ to: 'token', value: '****', ifExists: 'only' }],
		});
	});

	it('summarizes and validates new Bindplane processor steps', () => {
		expect(
			summarizeStep({ type: 'parse', format: 'csv', csvHeaders: ['ip', 'code'] }),
		).toBe('CSV in body');
		expect(missingIn({ type: 'parse', format: 'csv' }, '')).toBe(
			'Enter the CSV column names',
		);
		expect(
			summarizeStep({
				type: 'severity_filter',
				minSeverity: 'WARN',
				keepWhere: "env = 'dev'",
			}),
		).toBe("keep WARN+ except env = 'dev'");
		expect(missingIn({ type: 'delete_empty', fields: [{ from: '' }] }, '')).toBe(
			'Enter a field',
		);
		expect(
			summarizeStep({
				type: 'dedup',
				interval: '60s',
				logCountAttribute: 'event_count',
			}),
		).toBe('every 60s into event_count');
		expect(
			summarizeStep({
				type: 'cumulative_to_delta',
				includeMetrics: ['http_requests_total'],
				excludeMetrics: ['up'],
			}),
		).toBe('http_requests_total, except 1 metrics');
		expect(missingIn({ type: 'logs_to_metrics' }, '')).toBe(
			'Enter a metric name',
		);
		expect(
			summarizeStep({
				type: 'logs_to_metrics',
				metricName: 'log.error.count',
				where: 'severity_number >= 17',
			}),
		).toBe('count as log.error.count where severity_number >= 17');
	});
});

describe('Pipeline samples', () => {
	it('puts changed fields first, with the step or the pipeline that changed them', () => {
		const fields = compareFields('logs', sample, 'p1');
		expect(fields.slice(0, 2)).toStrictEqual([
			{ field: 'user', before: '', after: '42', step: 1, pipeline: undefined },
			{
				field: 'severity_text',
				before: '',
				after: 'ERROR',
				step: 0,
				pipeline: 'levels',
			},
		]);
	});

	it('knows which step created a field', () => {
		const known = knownFields('logs', [sample], 'p1');
		expect(known.find(({ name }) => name === 'user')).toStrictEqual({
			name: 'user',
			step: 1,
			values: ['42'],
		});
		expect(known.find(({ name }) => name === 'pod')?.step).toBe(0);
	});

	it('does not count a dropped sample as changed', () => {
		const dropped = { ...sample, after: undefined, dropped: true };
		expect(isShown(dropped, 'changed')).toBe(false);
		expect(isShown(dropped, 'dropped')).toBe(true);
		expect(isShown(sample, 'changed')).toBe(true);
	});
});
