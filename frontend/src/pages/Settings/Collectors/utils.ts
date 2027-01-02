import type {
	CollectorCluster,
	CollectorSource,
	ConfigVersionState,
	PipelineState,
	SettingsChange,
	SourceStatusResponse,
	TargetState,
} from 'api/collectors';
import { isAxiosError } from 'axios';
import APIError from 'types/api/error';
import type { RenderErrorResponseDTO } from 'api/generated/services/sigNoz.schemas';
import { getBaseUrl } from 'utils/basePath';
import { toAPIError } from 'utils/errorUtils';

import type { SourceSummary, StatusView } from './types';

export function formatRelativeTime(iso?: string): string {
	if (!iso) {
		return 'Never';
	}
	const ts = Date.parse(iso);
	if (Number.isNaN(ts)) {
		return 'Never';
	}
	const seconds = Math.max(0, Math.floor((Date.now() - ts) / 1000));
	if (seconds < 60) {
		return `${seconds}s ago`;
	}
	const minutes = Math.floor(seconds / 60);
	if (minutes < 60) {
		return `${minutes}m ago`;
	}
	const hours = Math.floor(minutes / 60);
	if (hours < 24) {
		return `${hours}h ago`;
	}
	return `${Math.floor(hours / 24)}d ago`;
}

export function formatDurationMs(seconds?: number): string {
	if (seconds === undefined || Number.isNaN(seconds)) {
		return '-';
	}
	if (seconds < 1) {
		return `${Math.round(seconds * 1000)} ms`;
	}
	return `${seconds.toFixed(2)} s`;
}

export function formatSampleCount(count?: number): string {
	if (count === undefined || Number.isNaN(count)) {
		return '-';
	}
	return Math.round(count).toLocaleString('en-US');
}

const COUNT = new Intl.NumberFormat('en-US', {
	notation: 'compact',
	maximumFractionDigits: 1,
});

/** For example 12.3K. */
export function formatCount(count: number): string {
	return count < 10_000
		? Math.round(count).toLocaleString('en-US')
		: COUNT.format(count);
}

export function formatMetricValue(value: number): string {
	if (!Number.isFinite(value)) {
		return String(value);
	}
	if (Number.isInteger(value)) {
		return value.toLocaleString('en-US');
	}
	return value.toLocaleString('en-US', { maximumFractionDigits: 4 });
}

export function getErrorMessage(error: unknown, fallback: string): string {
	if (error instanceof APIError) {
		return error.getErrorMessage();
	}
	if (isAxiosError<RenderErrorResponseDTO>(error)) {
		return toAPIError(error, fallback).getErrorMessage();
	}
	return error instanceof Error ? error.message : fallback;
}

/** One `name=value` pair on each line. */
export function parseLabelsInput(raw: string): Record<string, string> {
	const labels: Record<string, string> = {};
	raw.split('\n').forEach((line) => {
		const text = line.trim();
		if (!text) {
			return;
		}
		const at = text.indexOf('=');
		if (at < 1) {
			throw new Error(`Label "${text}" must look like name=value.`);
		}
		labels[text.slice(0, at).trim()] = text.slice(at + 1).trim();
	});
	return labels;
}

export function toLabelsInput(labels?: Record<string, string>): string {
	return Object.entries(labels ?? {})
		.map(([key, value]) => `${key}=${value}`)
		.join('\n');
}

/** Comma- or newline-separated `name=value` pairs for compact single-line inputs. */
export function parseKeyValueList(raw: string): Record<string, string> {
	const result: Record<string, string> = {};
	raw.split(/[,\n]/).forEach((entry) => {
		const text = entry.trim();
		if (!text) {
			return;
		}
		const at = text.indexOf('=');
		if (at < 1) {
			throw new Error(`Entry "${text}" must look like name=value.`);
		}
		const key = text.slice(0, at).trim();
		const value = text.slice(at + 1).trim();
		if (!key || !value) {
			throw new Error(`Entry "${text}" must have both a name and a value.`);
		}
		result[key] = value;
	});
	return result;
}

export function toKeyValueList(labels?: Record<string, string>): string {
	return Object.entries(labels ?? {})
		.map(([key, value]) => `${key}=${value}`)
		.join(', ');
}

/** One `target key=value, key2=value2` entry on each line. */
export function parseTargetLabelsInput(
	raw: string,
): Record<string, Record<string, string>> {
	const result: Record<string, Record<string, string>> = {};
	raw.split('\n').forEach((line) => {
		const text = line.trim();
		if (!text) {
			return;
		}
		const match = /^(\S+)\s+(.+)$/.exec(text);
		if (!match) {
			throw new Error(`Target label "${text}" must look like target key=value.`);
		}
		const [, target, rest] = match;
		const pairs = rest
			.split(',')
			.map((pair) => pair.trim())
			.filter(Boolean);
		if (pairs.length === 0) {
			throw new Error(`Target label "${text}" must look like target key=value.`);
		}
		if (!result[target]) {
			result[target] = {};
		}
		pairs.forEach((pair) => {
			const at = pair.indexOf('=');
			if (at < 1) {
				throw new Error(`Label "${pair}" must look like name=value.`);
			}
			result[target][pair.slice(0, at).trim()] = pair.slice(at + 1).trim();
		});
	});
	return result;
}

export function toTargetLabelsInput(
	targetLabels?: Record<string, Record<string, string>>,
): string {
	return Object.entries(targetLabels ?? {})
		.map(([target, labels]) => {
			const pairs = Object.entries(labels)
				.map(([key, value]) => `${key}=${value}`)
				.join(', ');
			return pairs ? `${target} ${pairs}` : '';
		})
		.filter(Boolean)
		.join('\n');
}

export function formatLabels(labels?: Record<string, unknown>): string {
	const entries = Object.entries(labels ?? {});
	if (entries.length === 0) {
		return '-';
	}
	return entries
		.map(
			([key, value]) =>
				`${key}=${typeof value === 'string' ? value : JSON.stringify(value)}`,
		)
		.join(', ');
}

export function summarizeSource(
	source: CollectorSource,
	status?: SourceStatusResponse,
	hasFailed = false,
): SourceSummary {
	const empty = { samples: '-', duration: '-', lastScrape: '-' };
	if (!source.enabled) {
		return { ...empty, label: 'Off', color: 'secondary' };
	}
	if (!status && !hasFailed) {
		return { ...empty, label: 'Checking', color: 'secondary' };
	}
	if (!status || status.error) {
		return { ...empty, label: 'Check failed', color: 'warning' };
	}
	if (status.targetsTotal === 0) {
		if (status.sampleMetrics.length > 0) {
			return {
				...empty,
				label: 'Receiving',
				lastScrape: formatRelativeTime(status.sampleMetrics[0].timestamp),
				color: 'success',
			};
		}
		return { ...empty, label: 'No data', color: 'secondary' };
	}

	const samples = status.targets
		.map((target) => target.samplesScraped)
		.filter((value): value is number => value !== undefined);
	const durations = status.targets
		.map((target) => target.scrapeDurationSeconds)
		.filter((value): value is number => value !== undefined);
	const scrapes = status.targets
		.map((target) => target.lastScrapeAt)
		.filter((value): value is string => Boolean(value))
		.sort((a, b) => Date.parse(a) - Date.parse(b));

	let color: SourceSummary['color'] = 'success';
	if (status.targetsUp === 0) {
		color = 'danger';
	} else if (status.targetsUp < status.targetsTotal) {
		color = 'warning';
	}
	return {
		label: `${status.targetsUp}/${status.targetsTotal} up`,
		samples:
			samples.length > 0
				? formatSampleCount(samples.reduce((sum, value) => sum + value, 0))
				: '-',
		duration: formatDurationMs(
			durations.length > 0 ? Math.max(...durations) : undefined,
		),
		lastScrape:
			scrapes.length > 0 ? formatRelativeTime(scrapes[scrapes.length - 1]) : '-',
		color,
	};
}

export function describeCluster(cluster: CollectorCluster): StatusView {
	if (cluster.collectorCount === 0) {
		return { label: 'Not installed', color: 'secondary' };
	}
	if (cluster.state === 'error') {
		return { label: 'Error', color: 'danger' };
	}
	if (cluster.state === 'disconnected') {
		return { label: 'Disconnected', color: 'danger' };
	}
	if (cluster.connectedCount < cluster.collectorCount) {
		return { label: 'Partly connected', color: 'warning' };
	}
	return { label: 'Connected', color: 'success' };
}

const VERSION_STATES: Record<ConfigVersionState, StatusView> = {
	pending: { label: 'Waiting', color: 'secondary' },
	sent: { label: 'Sent', color: 'warning' },
	applied: { label: 'Applied', color: 'success' },
	failed: { label: 'Failed', color: 'danger' },
};

export function describeVersionState(
	state: ConfigVersionState | '',
): StatusView {
	return state === ''
		? { label: 'None', color: 'secondary' }
		: VERSION_STATES[state];
}

export function describePipelineState(state: PipelineState): StatusView {
	switch (state) {
		case 'not_applied':
			return { label: 'Changes to apply', color: 'warning' };
		case 'removing':
			return { label: 'Runs until you apply', color: 'warning' };
		case 'removal_failed':
			return { label: 'Still runs, removal failed', color: 'danger' };
		default:
			return describeVersionState(state);
	}
}

const TARGET_STATES: Record<TargetState, StatusView> = {
	up: { label: 'Up', color: 'success' },
	down: { label: 'Down', color: 'danger' },
	no_data: { label: 'No data', color: 'secondary' },
};

export function describeTarget(state: TargetState): StatusView {
	return TARGET_STATES[state];
}

const LOCAL_ADDRESS =
	/^(https?:\/\/)(?:localhost|127(?:\.\d+){3}|\[::1\])(?=[:/]|$)/i;
const DOCKER_HOST = 'host.docker.internal';

export function getDefaultDataEndpoint(): string {
	const { protocol, hostname } = new URL(toContainerAddress(getBaseUrl()));
	return `${protocol}//${hostname}:4318`;
}

export function isValidPort(port: string): boolean {
	return /^\d+$/.test(port) && Number(port) >= 1 && Number(port) <= 65535;
}

export function isLocalAddress(address: string): boolean {
	return LOCAL_ADDRESS.test(address.trim());
}

/** In a container, localhost is the container itself. */
export function toContainerAddress(address: string): string {
	return address.trim().replace(LOCAL_ADDRESS, `$1${DOCKER_HOST}`);
}

const SETTINGS_KIND_LABELS: Record<SettingsChange['kind'], string> = {
	cluster: 'Cluster',
	secret: 'Secret',
	source: 'Source',
	pipeline: 'pipeline',
	order: 'pipelines',
};

/** For example "Logs pipeline". */
export function describeSettingsKind({ kind, signal }: SettingsChange): string {
	const label = SETTINGS_KIND_LABELS[kind];
	return signal
		? `${signal.charAt(0).toUpperCase()}${signal.slice(1)} ${label}`
		: label;
}
