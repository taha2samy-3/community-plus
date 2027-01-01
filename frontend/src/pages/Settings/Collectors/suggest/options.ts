import type { CompletionResult } from '@codemirror/autocomplete';

import { BARE_VALUE } from './constants';
import type { KnownField, Suggest, SuggestionOption } from './types';

const MAX_DETAIL = 40;

export function quote(value: string): string {
	return BARE_VALUE.test(value)
		? value
		: `'${value.replace(/\\/g, '\\\\').replace(/'/g, "\\'")}'`;
}

export function unquote(text: string): string {
	return text.replace(/^['"]/, '').replace(/['"]$/, '').replace(/\\(.)/g, '$1');
}

/** The first option of each name wins, and those that start with the text come first. */
export function rank(
	options: SuggestionOption[],
	typed: string,
): SuggestionOption[] {
	const text = typed.toLowerCase();
	const seen = new Set<string>();
	const found = options.filter(({ label }) => {
		if (seen.has(label) || !label.toLowerCase().includes(text)) {
			return false;
		}
		seen.add(label);
		return true;
	});
	const starts = ({ label }: SuggestionOption): boolean =>
		label.toLowerCase().startsWith(text);
	return [...found.filter(starts), ...found.filter((item) => !starts(item))];
}

export function toResult(
	options: SuggestionOption[],
	typed: string,
	from: number,
	to: number,
): CompletionResult | null {
	const ranked = rank(options, typed);
	// The list is ranked already, so the editor must not filter it again.
	return ranked.length > 0 ? { from, to, options: ranked, filter: false } : null;
}

export function suggestFrom(options: SuggestionOption[]): Suggest {
	return (text) => Promise.resolve(toResult(options, text, 0, text.length));
}

function shorten(text: string): string {
	return text.length > MAX_DETAIL ? `${text.slice(0, MAX_DETAIL)}…` : text;
}

/** The fields that exist when a step starts. */
export function fieldsBefore(known: KnownField[], step: number): KnownField[] {
	return known.filter((field) => field.step < step);
}

export function toKnownOptions(known: KnownField[]): SuggestionOption[] {
	return known.map(({ name, step, values }) => ({
		label: name,
		detail: step > 0 ? `from step ${step}` : shorten(values[0] ?? ''),
	}));
}
