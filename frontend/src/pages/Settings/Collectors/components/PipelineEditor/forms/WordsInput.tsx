import { useMemo, useState } from 'react';

import SuggestInput from '../../../suggest/SuggestInput';
import type { Suggest } from '../../../suggest/types';
import { toWords } from './rows';

interface WordsInputProps {
	label: string;
	words: string[];
	onChange: (words: string[]) => void;
	/** Suggests one word. */
	suggest: Suggest;
	placeholder?: string;
	testId: string;
}

/** Several words with commas, each with suggestions. */
function WordsInput({
	label,
	words,
	onChange,
	suggest,
	placeholder,
	testId,
}: WordsInputProps): JSX.Element {
	// Keeps a comma that has no word after it yet.
	const [text, setText] = useState(words.join(', '));
	const isSame = toWords(text).join() === words.join();
	const suggestWord = useMemo<Suggest>(
		() =>
			async (all, position): ReturnType<Suggest> => {
				const start = all.lastIndexOf(',', position - 1) + 1;
				const word = all.slice(start, position);
				const from = position - word.trimStart().length;
				const result = await suggest(word.trim(), word.trim().length);
				return result && { ...result, from, to: position };
			},
		[suggest],
	);

	return (
		<SuggestInput
			label={label}
			value={isSame ? text : words.join(', ')}
			onChange={(next): void => {
				setText(next);
				onChange(toWords(next));
			}}
			suggest={suggestWord}
			placeholder={placeholder}
			testId={testId}
		/>
	);
}

export default WordsInput;
