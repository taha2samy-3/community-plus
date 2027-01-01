import type { FilterExpectation } from './types';

const TOKEN =
	/'(?:[^'\\]|\\.)*'?|"(?:[^"\\]|\\.)*"?|[()[\],]|!=|<>|<=|>=|=|<|>|[^\s()[\],=<>!'"]+|!/g;
const COMPARISONS = new Set(['=', '!=', '<>', '<', '<=', '>', '>=']);
const WORD_OPERATORS = new Set([
	'LIKE',
	'ILIKE',
	'CONTAINS',
	'REGEXP',
	'BETWEEN',
]);

interface State {
	expects: 'field' | 'operator' | 'value' | 'joiner';
	field: string;
	isList: boolean;
	isInList: boolean;
}

function next(state: State, token: string): State {
	const word = token.toUpperCase();
	if (state.isInList) {
		return token === ']' || token === ')'
			? { ...state, expects: 'joiner', isList: false, isInList: false }
			: state;
	}
	switch (state.expects) {
		case 'field':
			if (token === '(' || word === 'NOT') {
				return state;
			}
			return { ...state, expects: 'operator', field: token };
		case 'operator':
			if (word === 'NOT') {
				return state;
			}
			if (word === 'EXISTS') {
				return { ...state, expects: 'joiner' };
			}
			if (word === 'IN') {
				return { ...state, expects: 'value', isList: true };
			}
			if (COMPARISONS.has(token) || WORD_OPERATORS.has(word)) {
				return { ...state, expects: 'value' };
			}
			return state;
		case 'value':
			return state.isList && (token === '[' || token === '(')
				? { ...state, isInList: true }
				: { ...state, expects: 'joiner', isList: false };
		default:
			return word === 'AND' || word === 'OR'
				? { ...state, expects: 'field' }
				: state;
	}
}

/** Reads the filter up to the cursor, and tells what belongs there. */
export function expectationAt(
	text: string,
	position: number,
): FilterExpectation {
	const before = text.slice(0, position);
	const tokens = [...before.matchAll(TOKEN)];
	const last = tokens[tokens.length - 1];
	const isTyping =
		last !== undefined &&
		last.index + last[0].length === before.length &&
		!/^[()[\],]$/.test(last[0]) &&
		!(/^['"]/.test(last[0]) && last[0].length > 1 && /['"]$/.test(last[0]));
	const partial = isTyping ? last : undefined;
	const state = (partial ? tokens.slice(0, -1) : tokens).reduce<State>(
		(current, [token]) => next(current, token),
		{ expects: 'field', field: '', isList: false, isInList: false },
	);
	const at = {
		text: partial?.[0] ?? '',
		from: partial?.index ?? before.length,
	};
	switch (state.expects) {
		case 'operator':
			return { kind: 'operator', ...at, field: state.field };
		case 'value':
			return {
				kind: 'value',
				...at,
				field: state.field,
				needsBracket: state.isList && !state.isInList,
				isInList: state.isInList,
			};
		default:
			return { kind: state.expects, ...at };
	}
}

/** The names of the fields that a filter reads. */
export function fieldsOf(filter: string): string[] {
	const fields = new Set<string>();
	let state: State = {
		expects: 'field',
		field: '',
		isList: false,
		isInList: false,
	};
	[...filter.matchAll(TOKEN)].forEach(([token]) => {
		state = next(state, token);
		if (state.field) {
			fields.add(state.field);
		}
	});
	return [...fields];
}
