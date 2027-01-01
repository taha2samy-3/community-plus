import type { CollectorCluster, CollectorSource } from 'api/collectors';

import { summarizeSpec } from './form';
import { sourceKindOf } from './kinds';

/**
 * Matches a collector source against a plain search string or structured tokens:
 * `cluster:prod`, `kind:postgresql`, `state:on`, `state:off`, with `-` negation.
 */
export function matchesSourceFilter(
	source: CollectorSource,
	clusters: CollectorCluster[],
	query: string,
): boolean {
	const tokens = query.trim().split(/\s+/).filter(Boolean);
	if (tokens.length === 0) {
		return true;
	}

	const clusterNames = clusters
		.filter(({ id }) => source.clusterIds.includes(id))
		.map(({ name }) => name.toLowerCase());
	const kindLabel = sourceKindOf(source.kind).label.toLowerCase();
	const kindKey = source.kind.toLowerCase();
	const specText = summarizeSpec(source).toLowerCase();
	const sourceName = source.name.toLowerCase();

	return tokens.every((rawToken) => {
		const negated = rawToken.startsWith('-') && rawToken.length > 1;
		const token = (negated ? rawToken.slice(1) : rawToken).toLowerCase();
		const colon = token.indexOf(':');
		let matched = false;

		if (colon > 0) {
			const key = token.slice(0, colon);
			const value = token.slice(colon + 1);
			const values = value.split(',').filter(Boolean);
			if (values.length === 0) {
				return true;
			}
			switch (key) {
				case 'cluster':
					matched = values.some((v) =>
						clusterNames.some((name) => name.includes(v)),
					);
					break;
				case 'kind':
				case 'type':
					matched = values.some((v) => kindKey.includes(v) || kindLabel.includes(v));
					break;
				case 'state':
				case 'status':
					matched = values.some((v) => {
						if (v === 'on' || v === 'enabled') {
							return source.enabled;
						}
						if (v === 'off' || v === 'disabled') {
							return !source.enabled;
						}
						return false;
					});
					break;
				default:
					matched =
						sourceName.includes(token) ||
						specText.includes(token) ||
						kindLabel.includes(token);
			}
		} else {
			matched =
				sourceName.includes(token) ||
				specText.includes(token) ||
				kindKey.includes(token) ||
				kindLabel.includes(token) ||
				clusterNames.some((name) => name.includes(token));
		}

		return negated ? !matched : matched;
	});
}
