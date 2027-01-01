import type { CollectorInstance } from 'api/collectors';

import type { StatusView } from '../types';
import { formatRelativeTime } from '../utils';

export interface CollectorGroup {
	role: string;
	title: string;
	help: string;
	collectors: CollectorInstance[];
}

const ROLES: Record<string, { title: string; help: string }> = {
	node: { title: 'Nodes', help: 'One on every node' },
	gateway: { title: 'Gateway', help: 'Takes the data of apps, runs pipelines' },
	cluster: { title: 'Cluster data', help: 'One collector reads it once' },
};
const MACHINES = { title: 'Machines', help: '' };

/** The parts of a Kubernetes cluster, or one group of machines without a title. */
export function groupByRole(collectors: CollectorInstance[]): CollectorGroup[] {
	const groups = [...Object.keys(ROLES), ''].map((role) => ({
		role,
		...(ROLES[role] ?? MACHINES),
		collectors: collectors.filter(({ details }) =>
			role ? details.role === role : !ROLES[details.role ?? ''],
		),
	}));
	return groups.filter((group) => group.collectors.length > 0);
}

export function collectorName({
	details: { node, role, host, pod },
	instanceUid,
}: CollectorInstance): string {
	return (role === 'node' ? node : pod) || host || instanceUid;
}

export function describePlace({
	details: { osDetails, os, arch, address },
}: CollectorInstance): string {
	return [osDetails || os, arch, address].filter(Boolean).join(', ') || '-';
}

/** The first thing that is wrong with a collector, or that it is connected. */
export function describeCollector({
	state,
	configState,
	lastSeenAt,
	details,
}: CollectorInstance): StatusView {
	if (state === 'disconnected') {
		return {
			label: `Last seen ${formatRelativeTime(lastSeenAt)}`,
			color: 'danger',
		};
	}
	if (state === 'error') {
		return { label: 'Error', color: 'danger' };
	}
	if (configState === 'failed') {
		return { label: 'Refused the settings', color: 'danger' };
	}
	return {
		label: details.readOnly ? 'Connected, shows its state only' : 'Connected',
		color: 'success',
	};
}

export function matchesSearch(
	{ details, instanceUid, version }: CollectorInstance,
	search: string,
): boolean {
	const text = search.trim().toLowerCase();
	return (
		!text ||
		[
			instanceUid,
			version,
			details.host,
			details.node,
			details.pod,
			details.address,
			details.osDetails,
		].some((value) => value?.toLowerCase().includes(text))
	);
}

const MEGABYTE = 1024 * 1024;

export function formatBytes(bytes: number): string {
	if (bytes >= 1024 * MEGABYTE) {
		return `${(bytes / 1024 / MEGABYTE).toFixed(1)} GB`;
	}
	return `${Math.round(bytes / MEGABYTE)} MB`;
}

/** 100% is one core. */
export function formatCpu(cores: number): string {
	const percent = cores * 100;
	return `${percent < 10 ? percent.toFixed(1) : Math.round(percent)}%`;
}
