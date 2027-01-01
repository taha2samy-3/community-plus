import type { PipelineSignal } from 'api/collectors';

import type { SuggestionOption } from './types';

export const SUGGESTION_LIMIT = 50;
export const SUGGESTION_STALE_MS = 60_000;

/** Fields that the data has of its own, and that the field search does not always return. */
export const OWN_FIELDS: Record<PipelineSignal, SuggestionOption[]> = {
	logs: [
		{ label: 'body', detail: 'the text of the log' },
		{ label: 'severity_text', detail: 'severity' },
		{ label: 'severity_number', detail: '1 to 24' },
		{ label: 'trace_id', detail: 'trace' },
	],
	traces: [
		{ label: 'name', detail: 'name of the span' },
		{ label: 'has_error', detail: 'true or false' },
		{ label: 'duration_ms', detail: 'of the span' },
		{ label: 'kind_string', detail: 'Server, Client, …' },
		{ label: 'status_code_string', detail: 'Ok, Error, Unset' },
	],
	metrics: [{ label: 'metric_name', detail: 'name of the metric' }],
};

export const TRACE_DURATION: SuggestionOption = {
	label: 'trace_duration_ms',
	detail: 'of the whole trace',
};

/** Values that are known without a search. */
export const OWN_VALUES: Record<string, string[]> = {
	severity_text: ['TRACE', 'DEBUG', 'INFO', 'WARN', 'ERROR', 'FATAL'],
	severity_number: ['1', '5', '9', '13', '17', '21'],
	has_error: ['true', 'false'],
	kind_string: [
		'Server',
		'Client',
		'Internal',
		'Producer',
		'Consumer',
		'Unspecified',
	],
	status_code_string: ['Ok', 'Error', 'Unset'],
	duration_ms: ['100', '500', '1000'],
	trace_duration_ms: ['500', '1000', '5000'],
};

/** Written without quotes. */
export const BARE_VALUE = /^(?:-?\d+(?:\.\d+)?|true|false)$/;

export const OPERATORS: SuggestionOption[] = [
	{ label: '=', detail: 'is' },
	{ label: '!=', detail: 'is not, also without the field' },
	{ label: 'IN', detail: 'is one of' },
	{ label: 'NOT IN', detail: 'is none of' },
	{ label: 'CONTAINS', detail: 'has this text in it' },
	{ label: 'NOT CONTAINS' },
	{ label: 'LIKE', detail: '% stands for any text' },
	{ label: 'NOT LIKE' },
	{ label: 'REGEXP', detail: 'matches a regex' },
	{ label: 'EXISTS', detail: 'has the field' },
	{ label: 'NOT EXISTS' },
	{ label: '>' },
	{ label: '>=' },
	{ label: '<' },
	{ label: '<=' },
];

export const JOINERS: SuggestionOption[] = [
	{ label: 'AND', detail: 'both' },
	{ label: 'OR', detail: 'one of them' },
];
