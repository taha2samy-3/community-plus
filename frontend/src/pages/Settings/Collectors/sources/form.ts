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
		k8sRole: spec.kubernetesPods?.role ?? 'pod',
		k8sAnnotationScrape: spec.kubernetesPods?.annotationScrape ?? false,
		podNamespaces: spec.kubernetesPods?.namespaces?.join(', ') ?? '',
		podSelector: spec.kubernetesPods?.labelSelector ?? '',
		podPort: spec.kubernetesPods?.port ?? '',
		sampleLimit: spec.sampleLimit ? String(spec.sampleLimit) : '',
		metricRelabelConfigs: spec.metricRelabelConfigs
			? spec.metricRelabelConfigs.map((rule) => ({
					...rule,
					sourceLabels: rule.sourceLabels ? [...rule.sourceLabels] : [],
				}))
			: [],
		paths: spec.paths?.join('\n') ?? '',
		excludePaths: spec.excludePaths?.join('\n') ?? '',
		lineStart: spec.lineStart ?? '',
		fromStart: spec.fromStart ?? false,
		namespaces: spec.namespaces?.join(', ') ?? '',
		excludeNamespaces: spec.excludeNamespaces?.join(', ') ?? '',
		channels: spec.channels?.join('\n') ?? '',
		units: spec.units?.join('\n') ?? '',
		priority: spec.priority ?? 'info',
		listenAddress: spec.listenAddress ?? '0.0.0.0:54526',
		transport: spec.transport ?? 'udp',
		syslogProtocol: spec.syslogProtocol ?? 'rfc5424',
		sqlDriver: spec.sqlDriver ?? 'postgres',
		sqlDatabase: spec.sqlDatabase ?? '',
		sqlQueries: spec.sqlQueries?.length
			? spec.sqlQueries.map((q) => ({
					...q,
					attributeColumns: q.attributeColumns ? [...q.attributeColumns] : [],
				}))
			: [{ sql: '', metricName: '', valueColumn: '', valueType: 'double' }],
		scrapers: spec.scrapers?.length
			? [...spec.scrapers]
			: ['brokers', 'topics', 'consumers'],
		protocolVersion: spec.protocolVersion ?? '',
		dockerEndpoint: spec.dockerEndpoint ?? 'unix:///var/run/docker.sock',
		excludedImages: spec.excludedImages?.join('\n') ?? '',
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
		const port = values.podPort.trim();
		spec.kubernetesPods = {
			...(values.k8sRole && values.k8sRole !== 'pod'
				? { role: values.k8sRole }
				: {}),
			...(namespaces.length > 0 ? { namespaces } : {}),
			...(labelSelector ? { labelSelector } : {}),
			...(port ? { port } : {}),
			...(values.k8sAnnotationScrape ? { annotationScrape: true } : {}),
		};
	} else {
		spec.targets = parseList(values.targets);
		const targetLabels = parseTargetLabelsInput(values.targetLabels);
		if (Object.keys(targetLabels).length > 0) {
			spec.targetLabels = targetLabels;
		}
	}
	const trimmedLimit = values.sampleLimit.trim();
	if (/^\d+$/.test(trimmedLimit)) {
		const parsedLimit = Number(trimmedLimit);
		if (
			Number.isSafeInteger(parsedLimit) &&
			parsedLimit >= 1 &&
			parsedLimit <= 10_000_000
		) {
			spec.sampleLimit = parsedLimit;
		}
	}
	if (values.metricRelabelConfigs.length > 0) {
		spec.metricRelabelConfigs = values.metricRelabelConfigs.map((rule) => {
			const needsSourceLabels =
				rule.action === 'drop' ||
				rule.action === 'keep' ||
				rule.action === 'replace';
			return {
				action: rule.action,
				...(needsSourceLabels && rule.sourceLabels?.length
					? { sourceLabels: rule.sourceLabels }
					: {}),
				...(rule.regex?.trim() ? { regex: rule.regex.trim() } : {}),
				...(rule.action === 'replace' && rule.targetLabel?.trim()
					? { targetLabel: rule.targetLabel.trim() }
					: {}),
				...(rule.action === 'replace' && rule.replacement?.trim()
					? { replacement: rule.replacement.trim() }
					: {}),
			};
		});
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
		if (kind !== 'kafka_metrics') {
			const targetLabels = parseTargetLabelsInput(values.targetLabels);
			if (Object.keys(targetLabels).length > 0) {
				spec.targetLabels = targetLabels;
			}
		}
	}
	if ((address === 'host' && kind !== 'memcached') || kind === 'haproxy') {
		if (values.tls || values.caFile || values.insecureSkipVerify) {
			spec.tls = true;
		}
		if (
			values.caFile &&
			(kind !== 'sql_query' || values.sqlDriver === 'postgres')
		) {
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
		case 'journald':
			return {
				...spec,
				units: parseList(values.units),
				priority: values.priority || 'info',
				fromStart: values.fromStart || undefined,
			};
		case 'syslog': {
			const labels = parseLabelsInput(values.labels);
			return {
				...spec,
				listenAddress: values.listenAddress.trim(),
				transport: values.transport,
				syslogProtocol: values.syslogProtocol,
				...(values.transport === 'tcp' && values.certFile
					? { certFile: values.certFile }
					: {}),
				...(values.transport === 'tcp' && values.keyFile
					? { keyFile: values.keyFile }
					: {}),
				...(values.transport === 'tcp' && values.caFile
					? { caFile: values.caFile }
					: {}),
				...(Object.keys(labels).length > 0 ? { labels } : {}),
			};
		}
		case 'sql_query':
			return {
				...spec,
				sqlDriver: values.sqlDriver,
				sqlDatabase: values.sqlDatabase.trim() || undefined,
				sqlQueries: values.sqlQueries
					.filter((q) => q.sql.trim() || q.metricName.trim() || q.valueColumn.trim())
					.map((q) => ({
						sql: q.sql.trim(),
						metricName: q.metricName.trim(),
						valueColumn: q.valueColumn.trim(),
						valueType: q.valueType || 'double',
						...(q.attributeColumns?.length
							? { attributeColumns: q.attributeColumns }
							: {}),
					})),
			};
		case 'kafka_metrics':
			return {
				...spec,
				scrapers:
					values.scrapers.length > 0
						? values.scrapers
						: ['brokers', 'topics', 'consumers'],
				protocolVersion: values.protocolVersion.trim() || undefined,
			};
		case 'docker_stats': {
			const excludedImages = parseList(values.excludedImages);
			return {
				...spec,
				dockerEndpoint:
					values.dockerEndpoint.trim() || 'unix:///var/run/docker.sock',
				...(excludedImages.length > 0 ? { excludedImages } : {}),
			};
		}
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
		if (!values.k8sAnnotationScrape && !values.podPort.trim()) {
			return values.k8sRole === 'pod'
				? 'Enter a pod port name or number'
				: 'Enter a port number or enable annotation discovery';
		}
	} else if (address && !values.targets.trim()) {
		return 'Enter at least one address';
	}
	if (values.kind === 'prometheus') {
		const rawLimit = values.sampleLimit.trim();
		if (rawLimit !== '') {
			const parsed = Number(rawLimit);
			if (
				!/^\d+$/.test(rawLimit) ||
				!Number.isSafeInteger(parsed) ||
				parsed < 1 ||
				parsed > 10_000_000
			) {
				return 'Sample limit must be a whole number between 1 and 10,000,000';
			}
		}
		for (let idx = 0; idx < values.metricRelabelConfigs.length; idx += 1) {
			const rule = values.metricRelabelConfigs[idx];
			const rowNum = idx + 1;
			const needsSourceLabels =
				rule.action === 'drop' ||
				rule.action === 'keep' ||
				rule.action === 'replace';
			if (
				needsSourceLabels &&
				(!rule.sourceLabels || rule.sourceLabels.length === 0)
			) {
				return `Metric relabel rule ${rowNum}: enter at least one source label`;
			}
			const needsRegex =
				rule.action === 'drop' ||
				rule.action === 'keep' ||
				rule.action === 'labeldrop' ||
				rule.action === 'labelkeep';
			if (needsRegex && !rule.regex?.trim()) {
				return `Metric relabel rule ${rowNum}: enter a regex`;
			}
			if (rule.action === 'replace' && !rule.targetLabel?.trim()) {
				return `Metric relabel rule ${rowNum}: enter a target label`;
			}
		}
	}
	if (values.kind === 'log_files' && !values.paths.trim()) {
		return 'Enter the path of a log file';
	}
	if (values.kind === 'syslog') {
		if (!values.listenAddress.trim()) {
			return 'Enter a listen address (host:port)';
		}
		if (
			values.transport === 'tcp' &&
			Boolean(values.certFile) !== Boolean(values.keyFile)
		) {
			return 'Choose both server certificate and key for syslog TLS';
		}
		if (values.transport === 'tcp' && values.caFile && !values.certFile) {
			return 'Client CA verification requires a server certificate and key';
		}
	}
	if (values.kind === 'sql_query') {
		if (values.sqlDriver === 'postgres' && !values.sqlDatabase.trim()) {
			return 'Enter a PostgreSQL database name';
		}
		const validQueries = values.sqlQueries.filter(
			(q) => q.sql.trim() && q.metricName.trim() && q.valueColumn.trim(),
		);
		if (validQueries.length === 0) {
			return 'Add at least one SQL query with metric name and value column';
		}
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
		const role = spec.kubernetesPods.role ?? 'pod';
		const roleLabel =
			role === 'service'
				? 'Services'
				: role === 'endpoints'
					? 'Endpoints'
					: 'Pods';
		const target = spec.kubernetesPods.port
			? `${roleLabel} :${spec.kubernetesPods.port}`
			: `${roleLabel} (prometheus.io/scrape)`;
		const parts = [target];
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
		case 'journald':
			return spec.units?.length
				? `Units: ${spec.units.join(', ')}`
				: `All units (${spec.priority ?? 'info'}+)`;
		case 'syslog':
			return `${(spec.transport ?? 'udp').toUpperCase()} ${spec.listenAddress ?? ''}`;
		case 'docker_stats':
			return spec.dockerEndpoint ?? 'unix:///var/run/docker.sock';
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
