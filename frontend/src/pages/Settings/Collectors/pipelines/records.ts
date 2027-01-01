import type {
	PipelineSignal,
	PreviewRecord,
	PreviewSample,
} from 'api/collectors';

import type { KnownField } from '../suggest/types';
import type { FieldChange, SampleLine, SampleView } from './types';

const MAX_VALUES = 10;

function toText(value: unknown): string {
	if (value === undefined || value === null) {
		return '';
	}
	return typeof value === 'string' ? value : JSON.stringify(value);
}

/** All fields of a record by the names that steps use. */
export function fieldsOfRecord(
	signal: PipelineSignal,
	record: PreviewRecord | undefined,
): Map<string, string> {
	const fields = new Map<string, string>();
	if (!record) {
		return fields;
	}
	const own: Record<PipelineSignal, [string, unknown][]> = {
		logs: [
			['severity_text', record.severityText],
			['body', record.body],
			['trace_id', record.traceId],
			['span_id', record.spanId],
			['trace_flags', record.traceFlags],
		],
		traces: [
			['name', record.name],
			['kind_string', record.kind],
			['status_code_string', record.statusCode],
			['duration_ms', record.durationMs],
			['trace_id', record.traceId],
		],
		metrics: [
			['metric_name', record.name],
			['value', record.value],
		],
	};
	own[signal].forEach(([name, value]) => {
		const text = toText(value);
		if (text) {
			fields.set(name, text);
		}
	});
	Object.entries(record.attributes ?? {}).forEach(([name, value]) => {
		fields.set(name, toText(value));
	});
	Object.entries(record.resource ?? {}).forEach(([name, value]) => {
		// The same name can also be an attribute.
		fields.set(fields.has(name) ? `resource.${name}` : name, toText(value));
	});
	return fields;
}

/** Steps name fields with their place, and the data shows them without it. */
export function shortName(field: string): string {
	return field.replace(/^(?:attribute|resource)\./, '');
}

/** The fields that changed first, by step, and the others after them. */
export function compareFields(
	signal: PipelineSignal,
	sample: PreviewSample,
	pipelineId: string | undefined,
): FieldChange[] {
	const before = fieldsOfRecord(signal, sample.before);
	const after = sample.after
		? fieldsOfRecord(signal, sample.after)
		: new Map<string, string>();
	const changes = [...new Set([...before.keys(), ...after.keys()])].map(
		(field): FieldChange => {
			const events = (sample.events ?? []).filter(({ fields }) =>
				fields?.some((name) => shortName(name) === shortName(field)),
			);
			const last = events[events.length - 1];
			const isOwn = last && (last.pipelineId ?? '') === (pipelineId ?? '');
			return {
				field,
				before: before.get(field) ?? '',
				after: after.get(field) ?? '',
				step: isOwn ? last.step : 0,
				pipeline: last && !isOwn ? last.pipeline : undefined,
			};
		},
	);
	const order = ({ step, before: old, after: current }: FieldChange): number => {
		if (step > 0) {
			return step;
		}
		return sample.after && old !== current ? 500 : 1000;
	};
	return changes.sort((a, b) => order(a) - order(b));
}

export function toSampleLine(
	signal: PipelineSignal,
	record: PreviewRecord,
): SampleLine {
	switch (signal) {
		case 'logs':
			return { badge: record.severityText ?? '', text: record.body ?? '' };
		case 'traces':
			return {
				badge: record.statusCode ?? '',
				text: [
					record.name,
					record.resource?.['service.name'],
					record.durationMs === undefined
						? ''
						: `${Math.round(record.durationMs * 100) / 100} ms`,
				]
					.filter(Boolean)
					.join('  '),
			};
		default: {
			const labels = Object.entries(record.attributes ?? {})
				.map(([name, value]) => `${name}="${toText(value)}"`)
				.join(', ');
			const name = record.name ?? '';
			return { badge: '', text: labels ? `${name}{${labels}}` : name };
		}
	}
}

export function isShown(sample: PreviewSample, view: SampleView): boolean {
	switch (view) {
		case 'dropped':
			return Boolean(sample.dropped);
		case 'changed':
			return !sample.dropped && (sample.events?.length ?? 0) > 0;
		default:
			return true;
	}
}

/** The fields that arrive or that a step creates, with the step. */
export function knownFields(
	signal: PipelineSignal,
	samples: PreviewSample[],
	pipelineId: string | undefined,
): KnownField[] {
	const found = new Map<string, { values: Set<string>; step: number }>();
	const add = (name: string, value: string, step: number): void => {
		const field = found.get(name) ?? { values: new Set<string>(), step };
		if (field.values.size < MAX_VALUES) {
			field.values.add(value);
		}
		found.set(name, { ...field, step: Math.min(field.step, step) });
	};
	samples.forEach((sample) => {
		const before = fieldsOfRecord(signal, sample.before);
		before.forEach((value, name) => add(name, value, 0));
		fieldsOfRecord(signal, sample.after).forEach((value, name) => {
			const creator = sample.events?.find(
				({ fields, pipelineId: id }) =>
					(id ?? '') === (pipelineId ?? '') &&
					fields?.some((item) => shortName(item) === shortName(name)),
			);
			add(name, value, before.has(name) ? 0 : (creator?.step ?? 0));
		});
	});
	return [...found].map(([name, { values, step }]) => ({
		name,
		step,
		values: [...values],
	}));
}
