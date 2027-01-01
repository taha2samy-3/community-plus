import { useMemo } from 'react';
import { useQueryClient } from 'react-query';
import { getFieldsKeys, getFieldsValues } from 'api/generated/services/fields';
import { listMetrics } from 'api/generated/services/metrics';
import { TelemetrytypesSignalDTO } from 'api/generated/services/sigNoz.schemas';
import type { PipelineSignal } from 'api/collectors';

import {
	JOINERS,
	OPERATORS,
	OWN_FIELDS,
	OWN_VALUES,
	SUGGESTION_LIMIT,
	SUGGESTION_STALE_MS,
	TRACE_DURATION,
} from './constants';
import { expectationAt } from './filterContext';
import { quote, toKnownOptions, toResult, unquote } from './options';
import type {
	Suggest,
	SuggestionOption,
	Suggestions,
	UseSuggestionsArgs,
} from './types';

const SIGNALS: Record<PipelineSignal, TelemetrytypesSignalDTO> = {
	logs: TelemetrytypesSignalDTO.logs,
	traces: TelemetrytypesSignalDTO.traces,
	metrics: TelemetrytypesSignalDTO.metrics,
};
const METRIC_NAME = 'metric_name';

/** Everything that can be typed in a pipeline: names, values, operators and metrics. */
export function useSuggestions({
	signal,
	known,
	hasTraceDuration = false,
}: UseSuggestionsArgs): Suggestions {
	const queryClient = useQueryClient();

	return useMemo(() => {
		// A search that fails must not stop typing, so it only suggests nothing.
		const search = <T>(key: string[], fetch: () => Promise<T[]>): Promise<T[]> =>
			queryClient
				.fetchQuery(['collectors', 'suggest', signal, ...key], fetch, {
					staleTime: SUGGESTION_STALE_MS,
					retry: false,
				})
				.catch(() => []);

		const metrics = (text: string): Promise<SuggestionOption[]> =>
			search(['metrics', text], async () => {
				const { data } = await listMetrics({
					searchText: text,
					limit: SUGGESTION_LIMIT,
				});
				return (data.metrics ?? []).map(({ metricName, type }) => ({
					label: metricName,
					detail: type,
				}));
			});

		const fields = async (text: string): Promise<SuggestionOption[]> => {
			const found = await search<SuggestionOption>(['keys', text], async () => {
				const { data } = await getFieldsKeys({
					signal: SIGNALS[signal],
					searchText: text,
					limit: SUGGESTION_LIMIT,
				});
				return Object.values(data.keys ?? {})
					.flat()
					.map(({ name, fieldContext }) => ({
						label: name,
						detail: fieldContext,
					}));
			});
			return [
				...toKnownOptions(known),
				...(hasTraceDuration ? [TRACE_DURATION] : []),
				...OWN_FIELDS[signal],
				...found,
			];
		};

		const values = async (
			field: string,
			text: string,
		): Promise<SuggestionOption[]> => {
			if (field === METRIC_NAME) {
				return metrics(text);
			}
			const own = OWN_VALUES[field];
			if (own) {
				return own.map((label) => ({ label }));
			}
			const seen = known.find(({ name }) => name === field)?.values ?? [];
			const found = await search<string>(['values', field, text], async () => {
				const { data } = await getFieldsValues({
					signal: SIGNALS[signal],
					name: field,
					searchText: text,
					limit: SUGGESTION_LIMIT,
				});
				const { stringValues, numberValues, boolValues } = data.values ?? {};
				return [
					...(stringValues ?? []),
					...(numberValues ?? []).map(String),
					...(boolValues ?? []).map(String),
				].filter(Boolean);
			});
			return [...seen, ...found].map((label) => ({ label }));
		};

		const field: Suggest = async (text) =>
			toResult(await fields(text), text, 0, text.length);

		const filter: Suggest = async (text, position) => {
			const expected = expectationAt(text, position);
			const finish = (
				options: SuggestionOption[],
				typed = expected.text,
			): ReturnType<Suggest> =>
				Promise.resolve(toResult(options, typed, expected.from, position));
			const spaced = (options: SuggestionOption[]): SuggestionOption[] =>
				options.map((option) => ({ ...option, apply: `${option.label} ` }));
			switch (expected.kind) {
				case 'field':
					return finish(spaced(await fields(expected.text)));
				case 'operator':
					return finish(spaced(OPERATORS));
				case 'joiner':
					return finish(spaced(JOINERS));
				default: {
					const typed = unquote(expected.text);
					const found = await values(expected.field, typed);
					return finish(
						found.map((option) => {
							const value = quote(option.label);
							return {
								...option,
								apply: expected.needsBracket ? `[${value}]` : value,
							};
						}),
						typed,
					);
				}
			}
		};

		return {
			filter,
			field,
			fieldOrText: async (text): ReturnType<Suggest> => {
				if (/^['"]/.test(text)) {
					return null;
				}
				const options = await fields(text);
				const isField = options.some(({ label }) => label === text);
				return toResult(
					text && !isField
						? [...options, { label: text, detail: 'use as text', apply: `'${text}'` }]
						: options,
					text,
					0,
					text.length,
				);
			},
			metric: async (text): ReturnType<Suggest> =>
				toResult(await metrics(text), text, 0, text.length),
			valuesOf:
				(name): Suggest =>
				async (text) =>
					name ? toResult(await values(name, text), text, 0, text.length) : null,
		};
	}, [queryClient, signal, known, hasTraceDuration]);
}
