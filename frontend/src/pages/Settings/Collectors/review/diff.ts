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
		const name = field
			.replace(/^(?:attribute|resource)\./, '')
			.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
		return new RegExp(`(?<![\\w.])${name}(?![\\w.])`).test(query);
	});
}
