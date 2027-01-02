import type {
	CollectorSource,
	SourceKind,
	SourceSpec,
	SourceTelemetry,
} from 'api/collectors';

import type { CheckState, SourceFormValues, SourceSummary } from '../types';
import {
	formatCount,
	parseLabelsInput,
	parseTargetLabelsInput,
	toLabelsInput,
	toTargetLabelsInput,
} from '../utils';
import { sourceKindOf } from './kinds';

/** Names with commas or on lines of their own. */
export function parseList(raw: string): string[] {
	return raw
		.split(/[\n,]+/)
		.map((item) => item.trim())
		.filter(Boolean);
}

export function defaultScrapeInterval(kind: SourceKind): string {
	return kind === 'prometheus' ? '30s' : '60s';
}

export function toSourceFormValues(
	source: CollectorSource | null,
	defaultClusterIds: string[],
): SourceFormValues {
	const kind = source?.kind ?? 'prometheus';
	const spec = source?.spec ?? {};
	return {
		kind,
		name: source?.name ?? '',
		targets: spec.targets?.join('\n') ?? '',
		metricsPath: spec.metricsPath ?? '/metrics',
		scheme: spec.scheme ?? 'http',
		scrapeInterval: spec.scrapeInterval ?? defaultScrapeInterval(kind),
		scrapeTimeout: spec.scrapeTimeout ?? '',
		labels: toLabelsInput(spec.labels),
		targetLabels: toTargetLabelsInput(spec.targetLabels),
		authKind: spec.authKind ?? 'none',
		secretName: spec.secretName ?? '',
		username: spec.username ?? '',
		clientId: spec.clientId ?? '',
		tokenUrl: spec.tokenUrl ?? '',
		caFile: spec.caFile ?? '',
		certFile: spec.certFile ?? '',
		keyFile: spec.keyFile ?? '',
		tls: spec.tls ?? false,
		insecureSkipVerify: spec.insecureSkipVerify ?? false,
		databases: spec.databases?.join(', ') ?? '',
		excludeDatabases: spec.excludeDatabases?.join(', ') ?? '',
		discoveryMode: spec.kubernetesPods ? 'kubernetes_pods' : 'static',
		podNamespaces: spec.kubernetesPods?.namespaces?.join(', ') ?? '',
		podSelector: spec.kubernetesPods?.labelSelector ?? '',
		podPort: spec.kubernetesPods?.port ?? '',
		paths: spec.paths?.join('\n') ?? '',
		excludePaths: spec.excludePaths?.join('\n') ?? '',
		lineStart: spec.lineStart ?? '',
		fromStart: spec.fromStart ?? false,
		namespaces: spec.namespaces?.join(', ') ?? '',
		excludeNamespaces: spec.excludeNamespaces?.join(', ') ?? '',
		channels: spec.channels?.join('\n') ?? '',
		clusterIds: source?.clusterIds ?? defaultClusterIds,
		clusterOverrides: source?.clusterOverrides
			? { ...source.clusterOverrides }
			: {},
	};
}

/** Resets kind-specific fields when switching kind on a new source. */
export function resetSourceValuesForKind(
	prev: SourceFormValues,
	nextKind: SourceKind,
): SourceFormValues {
	if (prev.kind === nextKind) {
		return prev;
	}
	const fresh = toSourceFormValues(null, prev.clusterIds);
	return {
		...fresh,
		kind: nextKind,
		name: prev.name,
		scrapeInterval: defaultScrapeInterval(nextKind),
	};
}

function toPrometheusSpec(values: SourceFormValues): SourceSpec {
	const scrapeTimeout = values.scrapeTimeout.trim() || undefined;
	const spec: SourceSpec = {
		metricsPath: values.metricsPath,
		scheme: values.scheme,
		scrapeInterval: values.scrapeInterval,
		scrapeTimeout,
		authKind: values.authKind,
		labels: parseLabelsInput(values.labels),
	};
	if (values.discoveryMode === 'kubernetes_pods') {
		const namespaces = parseList(values.podNamespaces);
		const labelSelector = values.podSelector.trim();
		spec.kubernetesPods = {
			...(namespaces.length > 0 ? { namespaces } : {}),
			...(labelSelector ? { labelSelector } : {}),
			port: values.podPort.trim(),
		};
	} else {
		spec.targets = parseList(values.targets);
		const targetLabels = parseTargetLabelsInput(values.targetLabels);
		if (Object.keys(targetLabels).length > 0) {
			spec.targetLabels = targetLabels;
		}
	}
	if (values.caFile) {
		spec.caFile = values.caFile;
	}
	if (values.insecureSkipVerify) {
		spec.insecureSkipVerify = true;
	}
	const { secretName, username, clientId, tokenUrl } = values;
	switch (values.authKind) {
		case 'bearer':
			return { ...spec, secretName };
		case 'basic':
			return { ...spec, secretName, username };
		case 'oauth2':
			return { ...spec, secretName, clientId, tokenUrl };
		case 'mtls':
			return {
				...spec,
				certFile: values.certFile || undefined,
				keyFile: values.keyFile || undefined,
			};
		default:
			return spec;
	}
}

/** Only the fields that the kind uses, and saved ones that the form does not show. */
export function toSourceSpec(
	values: SourceFormValues,
	_saved?: SourceSpec,
): SourceSpec {
	const { kind } = values;
	const { address, login, hasInterval } = sourceKindOf(kind);
	if (kind === 'prometheus') {
		return toPrometheusSpec(values);
	}
	const spec: SourceSpec = {};
	if (hasInterval) {
		spec.scrapeInterval = values.scrapeInterval;
	}
	if (address) {
		spec.targets = parseList(values.targets);
		const labels = parseLabelsInput(values.labels);
		if (Object.keys(labels).length > 0) {
			spec.labels = labels;
		}
		const targetLabels = parseTargetLabelsInput(values.targetLabels);
		if (Object.keys(targetLabels).length > 0) {
			spec.targetLabels = targetLabels;
		}
	}
	if (address === 'host' && kind !== 'memcached') {
		if (values.tls || values.caFile || values.insecureSkipVerify) {
			spec.tls = true;
		}
		if (values.caFile) {
			spec.caFile = values.caFile;
		}
		if (values.insecureSkipVerify) {
			spec.insecureSkipVerify = true;
		}
	}
	if (login) {
		spec.username = values.username || undefined;
		spec.secretName = values.secretName || undefined;
	}
	switch (kind) {
		case 'postgresql': {
			const databases = parseList(values.databases);
			const excludeDatabases = parseList(values.excludeDatabases);
			return {
				...spec,
				...(databases.length > 0 ? { databases } : {}),
				...(excludeDatabases.length > 0 ? { excludeDatabases } : {}),
			};
		}
		case 'log_files':
			return {
				...spec,
				paths: parseList(values.paths),
				excludePaths: parseList(values.excludePaths),
				lineStart: values.lineStart || undefined,
				fromStart: values.fromStart || undefined,
			};
		case 'kubernetes_logs':
			return {
				...spec,
				namespaces: parseList(values.namespaces),
				excludeNamespaces: parseList(values.excludeNamespaces),
			};
		case 'windows_events':
			return { ...spec, channels: parseList(values.channels) };
		default:
			return spec;
	}
}

export function missingInSource(values: SourceFormValues): string | null {
	const { address, login, needsUser } = sourceKindOf(values.kind);
	if (!values.name.trim()) {
		return 'Enter a name';
	}
	if (
		values.kind === 'prometheus' &&
		values.discoveryMode === 'kubernetes_pods'
	) {
		if (!values.podPort.trim()) {
			return 'Enter a pod port name or number';
		}
	} else if (address && !values.targets.trim()) {
		return 'Enter at least one address';
	}
	if (values.kind === 'log_files' && !values.paths.trim()) {
		return 'Enter the path of a log file';
	}
	if (login === 'required' && !values.username.trim()) {
		return 'Enter the user';
	}
	if (login === 'required' && !values.secretName) {
		return 'Choose the password';
	}
	if (login && values.username.trim() && !values.secretName) {
		return 'Choose the password of the user';
	}
	if (needsUser && values.secretName && !values.username.trim()) {
		return 'Enter the user of the password';
	}
	return null;
}

/** What a source reads, in one line. */
export function summarizeSpec({ kind, spec }: CollectorSource): string {
	if (spec.kubernetesPods) {
		const parts = [`Pods :${spec.kubernetesPods.port ?? ''}`];
		if (spec.kubernetesPods.namespaces?.length) {
			parts.push(`in ${spec.kubernetesPods.namespaces.join(', ')}`);
		}
		if (spec.kubernetesPods.labelSelector) {
			parts.push(`(${spec.kubernetesPods.labelSelector})`);
		}
		return parts.join(' ');
	}
	if (spec.targets?.length) {
		return spec.targets.join(', ');
	}
	switch (kind) {
		case 'log_files':
			return spec.paths?.join(', ') ?? '';
		case 'windows_events':
			return spec.channels?.join(', ') ?? '';
		case 'kubernetes_logs':
			if (spec.namespaces?.length) {
				return `Namespaces ${spec.namespaces.join(', ')}`;
			}
			return spec.excludeNamespaces?.length
				? `All namespaces except ${spec.excludeNamespaces.join(', ')}`
				: 'All namespaces';
		case 'kubernetes_metrics':
			return 'Every node';
		case 'host_metrics':
			return 'Every machine';
		default:
			return 'The whole cluster';
	}
}

/** The state of a source from what the collectors counted. */
export function summarizeCounts(
	source: CollectorSource,
	counts: SourceTelemetry | undefined,
	check: CheckState,
): SourceSummary {
	const empty = { samples: '-', duration: '-', lastScrape: '-' };
	if (!source.enabled) {
		return { ...empty, label: 'Off', color: 'secondary' };
	}
	if (!counts && check !== 'done') {
		return check === 'failed'
			? { ...empty, label: 'Check failed', color: 'warning' }
			: { ...empty, label: 'Checking', color: 'secondary' };
	}
	const samples = counts ? formatCount(counts.received) : '-';
	if (counts && counts.errors > 0) {
		return {
			...empty,
			samples,
			label: counts.received > 0 ? 'Some reads fail' : 'Cannot read',
			color: counts.received > 0 ? 'warning' : 'danger',
		};
	}
	return counts && counts.received > 0
		? { ...empty, samples, label: 'Receiving', color: 'success' }
		: { ...empty, label: 'No data', color: 'secondary' };
}

/** A name that is free, for a source that is added with one click. */
export function freeName(kind: SourceKind, taken: string[]): string {
	const base = kind.replaceAll('_', '-');
	let name = base;
	for (let number = 2; taken.includes(name); number += 1) {
		name = `${base}-${number}`;
	}
	return name;
}
