import { useState } from 'react';

import SuggestInput from '../../../suggest/SuggestInput';
import RowButton from './RowButton';
import type { StepFormProps } from './types';

import styles from '../PipelineEditor.module.scss';

const QUESTIONS: Partial<Record<string, string>> = {
	drop: 'Drop where',
	keep: 'Keep only where',
};

/** The condition of a step. Steps that only change data can go without one. */
function WhereField({
	step,
	change,
	suggestions,
	testId,
}: StepFormProps): JSX.Element {
	const question = QUESTIONS[step.type];
	const [isOpen, setIsOpen] = useState(Boolean(question || step.where));

	if (!isOpen) {
		return (
			<div className={styles.formActions}>
				<RowButton
					add="Only when…"
					label="Add a condition"
					onClick={(): void => setIsOpen(true)}
					testId={`${testId}-add-where`}
				/>
			</div>
		);
	}
	return (
		<div className={styles.formField}>
			<span className={styles.rowHead}>{question ?? 'Only when'}</span>
			<SuggestInput
				label={question ?? 'Only when'}
				value={step.where ?? ''}
				onChange={(where): void => change({ where })}
				suggest={suggestions.filter}
				placeholder={
					step.type === 'drop' ? 'Everything in the filter' : "env = 'prod'"
				}
				isFilter
				testId={`${testId}-where`}
			/>
		</div>
	);
}

export default WhereField;
