import {
	acceptCompletion,
	autocompletion,
	closeBrackets,
	type CompletionContext,
	type CompletionResult,
	selectedCompletionIndex,
	startCompletion,
} from '@codemirror/autocomplete';
import {
	EditorState,
	type Extension,
	StateEffect,
	StateField,
} from '@codemirror/state';
import {
	Decoration,
	type DecorationSet,
	EditorView,
	MatchDecorator,
	tooltips,
	ViewPlugin,
	type ViewUpdate,
} from '@codemirror/view';

import type { Suggest } from './types';

const FONT = 'var(--code-small-400-font-family)';

export const fieldTheme: Extension = EditorView.theme({
	'&': { background: 'transparent', color: 'var(--l1-foreground)' },
	'&.cm-focused': { outline: 'none' },
	'.cm-scroller': {
		fontFamily: FONT,
		fontSize: 'var(--code-small-400-font-size)',
		lineHeight: '20px',
		scrollbarWidth: 'none',
	},
	'.cm-content': { padding: '5px 0', caretColor: 'var(--l1-foreground)' },
	'.cm-line': { padding: '0 10px' },
	'.cm-cursor': { borderLeftColor: 'var(--l1-foreground)' },
	'.cm-placeholder': { color: 'var(--l3-foreground)' },
	'.cm-filter-text': { color: 'var(--callout-success-title)' },
	'.cm-filter-word': { color: 'var(--callout-primary-title)' },
	'.cm-tooltip.cm-tooltip-autocomplete': {
		background: 'var(--l2-background)',
		border: '1px solid var(--l2-border)',
		borderRadius: 'var(--radius-2)',
		boxShadow: '0 12px 32px rgb(0 0 0 / 30%)',
		padding: '4px',
		zIndex: '1100',
	},
	'.cm-tooltip.cm-tooltip-autocomplete > ul': {
		fontFamily: FONT,
		fontSize: 'var(--code-small-400-font-size)',
		maxHeight: '260px',
		minWidth: '240px',
		maxWidth: 'min(520px, 90vw)',
	},
	'.cm-tooltip.cm-tooltip-autocomplete > ul > li': {
		display: 'flex',
		justifyContent: 'space-between',
		gap: '16px',
		padding: '5px 8px',
		borderRadius: 'var(--radius-1)',
		color: 'var(--l1-foreground)',
	},
	'.cm-tooltip.cm-tooltip-autocomplete > ul > li[aria-selected]': {
		background: 'var(--l3-background)',
		color: 'var(--l1-foreground)',
	},
	'.cm-completionLabel': { overflow: 'hidden', textOverflow: 'ellipsis' },
	'.cm-completionDetail': {
		margin: '0',
		fontStyle: 'normal',
		color: 'var(--l3-foreground)',
		overflow: 'hidden',
		textOverflow: 'ellipsis',
	},
});

const filterParts = new MatchDecorator({
	regexp:
		/'(?:[^'\\]|\\.)*'?|"(?:[^"\\]|\\.)*"?|\b(?:AND|OR|NOT|IN|LIKE|ILIKE|CONTAINS|REGEXP|EXISTS|BETWEEN)\b|[=!<>]+/gi,
	decoration: ([match]): Decoration =>
		Decoration.mark({
			class: /^['"]/.test(match) ? 'cm-filter-text' : 'cm-filter-word',
		}),
});

export const filterColors: Extension = ViewPlugin.fromClass(
	class {
		decorations: DecorationSet;

		constructor(view: EditorView) {
			this.decorations = filterParts.createDeco(view);
		}

		update(update: ViewUpdate): void {
			this.decorations = filterParts.updateDeco(update, this.decorations);
		}
	},
	{ decorations: (plugin) => plugin.decorations },
);

/** Pasted lines become one. */
export const singleLine: Extension = EditorState.transactionFilter.of(
	(transaction) =>
		transaction.newDoc.lines > 1
			? [
					transaction,
					{
						changes: {
							from: 0,
							to: transaction.newDoc.length,
							insert: transaction.newDoc.toString().replace(/\s*\n\s*/g, ' '),
						},
						sequential: true,
					},
				]
			: transaction,
);

/** Keeps the shortcuts of the app away from what is typed. */
export const ownKeys: Extension = EditorView.domEventHandlers({
	keydown: (event) => {
		if (event.key !== 'Escape') {
			event.stopPropagation();
		}
		return false;
	},
});

const focused = StateEffect.define();
/** Something was typed after the focus or the last choice. */
const isTyping = StateField.define<boolean>({
	create: () => false,
	update: (value, transaction) => {
		if (
			transaction.isUserEvent('input.complete') ||
			transaction.effects.some((effect) => effect.is(focused))
		) {
			return false;
		}
		return value || (transaction.docChanged && transaction.isUserEvent('input'));
	},
	provide: () =>
		EditorView.focusChangeEffect.of((_state, isFocusing) =>
			isFocusing ? focused.of(null) : null,
		),
});

/** The list opens by itself, so it takes the Tab key only from somebody who uses the list. */
export function acceptWithTab(view: EditorView): boolean {
	const isUsed =
		view.state.field(isTyping) || (selectedCompletionIndex(view.state) ?? 0) > 0;
	return isUsed && acceptCompletion(view);
}

/** Opens the list on focus, and again after a choice that needs one more word. */
const openOnFocus: Extension = [
	EditorView.domEventHandlers({
		focus: (_event, view) => {
			setTimeout(() => view.hasFocus && startCompletion(view), 0);
			return false;
		},
	}),
	EditorView.updateListener.of((update) => {
		const isChoice = update.transactions.some((transaction) =>
			transaction.isUserEvent('input.complete'),
		);
		const cursor = update.state.selection.main.head;
		if (isChoice && update.state.sliceDoc(cursor - 1, cursor) === ' ') {
			setTimeout(() => startCompletion(update.view), 0);
		}
	}),
];

export function suggestions(suggest: Suggest): Extension {
	return [
		closeBrackets(),
		tooltips({ parent: document.body, position: 'fixed' }),
		autocompletion({
			icons: false,
			activateOnTyping: true,
			activateOnTypingDelay: 120,
			override: [
				async (context: CompletionContext): Promise<CompletionResult | null> => {
					const result = await suggest(context.state.doc.toString(), context.pos);
					return context.aborted ? null : result;
				},
			],
		}),
		openOnFocus,
		isTyping,
	];
}
