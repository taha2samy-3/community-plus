import type {
	PipelineSignal,
	PipelineSpec,
	PipelineStep,
	VersionChange,
} from 'api/collectors';

import {
	definitionOf,
	hasUnnamedFields,
	summarizeStep,
	touchedFields,
} from '../pipelines/steps';

export interface DiffLine {
	sign: '' | '+' | '−';
	title: string;
	text: string;
}

function toLine(
	signal: PipelineSignal,
	step: PipelineStep,
	sign: DiffLine['sign'],
): DiffLine {
	return {
		sign,
		title: definitionOf(signal, step)?.label ?? step.type,
		text: `${summarizeStep(step)}${step.disabled ? ' (off)' : ''}`,
	};
}

/** The steps of both versions in order, each once when it stayed. */
export function diffSteps(
	signal: PipelineSignal,
	before: PipelineStep[],
	after: PipelineStep[],
): DiffLine[] {
	const oldKeys = before.map((step) => JSON.stringify(step));
	const newKeys = after.map((step) => JSON.stringify(step));
	// The longest list of steps that both have, from each pair of places to the end.
	const common = Array.from({ length: before.length + 1 }, () =>
		new Array<number>(after.length + 1).fill(0),
	);
	for (let i = before.length - 1; i >= 0; i -= 1) {
		for (let j = after.length - 1; j >= 0; j -= 1) {
			common[i][j] =
				oldKeys[i] === newKeys[j]
					? common[i + 1][j + 1] + 1
					: Math.max(common[i + 1][j], common[i][j + 1]);
		}
	}
	const lines: DiffLine[] = [];
	let i = 0;
	let j = 0;
	while (i < before.length || j < after.length) {
		if (i < before.length && j < after.length && oldKeys[i] === newKeys[j]) {
			lines.push(toLine(signal, after[j], ''));
			i += 1;
			j += 1;
		} else if (
			i < before.length &&
			(j === after.length || common[i + 1][j] >= common[i][j + 1])
		) {
			lines.push(toLine(signal, before[i], '−'));
			i += 1;
		} else {
			lines.push(toLine(signal, after[j], '+'));
			j += 1;
		}
	}
	return lines;
}

export function diffPipeline(
	signal: PipelineSignal,
	before?: PipelineSpec,
	after?: PipelineSpec,
): DiffLine[] {
	const filterLine = (sign: DiffLine['sign'], spec: PipelineSpec): DiffLine => ({
		sign,
		title: 'Filter',
		text: spec.filter || 'everything',
	});
	const filters: DiffLine[] = [];
	if (before && after && (before.filter ?? '') === (after.filter ?? '')) {
		filters.push(filterLine('', after));
	} else {
		if (before) {
			filters.push(filterLine('−', before));
		}
		if (after) {
			filters.push(filterLine('+', after));
		}
	}
	return [
		...filters,
		...diffSteps(signal, before?.steps ?? [], after?.steps ?? []),
	];
}

const KINDS: Record<VersionChange['kind'], string> = {
	pipeline: 'pipeline',
	source: 'Source',
	address: 'The address for the data',
	labels: 'The labels of the cluster',
	destination: 'Destinations and queue settings',
	routing: 'Conditional routing rules',
	other: 'Settings that SigNoz writes itself',
};
const ACTIONS: Record<VersionChange['action'], string> = {
	added: 'added',
	removed: 'removed',
	changed: 'changed',
	moved: 'runs at another place in the order',
};

/** For example "Logs pipeline Checkout: changed". */
export function describeChange({ kind, action, name, signal }: VersionChange): {
	title: string;
	action: string;
} {
	const what =
		signal && kind === 'pipeline'
			? `${signal.charAt(0).toUpperCase()}${signal.slice(1)} ${KINDS[kind]}`
			: KINDS[kind];
	return {
		title: [what, name].filter(Boolean).join(' '),
		action: ACTIONS[action],
	};
}

export interface ChangedFields {
	signal: PipelineSignal;
	fields: string[];
	/** Some steps also change fields that they do not name. */
	hasMore: boolean;
}

/** The steps whose result can be different now. */
function changedSteps(
	spec?: PipelineSpec,
	other?: PipelineSpec,
): PipelineStep[] {
	const steps = (spec?.steps ?? []).filter(({ disabled }) => !disabled);
	if (!other || (spec?.filter ?? '') !== (other.filter ?? '')) {
		return steps;
	}
	const same = new Set(other.steps.map((step) => JSON.stringify(step)));
	return steps.filter((step) => !same.has(JSON.stringify(step)));
}

/** The fields that changed pipelines read, write or drop by, for each signal. */
export function changedFields(changes: VersionChange[]): ChangedFields[] {
	const bySignal = new Map<
		PipelineSignal,
		{ fields: Set<string>; hasMore: boolean }
	>();
	changes.forEach(({ kind, signal, before, after }) => {
		if (kind !== 'pipeline' || !signal) {
			return;
		}
		const { fields, hasMore } = bySignal.get(signal) ?? {
			fields: new Set<string>(),
			hasMore: false,
		};
		[before, after].forEach((spec) => {
			if (spec) {
				touchedFields(spec).forEach((field) => fields.add(field));
			}
		});
		bySignal.set(signal, {
			fields,
			hasMore:
				hasMore ||
				[...changedSteps(before, after), ...changedSteps(after, before)].some(
					hasUnnamedFields,
				),
		});
	});
	return [...bySignal].map(([signal, { fields, hasMore }]) => ({
		signal,
		fields: [...fields],
		hasMore,
	}));
}

/** Every text in a query, without the names of its own parts. */
export function textsOf(value: unknown): string[] {
	if (typeof value === 'string') {
		return [value];
	}
	return value && typeof value === 'object'
		? Object.values(value).flatMap(textsOf)
		: [];
}

/** The first of the fields that a query names, as a whole name. */
export function fieldInQuery(
	query: string,
	fields: string[],
): string | undefined {
	return fields.find((field) => {
		const name = normalizeField(field).replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
		return new RegExp(`(?<![\\w.])${name}(?![\\w.])`).test(query);
	});
}

function normalizeField(field: string): string {
	return field.replace(/^(?:attribute|resource)\./, '');
}

function addValue(
	map: Map<string, Set<string>>,
	field: string,
	value: string,
): void {
	const key = normalizeField(field);
	if (!key) {
		return;
	}
	const set = map.get(key) ?? new Set<string>();
	set.add(value);
	map.set(key, set);
}

function parseLiteralList(raw: string): string[] | null {
	const parts = raw
		.split(',')
		.map((part) => part.trim())
		.filter(Boolean);
	if (parts.length === 0) {
		return null;
	}
	const values: string[] = [];
	for (let i = 0; i < parts.length; i += 1) {
		const match = parts[i].match(/^(?:'([^']*)'|"([^"]*)")$/);
		if (!match) {
			return null;
		}
		values.push(match[1] ?? match[2] ?? '');
	}
	return values;
}

/**
 * Positive equality / IN constraints in a filter or PromQL query string.
 * When OR / NOT can widen a field, that field is left unconstrained unless
 * every OR branch constrains the same field to literal values.
 */
export function extractFilterValues(text: string): Map<string, Set<string>> {
	const result = new Map<string, Set<string>>();
	const trimmed = text.trim();
	if (!trimmed || /\bNOT\b/i.test(trimmed) || /!\s*\(/.test(trimmed)) {
		return result;
	}
	if (/\bOR\b/i.test(trimmed)) {
		const branches = trimmed.split(/\bOR\b/i).map(extractFilterValues);
		if (branches.length === 0 || branches.some((branch) => branch.size === 0)) {
			return result;
		}
		const [first, ...rest] = branches;
		first.forEach((values, key) => {
			if (rest.every((branch) => branch.has(key))) {
				const union = new Set<string>(values);
				rest.forEach((branch) => {
					branch.get(key)?.forEach((value) => union.add(value));
				});
				result.set(key, union);
			}
		});
		return result;
	}

	const eqRe =
		/(?:^|[\s(,{}])(?:(?:resource|attribute)\.)?(?:"([A-Za-z_][\w.-]*)"|([A-Za-z_][\w.-]*))\s*={1,2}\s*(?:'([^']*)'|"([^"]*)")/g;
	let match = eqRe.exec(trimmed);
	while (match !== null) {
		const field = match[1] ?? match[2] ?? '';
		const value = match[3] ?? match[4] ?? '';
		addValue(result, field, value);
		match = eqRe.exec(trimmed);
	}

	const inRe =
		/(?:^|[\s(,])(?:(?:resource|attribute)\.)?([A-Za-z_][\w.-]*)\s+IN\s*\(([^)]+)\)/gi;
	match = inRe.exec(trimmed);
	while (match !== null) {
		const fieldName = match[1] ?? '';
		const values = parseLiteralList(match[2] ?? '');
		if (values) {
			values.forEach((value) => addValue(result, fieldName, value));
		}
		match = inRe.exec(trimmed);
	}

	return result;
}

function collectStructuredFilters(
	value: unknown,
	out: Map<string, Set<string>>,
): void {
	if (!value || typeof value !== 'object') {
		return;
	}
	if (Array.isArray(value)) {
		value.forEach((item) => collectStructuredFilters(item, out));
		return;
	}
	const record = value as Record<string, unknown>;
	if (Array.isArray(record.items)) {
		const op = typeof record.op === 'string' ? record.op.toUpperCase() : 'AND';
		if (op === 'AND') {
			record.items.forEach((item) => {
				if (!item || typeof item !== 'object') {
					return;
				}
				const entry = item as Record<string, unknown>;
				const itemOp = typeof entry.op === 'string' ? entry.op.toLowerCase() : '';
				if (itemOp !== '=' && itemOp !== '==' && itemOp !== 'in') {
					return;
				}
				let key = '';
				if (typeof entry.key === 'string') {
					key = entry.key;
				} else if (entry.key && typeof entry.key === 'object') {
					const keyObj = entry.key as Record<string, unknown>;
					if (typeof keyObj.key === 'string') {
						key = keyObj.key;
					} else if (typeof keyObj.name === 'string') {
						key = keyObj.name;
					}
				}
				if (!key) {
					return;
				}
				if (typeof entry.value === 'string') {
					addValue(out, key, entry.value);
				} else if (Array.isArray(entry.value)) {
					entry.value.forEach((val) => {
						if (typeof val === 'string') {
							addValue(out, key, val);
						}
					});
				}
			});
		}
	}
	Object.values(record).forEach((child) => {
		if (typeof child === 'string') {
			extractFilterValues(child).forEach((values, key) => {
				values.forEach((v) => addValue(out, key, v));
			});
		} else {
			collectStructuredFilters(child, out);
		}
	});
}

function extractConditionValues(condition: unknown): Map<string, Set<string>> {
	if (!condition || typeof condition !== 'object') {
		return new Map();
	}
	const record = condition as Record<string, unknown>;
	const composite = record.compositeQuery as Record<string, unknown> | undefined;
	let queries: unknown[] | null = null;
	if (Array.isArray(composite?.queries)) {
		queries = composite.queries;
	} else if (Array.isArray(record.queries)) {
		queries = record.queries;
	}

	// For multi-query alerts, a field is constrained only if every query constrains it.
	if (queries && queries.length > 1) {
		const perQuery = queries.map((query) => {
			const map = new Map<string, Set<string>>();
			collectStructuredFilters(query, map);
			return map;
		});
		const merged = new Map<string, Set<string>>();
		const [first, ...rest] = perQuery;
		first.forEach((values, key) => {
			if (rest.every((item) => item.has(key))) {
				const union = new Set<string>(values);
				rest.forEach((item) => {
					item.get(key)?.forEach((v) => union.add(v));
				});
				merged.set(key, union);
			}
		});
		return merged;
	}

	const map = new Map<string, Set<string>>();
	collectStructuredFilters(condition, map);
	return map;
}

function setsOverlap(a: Set<string>, b: Set<string>): boolean {
	let overlap = false;
	a.forEach((value) => {
		if (b.has(value)) {
			overlap = true;
		}
	});
	return overlap;
}

interface PipelineValueScope {
	/** Positive values required by the pipeline's top-level filter (across before & after). */
	filterValues: Map<string, Set<string>>;
	/** Known literal values the pipeline reads in filters/where or writes to each field. */
	fieldValues: Map<string, Set<string>>;
	/** Fields written dynamically (from another field / rename / parse) where value is unknown. */
	dynamicFields: Set<string>;
}

function specValueScope(spec: PipelineSpec): PipelineValueScope {
	const filterValues = extractFilterValues(spec.filter ?? '');
	const fieldValues = new Map<string, Set<string>>();
	const dynamicFields = new Set<string>();

	filterValues.forEach((values, key) => {
		values.forEach((value) => addValue(fieldValues, key, value));
	});

	(spec.steps ?? [])
		.filter(({ disabled }) => !disabled)
		.forEach((step) => {
			if (step.where) {
				extractFilterValues(step.where).forEach((values, key) => {
					values.forEach((value) => addValue(fieldValues, key, value));
				});
			}
			(step.rules ?? []).forEach(({ where }) => {
				extractFilterValues(where).forEach((values, key) => {
					values.forEach((value) => addValue(fieldValues, key, value));
				});
			});
			switch (step.type) {
				case 'set':
					(step.fields ?? []).forEach(({ to, from, value }) => {
						if (!to) {
							return;
						}
						if (from) {
							dynamicFields.add(normalizeField(to));
						} else if (value !== undefined) {
							addValue(fieldValues, to, value);
						}
					});
					break;
				case 'map': {
					const target = step.to || step.from;
					if (target) {
						(step.values ?? []).forEach(({ to }) => {
							if (to) {
								addValue(fieldValues, target, to);
							}
						});
						if (step.else) {
							addValue(fieldValues, target, step.else);
						} else {
							dynamicFields.add(normalizeField(target));
						}
					}
					break;
				}
				case 'rename':
				case 'rename_metric':
					(step.fields ?? []).forEach(({ to }) => {
						if (to) {
							dynamicFields.add(normalizeField(to));
						}
					});
					break;
				default:
					break;
			}
		});

	return { filterValues, fieldValues, dynamicFields };
}

function mergeSpecScopes(specs: PipelineSpec[]): PipelineValueScope {
	const scopes = specs.map(specValueScope);
	const filterValues = new Map<string, Set<string>>();
	const fieldValues = new Map<string, Set<string>>();
	const dynamicFields = new Set<string>();

	if (scopes.length > 0) {
		const [first, ...rest] = scopes;
		first.filterValues.forEach((values, key) => {
			if (rest.every((scope) => scope.filterValues.has(key))) {
				const union = new Set<string>(values);
				rest.forEach((scope) => {
					scope.filterValues.get(key)?.forEach((value) => union.add(value));
				});
				filterValues.set(key, union);
			}
		});
	}

	scopes.forEach((scope) => {
		scope.dynamicFields.forEach((field) => dynamicFields.add(field));
		scope.fieldValues.forEach((values, key) => {
			values.forEach((value) => addValue(fieldValues, key, value));
		});
	});

	return { filterValues, fieldValues, dynamicFields };
}

/**
 * Returns the first touched field if any changed pipeline of `signal` can affect
 * an alert with the given `condition`. Skips pipelines whose filter or written
 * values are provably disjoint from the alert's filter values.
 */
export function affectedFieldInCondition(
	signal: PipelineSignal,
	changes: VersionChange[],
	condition: unknown,
): string | undefined {
	const query = textsOf(condition).join('\n');
	if (!query) {
		return undefined;
	}
	const alertValues = extractConditionValues(condition);

	const matches = changes.flatMap((change) => {
		if (change.kind !== 'pipeline' || change.signal !== signal) {
			return [];
		}
		const specs = [change.before, change.after].filter(
			(spec): spec is PipelineSpec => Boolean(spec),
		);
		if (specs.length === 0) {
			return [];
		}
		// Prefer fields directly touched by pipeline steps over top-level filter-only fields.
		const stepFields = specs.flatMap((spec) =>
			touchedFields({ steps: spec.steps }),
		);
		const fields = [...new Set([...stepFields, ...specs.flatMap(touchedFields)])];
		const scope = mergeSpecScopes(specs);

		let disjointByFilter = false;
		scope.filterValues.forEach((pipelineFilterVals, key) => {
			const alertVals = alertValues.get(key);
			if (!alertVals || scope.dynamicFields.has(key)) {
				return;
			}
			const combined = new Set<string>(pipelineFilterVals);
			scope.fieldValues.get(key)?.forEach((value) => combined.add(value));
			if (!setsOverlap(alertVals, combined)) {
				disjointByFilter = true;
			}
		});
		if (disjointByFilter) {
			return [];
		}

		return fields.filter((field) => {
			if (!fieldInQuery(query, [field])) {
				return false;
			}
			const key = normalizeField(field);
			const alertVals = alertValues.get(key);
			const pipelineVals = scope.fieldValues.get(key);
			if (
				alertVals &&
				pipelineVals &&
				pipelineVals.size > 0 &&
				!scope.dynamicFields.has(key) &&
				!setsOverlap(alertVals, pipelineVals)
			) {
				return false;
			}
			return true;
		});
	});

	return matches[0];
}
