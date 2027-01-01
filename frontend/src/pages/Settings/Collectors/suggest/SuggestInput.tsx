import { useEffect, useMemo, useRef } from 'react';
import { acceptCompletion } from '@codemirror/autocomplete';
import { Prec } from '@codemirror/state';
import { EditorView, keymap } from '@codemirror/view';
import CodeMirror from '@uiw/react-codemirror';
import cx from 'classnames';

import {
	acceptWithTab,
	fieldTheme,
	filterColors,
	ownKeys,
	singleLine,
	suggestions,
} from './extensions';
import type { Suggest } from './types';

import styles from './SuggestInput.module.scss';

const SETUP = {
	lineNumbers: false,
	foldGutter: false,
	highlightActiveLine: false,
	highlightSelectionMatches: false,
	autocompletion: false,
	searchKeymap: false,
};

interface SuggestInputProps {
	label: string;
	value: string;
	onChange: (value: string) => void;
	suggest: Suggest;
	placeholder?: string;
	/** Colors the operators and the texts. */
	isFilter?: boolean;
	hasError?: boolean;
	readOnly?: boolean;
	testId: string;
}

/** One line of text that suggests what can come next. */
function SuggestInput({
	label,
	value,
	onChange,
	suggest,
	placeholder,
	isFilter = false,
	hasError = false,
	readOnly = false,
	testId,
}: SuggestInputProps): JSX.Element {
	// New data arrives while somebody types, and a new extension would close the list.
	const latest = useRef(suggest);
	useEffect(() => {
		latest.current = suggest;
	}, [suggest]);

	const extensions = useMemo(
		() => [
			fieldTheme,
			singleLine,
			ownKeys,
			isFilter ? [filterColors, EditorView.lineWrapping] : [],
			suggestions((text, position) => latest.current(text, position)),
			EditorView.contentAttributes.of({
				'aria-label': label,
				'data-testid': testId,
			}),
			Prec.highest(
				keymap.of([
					{ key: 'Tab', run: acceptWithTab },
					{ key: 'Enter', run: (view): boolean => acceptCompletion(view) || true },
				]),
			),
		],
		[label, testId, isFilter],
	);

	return (
		<div className={cx(styles.field, hasError && styles.hasError)}>
			<CodeMirror
				value={value}
				onChange={onChange}
				extensions={extensions}
				placeholder={placeholder}
				basicSetup={SETUP}
				theme="none"
				indentWithTab={false}
				editable={!readOnly}
			/>
		</div>
	);
}

export default SuggestInput;
