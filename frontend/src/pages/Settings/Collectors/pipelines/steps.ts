import type {
	PipelineSignal,
	PipelineSpec,
	PipelineStep,
} from 'api/collectors';
import { fieldsOf } from '../suggest/filterContext';
import { quote } from '../suggest/options';

import { MASK_DATA, MASK_TEXT, PARSE_FORMATS, STEPS } from './constants';
import type { FieldAction, StepDefinition, StepDraft } from './types';

const MAX_NAMES = 3;

export function definitionOf(
	signal: PipelineSignal,
	step: PipelineStep,
): StepDefinition | undefined {
	return STEPS[signal].find(({ type }) => type === step.type);
}

function list(names: (string | undefined)[]): string {
	const known = names.filter(Boolean);
	const more = known.length - MAX_NAMES;
	return more > 0
		? `${known.slice(0, MAX_NAMES).join(', ')} and ${more} more`
		: known.join(', ');
}

function linkFields(step: PipelineStep): (string | undefined)[] {
	return [step.traceIdFrom, step.spanIdFrom, step.traceFlagsFrom];
}

function describe(step: PipelineStep): string {
	const fields = step.fields ?? [];
	switch (step.type) {
		case 'parse':
			return [
				PARSE_FORMATS.find(({ value }) => value === step.format)?.label,
				`in ${step.from || 'body'}`,
				step.prefix && `into ${step.prefix}*`,
			]
				.filter(Boolean)
				.join(' ');
		case 'severity':
		case 'time':
			return step.from ? `from ${step.from}` : '';
		case 'severity_filter':
			return [
				step.minSeverity ? `keep ${step.minSeverity}+` : '',
				step.keepWhere ? `except ${step.keepWhere}` : '',
			]
				.filter(Boolean)
				.join(' ');
		case 'delete_empty':
			return list(fields.map(({ from }) => from));
		case 'dedup':
			return [
				`every ${step.interval || '30s'}`,
				`into ${step.logCountAttribute || 'dedup_count'}`,
			].join(' ');
		case 'cumulative_to_delta':
			return list([
				...(step.includeMetrics ?? []),
				step.excludeMetrics?.length
					? `except ${step.excludeMetrics.length} metrics`
					: undefined,
			]);
		case 'logs_to_metrics':
			return step.metricName ? `count as ${step.metricName}` : '';
		case 'trace':
			return list(linkFields(step));
		case 'set':
			return list(
				fields.map(({ to, from, value }) => {
					if (!to) {
						return '';
					}
					return value === MASK_TEXT
						? `hide ${to}`
						: `${to} = ${from || value || "''"}`;
				}),
			);
		case 'map':
			return step.from ? `${step.from} to ${step.to || step.from}` : '';
		case 'rename':
		case 'rename_metric':
			return list(fields.map(({ from, to }) => (from ? `${from} to ${to}` : '')));
		case 'remove': {
			const names = list([...fields.map(({ from }) => from), step.pattern]);
			const removed = step.onlyListed ? `all except ${names}` : names;
			return step.combine ? `${removed}, then ${step.combine}` : removed;
		}
		case 'mask':
			return list([
				...(step.data ?? []).map((data) =>
					MASK_DATA.find(({ value }) => value === data)?.label.toLowerCase(),
				),
				...(step.patterns ?? []),
			]);
		case 'sample': {
			const count = step.rules?.length ?? 0;
			const rest = `${step.percent ?? 100}%`;
			if (count === 0) {
				return `keep ${rest}`;
			}
			return `${count} ${count === 1 ? 'rule' : 'rules'}, then ${rest} of the rest`;
		}
		default:
			return '';
	}
}

/** One line that says what a step does. */
export function summarizeStep(step: PipelineStep): string {
	const isFilter = step.type === 'drop' || step.type === 'keep';
	const where = step.where?.trim();
	if (isFilter) {
		return where || 'everything in the filter';
	}
	return [describe(step), where ? `where ${where}` : '']
		.filter(Boolean)
		.join(' ');
}

/** What is still empty. Such a step is left out of the preview. */
export function missingIn(step: PipelineStep, filter: string): string | null {
	const fields = step.fields ?? [];
	switch (step.type) {
		case 'parse':
			if (step.format === 'csv') {
				return step.csvHeaders?.some(Boolean) ? null : 'Enter the CSV column names';
			}
			if (step.pattern || (step.format !== 'regex' && step.format !== 'grok')) {
				return null;
			}
			return step.format === 'regex' ? 'Enter the regex' : 'Enter the pattern';
		case 'severity_filter':
			return step.minSeverity ? null : 'Choose the minimum severity';
		case 'delete_empty':
			return fields.some(({ from }) => from) ? null : 'Enter a field';
		case 'logs_to_metrics':
			return step.metricName?.trim() ? null : 'Enter a metric name';
		case 'severity':
			if (!step.from) {
				return 'Choose the field with the severity';
			}
			return step.values?.some(({ from }) => from.length > 0)
				? null
				: 'Enter the words of a severity';
		case 'time':
			if (!step.from) {
				return 'Choose the field with the time';
			}
			return step.format === '' ? 'Enter how it is written' : null;
		case 'trace':
			return linkFields(step).some(Boolean)
				? null
				: 'Choose the field with the trace ID';
		case 'set':
			return fields.some(({ to }) => to) ? null : 'Enter a field';
		case 'map':
			return step.from ? null : 'Choose the field to read';
		case 'rename':
		case 'rename_metric':
			return fields.some(({ from, to }) => from && to)
				? null
				: 'Enter the old and the new name';
		case 'remove':
			return step.pattern || fields.some(({ from }) => from)
				? null
				: 'Enter a field';
		case 'mask':
			return step.data?.length || step.patterns?.some(Boolean)
				? null
				: 'Choose what to hide';
		case 'keep':
			return step.where?.trim() ? null : 'Enter what to keep';
		case 'drop':
			return step.where?.trim() || filter.trim() ? null : 'Enter what to drop';
		case 'sample':
			return step.rules?.some(({ where }) => !where.trim())
				? 'Enter the condition of each rule'
				: null;
		default:
			return null;
	}
}

/** Leaves out the rows that are still empty. */
export function cleanStep(step: PipelineStep): PipelineStep {
	const where = step.where?.trim() || undefined;
	const fields = step.fields?.filter(({ from, to }) => {
		switch (step.type) {
			case 'set':
				return Boolean(to);
			case 'remove':
			case 'delete_empty':
				return Boolean(from);
			default:
				return Boolean(from && to);
		}
	});
	return {
		...step,
		where,
		keepWhere: step.keepWhere?.trim() || undefined,
		fields,
		to: step.type === 'map' ? step.to || step.from : step.to,
		values: step.values?.filter(({ from }) => from.length > 0),
		patterns: step.patterns?.filter(Boolean),
		csvHeaders: step.csvHeaders?.filter(Boolean),
		excludeFields: step.excludeFields?.filter(Boolean),
		includeMetrics: step.includeMetrics?.filter(Boolean),
		excludeMetrics: step.excludeMetrics?.filter(Boolean),
		groupBy: step.groupBy?.filter(Boolean),
	};
}

/**
 * The pipeline as the server takes it. Steps that are not ready are turned off, so that the
 * others keep their numbers, as are those after `until`.
 */
export function toPreviewSpec(
	filter: string,
	drafts: StepDraft[],
	until = drafts.length,
): PipelineSpec {
	return {
		filter: filter.trim() || undefined,
		steps: drafts.map(({ step }, index) =>
			index >= until || missingIn(step, filter)
				? { type: 'set', fields: [{ to: 'off', value: 'x' }], disabled: true }
				: cleanStep(step),
		),
	};
}

/** Every field or metric that a pipeline names. */
export function touchedFields({ filter, steps }: PipelineSpec): string[] {
	const names = steps
		.filter(({ disabled }) => !disabled)
		.flatMap((step) => [
			step.from,
			step.to,
			step.type === 'severity' || step.type === 'severity_filter'
				? 'severity_text'
				: undefined,
			...(step.type === 'trace' ? ['trace_id', ...linkFields(step)] : []),
			...fieldsOf(step.where ?? ''),
			...fieldsOf(step.keepWhere ?? ''),
			...(step.excludeFields ?? []),
			...(step.groupBy ?? []),
			...(step.includeMetrics ?? []),
			...(step.excludeMetrics ?? []),
			...(step.type === 'logs_to_metrics' && step.metricName
				? [step.metricName]
				: []),
			...(step.rules ?? []).flatMap(({ where }) => fieldsOf(where)),
			...(step.fields ?? []).flatMap(({ from, to }) => [from, to]),
		]);
	return [...new Set([...fieldsOf(filter ?? ''), ...names])].filter(
		(name): name is string => Boolean(name),
	);
}

/** Only the data shows which fields or metrics such a step changes. */
export function hasUnnamedFields(step: PipelineStep): boolean {
	switch (step.type) {
		case 'parse':
		case 'mask':
			return true;
		case 'remove':
			return Boolean(step.pattern || step.onlyListed);
		case 'drop':
		case 'keep':
			return fieldsOf(step.where ?? '').includes('metric_name');
		default:
			return false;
	}
}

export function addToFilter(
	filter: string,
	{ field, value }: FieldAction,
): string {
	const condition = `${field} = ${quote(value)}`;
	const text = filter.trim();
	if (!text) {
		return condition;
	}
	return /\bOR\b/i.test(text)
		? `(${text}) AND ${condition}`
		: `${text} AND ${condition}`;
}

/** The step that a click on a field of a sample stands for. */
export function stepForField(
	signal: PipelineSignal,
	action: FieldAction,
): PipelineStep | null {
	const { field } = action;
	switch (action.kind) {
		case 'mask':
			return {
				type: 'set',
				fields: [{ to: field, value: MASK_TEXT, ifExists: 'only' }],
			};
		case 'rename':
			return { type: 'rename', fields: [{ from: field, to: '' }] };
		case 'copy':
			return { type: 'set', fields: [{ to: '', from: field }] };
		case 'remove':
			return {
				type: 'remove',
				fields: [{ from: field }],
				...(signal === 'metrics' ? { combine: 'sum' } : {}),
			};
		case 'map':
			return { type: 'map', from: field, to: '', values: [{ from: [], to: '' }] };
		case 'drop':
		case 'keep':
			return { type: action.kind, where: `${field} = ${quote(action.value)}` };
		default:
			return null;
	}
}
