import type { CollectorCluster, CollectorInstance } from 'api/collectors';

export interface QueryFilterToken {
	field: string;
	values: string[];
	negated: boolean;
}

export interface ParsedFleetQuery {
	tokens: QueryFilterToken[];
	terms: string[];
	excludedTerms: string[];
}

export interface LabelSuggestions {
	keys: string[];
	valuesByKey: Record<string, string[]>;
}

const KNOWN_FIELDS = new Set([
	'status',
	'state',
	'health',
	'platform',
	'os',
	'version',
	'cluster',
	'ephemeral',
	'incompatible',
	'drifted',
	'label',
]);

/** Parses Bindplane-style tokens such as `status:error,disconnected -version:0.167.0 -prod`. */
export function parseFleetQuery(raw: string): ParsedFleetQuery {
	const tokens: QueryFilterToken[] = [];
	const terms: string[] = [];
	const excludedTerms: string[] = [];

	raw
		.trim()
		.split(/\s+/)
		.filter(Boolean)
		.forEach((part) => {
			const negated = part.startsWith('-') && part.length > 1;
			const body = negated ? part.slice(1) : part;
			const colon = body.indexOf(':');
			if (colon > 0) {
				const field = body.slice(0, colon).toLowerCase();
				const valueText = body.slice(colon + 1).toLowerCase();
				if (KNOWN_FIELDS.has(field) && valueText) {
					const values = valueText
						.split(',')
						.map((item) => item.trim())
						.filter(Boolean);
					if (values.length > 0) {
						tokens.push({ field, values, negated });
						return;
					}
				}
			}
			if (negated) {
				excludedTerms.push(body.toLowerCase());
			} else {
				terms.push(part.toLowerCase());
			}
		});

	return { tokens, terms, excludedTerms };
}

function collectorStatuses(collector: CollectorInstance): string[] {
	const out = new Set<string>([collector.state.toLowerCase()]);
	if (collector.configState === 'failed') {
		out.add('error');
		out.add('failed');
	}
	if (collector.incompatible) {
		out.add('incompatible');
		out.add('warning');
	}
	if (collector.drifted) {
		out.add('drifted');
	}
	if (collector.ephemeral) {
		out.add('ephemeral');
	}
	return [...out];
}

function matchesLabelToken(
	labels: Record<string, string> | undefined,
	values: string[],
): boolean {
	if (!labels) {
		return false;
	}
	return values.some((value) => {
		const eq = value.indexOf('=');
		if (eq > 0) {
			const key = value.slice(0, eq);
			const expected = value.slice(eq + 1);
			return Object.entries(labels).some(
				([k, v]) => k.toLowerCase() === key && v.toLowerCase() === expected,
			);
		}
		return Object.entries(labels).some(
			([k, v]) =>
				k.toLowerCase().includes(value) || v.toLowerCase().includes(value),
		);
	});
}

function matchesBool(actual: boolean | undefined, values: string[]): boolean {
	const flag = Boolean(actual);
	return values.some((value) => {
		if (value === 'true') {
			return flag;
		}
		if (value === 'false') {
			return !flag;
		}
		return false;
	});
}

function matchCollectorToken(
	collector: CollectorInstance,
	cluster: CollectorCluster,
	token: QueryFilterToken,
): boolean {
	const os =
		`${collector.details.os ?? ''} ${collector.details.osDetails ?? ''}`.toLowerCase();
	const version = collector.version.toLowerCase();
	const statuses = collectorStatuses(collector);
	const health = cluster.health?.state.toLowerCase() ?? 'unknown';

	switch (token.field) {
		case 'status':
		case 'state':
			return token.values.some(
				(value) => statuses.includes(value) || value === health,
			);
		case 'health':
			return token.values.includes(health);
		case 'platform':
		case 'os':
			return token.values.some((value) => os.includes(value));
		case 'version':
			return token.values.some((value) => version.includes(value));
		case 'cluster':
			return token.values.some((value) =>
				cluster.name.toLowerCase().includes(value),
			);
		case 'ephemeral':
			return matchesBool(collector.ephemeral, token.values);
		case 'incompatible':
			return matchesBool(collector.incompatible, token.values);
		case 'drifted':
			return matchesBool(collector.drifted, token.values);
		case 'label':
			return (
				matchesLabelToken(collector.labels, token.values) ||
				matchesLabelToken(cluster.labels, token.values)
			);
		default:
			return true;
	}
}

function matchClusterToken(
	cluster: CollectorCluster,
	token: QueryFilterToken,
): boolean {
	const health = cluster.health?.state.toLowerCase() ?? 'unknown';
	const state = cluster.state.toLowerCase();
	switch (token.field) {
		case 'cluster':
			return token.values.some((value) =>
				cluster.name.toLowerCase().includes(value),
			);
		case 'health':
			return token.values.includes(health);
		case 'status':
		case 'state':
			return token.values.some(
				(value) =>
					value === state ||
					value === health ||
					(value === 'failed' && cluster.configState === 'failed'),
			);
		case 'label':
			return matchesLabelToken(cluster.labels, token.values);
		default:
			// Collector-specific tokens are evaluated on individual rows.
			return false;
	}
}

export function matchesCollectorQuery(
	collector: CollectorInstance,
	cluster: CollectorCluster,
	query: ParsedFleetQuery,
): boolean {
	const tokensOk = query.tokens.every((token) => {
		const matched = matchCollectorToken(collector, cluster, token);
		return token.negated ? !matched : matched;
	});
	if (!tokensOk) {
		return false;
	}
	const haystack = [
		collector.instanceUid,
		collector.version,
		collector.details.host,
		collector.details.node,
		collector.details.pod,
		collector.details.address,
		collector.details.osDetails,
		collector.details.os,
		cluster.name,
	]
		.filter(Boolean)
		.join(' ')
		.toLowerCase();
	if (query.excludedTerms.some((term) => haystack.includes(term))) {
		return false;
	}
	return (
		query.terms.length === 0 ||
		query.terms.every((term) => haystack.includes(term))
	);
}

export function matchesClusterQuery(
	cluster: CollectorCluster,
	query: ParsedFleetQuery,
): boolean {
	if (
		query.tokens.length === 0 &&
		query.terms.length === 0 &&
		query.excludedTerms.length === 0
	) {
		return true;
	}
	if (query.tokens.length > 0) {
		const onlyClusterTokens = query.tokens.every(
			(token) =>
				token.field === 'cluster' ||
				token.field === 'health' ||
				token.field === 'status' ||
				token.field === 'state' ||
				token.field === 'label',
		);
		if (!onlyClusterTokens) {
			return false;
		}
		const tokensOk = query.tokens.every((token) => {
			const matched = matchClusterToken(cluster, token);
			return token.negated ? !matched : matched;
		});
		if (!tokensOk) {
			return false;
		}
	}
	const name = cluster.name.toLowerCase();
	if (query.excludedTerms.some((term) => name.includes(term))) {
		return false;
	}
	return (
		query.terms.length === 0 || query.terms.every((term) => name.includes(term))
	);
}

/** Collects real label keys and values reported by clusters and collectors (no fake presets). */
export function extractLabelSuggestions(
	clusters: CollectorCluster[],
	extraCollectors: CollectorInstance[] = [],
): LabelSuggestions {
	const valuesMap = new Map<string, Set<string>>();
	const add = (labels?: Record<string, string>): void => {
		if (!labels) {
			return;
		}
		Object.entries(labels).forEach(([key, value]) => {
			const k = key.trim();
			const v = value.trim();
			if (!k) {
				return;
			}
			let set = valuesMap.get(k);
			if (!set) {
				set = new Set<string>();
				valuesMap.set(k, set);
			}
			if (v) {
				set.add(v);
			}
		});
	};

	clusters.forEach((cluster) => {
		add(cluster.labels);
		cluster.collectors?.forEach((collector) => add(collector.labels));
	});
	extraCollectors.forEach((collector) => add(collector.labels));

	const keys = [...valuesMap.keys()].sort((a, b) => a.localeCompare(b));
	const valuesByKey: Record<string, string[]> = {};
	keys.forEach((key) => {
		valuesByKey[key] = [...(valuesMap.get(key) ?? [])].sort((a, b) =>
			a.localeCompare(b),
		);
	});
	return { keys, valuesByKey };
}
