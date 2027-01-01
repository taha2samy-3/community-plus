import { useMemo } from 'react';

import { SEVERITIES } from '../../../pipelines/constants';
import SuggestInput from '../../../suggest/SuggestInput';
import Choice from '../../Choice';
import type { StepFormProps } from './types';
import WordsInput from './WordsInput';

import styles from '../PipelineEditor.module.scss';

const LEAVE = 'leave';
const ELSE_ITEMS = [
	{ value: LEAVE, label: 'Leave it as it is' },
	...SEVERITIES.map((value) => ({ value, label: value })),
];

function SeverityForm({
	step,
	change,
	suggestions,
	testId,
}: StepFormProps): JSX.Element {
	const values = step.values ?? [];
	const { from = '' } = step;
	const suggestValue = useMemo(
		() => suggestions.valuesOf(from),
		[suggestions, from],
	);

	const setWords = (severity: string, words: string[]): void =>
		change({
			values: SEVERITIES.map((to) => ({
				to,
				from:
					to === severity
						? words
						: (values.find((value) => value.to === to)?.from ?? []),
			})),
		});

	return (
		<div className={styles.rowTwo}>
			<span className={styles.rowLabel}>Read it from</span>
			<SuggestInput
				label="Read from"
				value={from}
				onChange={(next): void => change({ from: next })}
				suggest={suggestions.field}
				placeholder="level"
				testId={`${testId}-from`}
			/>
			{SEVERITIES.map((severity) => (
				<div key={severity} className={styles.contents}>
					<span className={styles.severity} data-severity={severity}>
						{severity}
					</span>
					<WordsInput
						label={`Words for ${severity}`}
						words={values.find(({ to }) => to === severity)?.from ?? []}
						onChange={(words): void => setWords(severity, words)}
						suggest={suggestValue}
						placeholder="No words"
						testId={`${testId}-${severity}`}
					/>
				</div>
			))}
			<span className={styles.rowLabel}>Anything else</span>
			<Choice
				label="Anything else"
				items={ELSE_ITEMS}
				value={step.else ?? LEAVE}
				onChange={(next): void =>
					change({ else: next === LEAVE ? undefined : next })
				}
				testId={`${testId}-else`}
			/>
		</div>
	);
}

export default SeverityForm;
