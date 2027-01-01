import type { Completion, CompletionResult } from '@codemirror/autocomplete';
import type { PipelineSignal } from 'api/collectors';

/** What a filter expects at the cursor. */
export type FilterExpectation =
	| { kind: 'field'; text: string; from: number }
	| { kind: 'operator'; text: string; from: number; field: string }
	| {
			kind: 'value';
			text: string;
			from: number;
			field: string;
			/** The list of IN has no bracket yet. */
			needsBracket: boolean;
			isInList: boolean;
	  }
	| { kind: 'joiner'; text: string; from: number };

/** A field of the samples. */
export interface KnownField {
	name: string;
	/** The step that creates it, or 0 when it arrives with the data. */
	step: number;
	values: string[];
}

/** Suggests what can be at the cursor. Null for nothing. */
export type Suggest = (
	text: string,
	position: number,
) => Promise<CompletionResult | null>;

export interface Suggestions {
	filter: Suggest;
	field: Suggest;
	/** The name of a field, or a text in quotes. */
	fieldOrText: Suggest;
	metric: Suggest;
	/** The values that a field has. */
	valuesOf: (field: string) => Suggest;
}

export interface UseSuggestionsArgs {
	signal: PipelineSignal;
	known: KnownField[];
	/** Offers the length of whole traces, which only sample rules know. */
	hasTraceDuration?: boolean;
}

export type SuggestionOption = Completion;
