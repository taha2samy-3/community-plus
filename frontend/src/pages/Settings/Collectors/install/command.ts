import type {
	CollectorInstance,
	CollectorTelemetry,
	SourceKind,
} from 'api/collectors';

export type Platform = 'kubernetes' | 'linux' | 'docker' | 'windows' | 'own';
/** Who can send data to the collector. */
export type Access = 'machine' | 'network' | 'containers';
/** Only one collector of a cluster may read addresses, or each would store the same data. */
export type Role = 'standalone' | 'machine';

export const PLATFORMS: { value: Platform; label: string; where: string }[] = [
	{
		value: 'kubernetes',
		label: 'Kubernetes',
		where: 'Run this where kubectl reaches the cluster',
	},
	{ value: 'linux', label: 'Linux', where: 'Run this on the machine' },
	{
		value: 'docker',
		label: 'Docker',
		where: 'Run this on a machine with Docker Compose',
	},
	{
		value: 'windows',
		label: 'Windows',
		where: 'Run this in PowerShell as administrator',
	},
	{
		value: 'own',
		label: 'Your own',
		where: 'Add these parts to the config of your collector',
	},
];

export const ACCESS_ITEMS: { value: Access; label: string }[] = [
	{ value: 'machine', label: 'Apps on this machine' },
	{ value: 'network', label: 'Apps on other machines too' },
	{ value: 'containers', label: 'Only containers, no open ports' },
];

export const ROLE_ITEMS: { value: Role; label: string }[] = [
	{ value: 'standalone', label: 'This machine and the addresses' },
	{ value: 'machine', label: 'Only this machine' },
];

/** What a new cluster can read without an address, in the order of the page. */
export const LOCAL_KINDS: Record<Platform, SourceKind[]> = {
	kubernetes: [
		'kubernetes_logs',
		'kubernetes_metrics',
		'kubernetes_events',
		'kubernetes_cluster_metrics',
	],
	linux: ['host_metrics'],
	docker: ['host_metrics'],
	windows: ['host_metrics', 'windows_events'],
	own: [],
};

interface InstallCommandArgs {
	platform: Platform;
	signozUrl: string;
	/** The address that the collector uses, when it is not the one of the command. */
	collectorUrl: string;
	token: string;
	role: Role;
	access: Access;
	grpcPort: string;
	httpPort: string;
	readsHost: boolean;
}

export function buildInstallCommand({
	platform,
	signozUrl,
	collectorUrl,
	token,
	role,
	access,
	grpcPort,
	httpPort,
	readsHost,
}: InstallCommandArgs): string {
	const params = new URLSearchParams({ platform });
	const address = signozUrl.trim().replace(/\/+$/, '');
	const inside = collectorUrl.trim().replace(/\/+$/, '');
	params.set('url', platform === 'docker' ? inside : address);
	if (platform !== 'kubernetes' && platform !== 'own') {
		params.set('role', role);
		params.set(
			'access',
			access === 'containers' && platform !== 'docker' ? 'machine' : access,
		);
		params.set('grpcPort', grpcPort);
		params.set('httpPort', httpPort);
	}
	if (platform === 'docker' && readsHost) {
		params.set('host', 'true');
	}
	const url = `${address}/api/v1/collectors/opamp/install?${params.toString()}`;
	if (platform === 'windows') {
		return `iex (irm -Headers @{Authorization='Bearer ${token}'} '${url}')`;
	}
	const download = `curl -fsSL -H 'Authorization: Bearer ${token}' \\\n  '${url}'`;
	switch (platform) {
		case 'kubernetes':
			return `${download} \\\n  | kubectl apply -f -`;
		case 'linux':
			return `${download} \\\n  | sudo sh`;
		case 'docker':
			return `${download} \\\n  | sh`;
		default:
			return `${download} \\\n  -o signoz-collector.yaml`;
	}
}

/** The first machine reads the addresses, and the ones after it only themselves. */
export function suggestRole(collectors: CollectorInstance[]): Role {
	return collectors.some(
		({ state, details }) =>
			state !== 'disconnected' &&
			!details.readOnly &&
			(details.role ?? 'standalone') === 'standalone',
	)
		? 'machine'
		: 'standalone';
}

export interface Check {
	title: string;
	text: string;
	isDone: boolean;
}

/** How far an install is, from what the collectors sent so far. */
export function installChecks(
	collectors: CollectorInstance[],
	telemetry: CollectorTelemetry | undefined,
): Check[] {
	const connected = collectors.filter(({ state }) => state !== 'disconnected');
	const withSettings = connected.filter(
		({ configState }) => configState === 'applied',
	);
	const failed = connected.find(({ configState }) => configState === 'failed');
	const sent = (telemetry?.signals ?? []).filter((signal) => signal.sent > 0);
	let settings = 'They get them when they connect';
	if (failed) {
		settings = failed.configError || 'The collector could not start with them';
	} else if (withSettings.length > 0) {
		settings = `${withSettings.length} of ${connected.length} run them`;
	}
	return [
		{
			title: 'Connected',
			text:
				connected.length > 0
					? `${connected.length} of ${collectors.length}`
					: 'Waiting for the first collector',
			isDone: connected.length > 0,
		},
		{ title: 'Settings', text: settings, isDone: withSettings.length > 0 },
		{
			title: 'Data',
			text:
				sent.length > 0
					? `${sent.map(({ signal }) => signal).join(', ')} arrive`
					: 'Shows up about a minute after the settings',
			isDone: sent.length > 0,
		},
	];
}
