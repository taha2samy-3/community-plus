import { linePath } from '../fleet/chart';
import {
	describeCollector,
	formatBytes,
	formatCpu,
	groupByRole,
	matchesSearch,
} from '../fleet/roles';
import {
	buildInstallCommand,
	installChecks,
	suggestRole,
} from '../install/command';
import { flowParts, layoutFlow } from '../overview/flow';
import { describeRollout, stateOfSquare } from '../review/rounds';
import { collector, pipeline, telemetry } from './fixtures';

const INSTALL = {
	signozUrl: 'https://signoz.example.com/',
	collectorUrl: 'https://signoz.example.com',
	token: 'sgz_col_once',
	role: 'standalone' as const,
	access: 'machine' as const,
	grpcPort: '4317',
	httpPort: '4318',
	readsHost: true,
};

describe('Install command', () => {
	it('downloads with the token and hands over to the tool of the platform', () => {
		const kubernetes = buildInstallCommand({
			...INSTALL,
			platform: 'kubernetes',
		});
		expect(kubernetes).toContain("-H 'Authorization: Bearer sgz_col_once'");
		expect(kubernetes).toContain('| kubectl apply -f -');
		expect(kubernetes).not.toContain('role=');

		expect(buildInstallCommand({ ...INSTALL, platform: 'linux' })).toContain(
			"'https://signoz.example.com/api/v1/collectors/opamp/install?platform=linux&url=https%3A%2F%2Fsignoz.example.com&role=standalone&access=machine&grpcPort=4317&httpPort=4318' \\\n  | sudo sh",
		);
	});

	it('gives a container the address that it can reach', () => {
		const command = buildInstallCommand({
			...INSTALL,
			platform: 'docker',
			signozUrl: 'http://localhost:8080',
			collectorUrl: 'http://host.docker.internal:8080',
		});
		expect(command).toContain("'http://localhost:8080/api/");
		expect(command).toContain('url=http%3A%2F%2Fhost.docker.internal%3A8080');
		expect(command).toContain('host=true');
	});

	it('lets only the first machine read addresses', () => {
		expect(suggestRole([])).toBe('standalone');
		expect(suggestRole([collector])).toBe('machine');
		expect(suggestRole([{ ...collector, state: 'disconnected' }])).toBe(
			'standalone',
		);
		expect(suggestRole([{ ...collector, details: { readOnly: true } }])).toBe(
			'standalone',
		);
	});

	it('offers a collector without open ports only for Docker', () => {
		const access = 'containers' as const;
		expect(
			buildInstallCommand({ ...INSTALL, platform: 'linux', access }),
		).toContain('access=machine');
		expect(
			buildInstallCommand({ ...INSTALL, platform: 'docker', access }),
		).toContain('access=containers');
	});

	it('follows an install, and shows why the settings failed', () => {
		const done = (items: ReturnType<typeof installChecks>): boolean[] =>
			items.map(({ isDone }) => isDone);
		expect(done(installChecks([], undefined))).toStrictEqual([
			false,
			false,
			false,
		]);
		expect(done(installChecks([collector], telemetry))).toStrictEqual([
			true,
			true,
			true,
		]);
		expect(
			installChecks(
				[{ ...collector, configState: 'failed', configError: 'unknown receiver' }],
				undefined,
			)[1],
		).toStrictEqual({
			title: 'Settings',
			text: 'unknown receiver',
			isDone: false,
		});
	});
});

describe('Collectors of a cluster', () => {
	const node = { ...collector, details: { role: 'node', node: 'ip-10-0-3-18' } };

	it('groups the parts of Kubernetes, and machines last', () => {
		expect(
			groupByRole([collector, node]).map(({ title }) => title),
		).toStrictEqual(['Nodes', 'Machines']);
	});

	it('says what is wrong before it says that it is connected', () => {
		expect(describeCollector(collector).color).toBe('success');
		expect(describeCollector({ ...collector, configState: 'failed' }).label).toBe(
			'Refused the settings',
		);
		expect(
			describeCollector({
				...collector,
				state: 'disconnected',
				configState: 'failed',
			}).label,
		).toMatch(/^Last seen/);
	});

	it('finds a collector by its node', () => {
		expect(matchesSearch(node, 'IP-10')).toBe(true);
		expect(matchesSearch(collector, 'ip-10')).toBe(false);
	});

	it('formats memory, CPU and a chart of them', () => {
		expect(formatBytes(1.5 * 1024 ** 3)).toBe('1.5 GB');
		expect(formatCpu(0.055)).toBe('5.5%');
		const points = [
			{ at: '2027-01-01T00:00:00Z', value: 0 },
			{ at: '2027-01-01T00:01:00Z', value: 10 },
		];
		expect(linePath(points, 100, 11)).toBe('M0.0 11.0L100.0 1.0');
		expect(linePath(points.slice(1), 100, 11)).toBe('');
	});
});

describe('Overview flow', () => {
	it('shows where the records went, each side with the same height', () => {
		const { sources, results } = flowParts('logs', telemetry, [pipeline]);
		expect(results.map(({ name, count }) => [name, count])).toStrictEqual([
			['Stored in SigNoz', 400],
			['checkout', 600],
		]);
		const { left, right } = layoutFlow(sources, results);
		const height = (bands: typeof left): number =>
			bands.reduce((sum, { trunkHeight }) => sum + trunkHeight, 0);
		expect(height(right)).toBeCloseTo(height(left));
		expect(right[1].trunkHeight / right[0].trunkHeight).toBeCloseTo(1.5);
	});

	it('joins the smallest of many sources', () => {
		const many = Array.from({ length: 7 }, (_, index) => ({
			...telemetry.sources[0],
			name: `s${index}`,
			received: index + 1,
		}));
		const { sources } = flowParts('logs', { ...telemetry, sources: many }, []);
		expect(sources).toHaveLength(5);
		expect(sources[4]).toMatchObject({ name: '3 more sources', count: 6 });
	});
});

describe('Rounds', () => {
	it('stops the others when a collector fails', () => {
		const rollout = {
			total: 9,
			applied: 1,
			failed: 1,
			waiting: 7,
			stopped: true,
		};
		expect([0, 1, 2].map((place) => stateOfSquare(place, rollout))).toStrictEqual(
			['applied', 'failed', 'idle'],
		);
		expect(describeRollout(rollout)).toContain('the others did not get them');
		expect(stateOfSquare(2, { ...rollout, stopped: false })).toBe('waiting');
	});
});
