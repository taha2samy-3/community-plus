import {
	describeCluster,
	formatDurationMs,
	formatMetricValue,
	formatSampleCount,
	isFieldShown,
	parseLabelsInput,
	parseTargetsInput,
	summarizeSource,
	toContainerAddress,
	toLogRule,
	toSourceFormValues,
	toSourceSpec,
	toTraceRule,
} from '../utils';
import { cluster, source, status } from './fixtures';

describe('Collectors formatting helpers', () => {
	it('formats scrape duration, samples, and metric values', () => {
		expect(formatDurationMs(undefined)).toBe('-');
		expect(formatDurationMs(0.042)).toBe('42 ms');
		expect(formatDurationMs(1.234)).toBe('1.23 s');
		expect(formatSampleCount(420)).toBe('420');
		expect(formatSampleCount(1240.4)).toBe('1,240');
		expect(formatMetricValue(152)).toBe('152');
		expect(formatMetricValue(0.123456)).toBe('0.1235');
	});

	it('reaches this machine from a container', () => {
		expect(toContainerAddress('http://localhost:8080/base')).toBe(
			'http://host.docker.internal:8080/base',
		);
		expect(toContainerAddress('http://127.0.0.1:8080')).toBe(
			'http://host.docker.internal:8080',
		);
		expect(toContainerAddress('https://localhost.example.com')).toBe(
			'https://localhost.example.com',
		);
	});

	it('parses comma- and newline-separated targets', () => {
		expect(parseTargetsInput('api:9090, worker:9091\n  db:9187  ')).toStrictEqual(
			['api:9090', 'worker:9091', 'db:9187'],
		);
	});

	it('tells apart sources that are off, silent, up, partly up and down', () => {
		const targetA = {
			...status.targets[0],
			samplesScraped: 300,
			scrapeDurationSeconds: 0.05,
		};
		const targetB = {
			...targetA,
			state: 'down' as const,
			samplesScraped: 0,
			scrapeDurationSeconds: 0.12,
		};
		const silent = {
			...status,
			targets: [],
			targetsTotal: 0,
			targetsUp: 0,
			sampleMetrics: [],
		};

		expect(summarizeSource({ ...source, enabled: false }, status).label).toBe(
			'Off',
		);
		expect(summarizeSource(source, silent).label).toBe('No data');
		expect(summarizeSource(source, status).color).toBe('success');
		expect(
			summarizeSource(source, {
				...status,
				targetsTotal: 2,
				targets: [targetA, targetB],
			}),
		).toMatchObject({
			label: '1/2 up',
			samples: '300',
			duration: '120 ms',
			color: 'warning',
		});
		expect(
			summarizeSource(source, { ...status, targetsUp: 0, targets: [targetB] }),
		).toMatchObject({ label: '0/1 up', color: 'danger' });
	});

	it('calls a cluster without collectors not installed', () => {
		expect(
			describeCluster({
				...cluster,
				collectorCount: 0,
				connectedCount: 0,
				state: 'disconnected',
			}).label,
		).toBe('Not installed');
		expect(describeCluster({ ...cluster, connectedCount: 1 }).label).toBe(
			'Partly connected',
		);
	});

	it('refuses a label without a value separator', () => {
		expect(parseLabelsInput('team=pay\n\nurl=a=b')).toStrictEqual({
			team: 'pay',
			url: 'a=b',
		});
		expect(() => parseLabelsInput('team')).toThrow('must look like name=value');
	});

	it('sends only the fields of the chosen authentication', () => {
		const values = toSourceFormValues(source, []);
		expect(toSourceSpec(values, source.spec)).toStrictEqual(source.spec);
		expect(
			toSourceSpec({ ...values, authKind: 'none' }, source.spec),
		).not.toHaveProperty('secretName');
	});
});

describe('Attribute conditions of rules', () => {
	const values = {
		attribute: 'http.status_code',
		attributeMin: '500',
		attributeMax: '',
	};

	it('sends the numbers that are set', () => {
		expect(toLogRule({ id: 1, type: 'drop_log', values })).toMatchObject({
			attribute: 'http.status_code',
			attributeMin: 500,
			attributeMax: undefined,
		});
	});

	it('leaves out limits without an attribute, and conditions on whole traces', () => {
		expect(
			toLogRule({
				id: 1,
				type: 'drop_log',
				values: { ...values, attribute: '' },
			}),
		).not.toHaveProperty('attributeMin');
		expect(
			toTraceRule({ id: 1, type: 'tail_sample', values }),
		).not.toHaveProperty('attribute');
	});

	it('shows the value fields once there is an attribute', () => {
		const field = {
			name: 'attributeMin',
			label: 'Is at least',
			onlyWhen: { name: 'attribute' },
		};
		expect(isFieldShown(field, {})).toBe(false);
		expect(isFieldShown(field, { attribute: 'a' })).toBe(true);
	});
});
