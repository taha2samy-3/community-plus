import { TIME_FORMATS } from '../../../pipelines/constants';
import SuggestInput from '../../../suggest/SuggestInput';
import Choice from '../../Choice';
import type { StepFormProps } from './types';

import styles from '../PipelineEditor.module.scss';

function TimeForm({
	step,
	change,
	suggestions,
	testId,
}: StepFormProps): JSX.Element {
	return (
		<div className={styles.rowTwo}>
			<span className={styles.rowLabel}>Read it from</span>
			<SuggestInput
				label="Read from"
				value={step.from ?? ''}
				onChange={(from): void => change({ from })}
				suggest={suggestions.field}
				placeholder="time"
				testId={`${testId}-from`}
			/>
			<span className={styles.rowLabel}>It is written as</span>
			<Choice
				label="Format"
				items={TIME_FORMATS}
				value={step.format ?? 'iso8601'}
				onChange={(format): void => change({ format })}
				testId={`${testId}-format`}
			/>
		</div>
	);
}

export default TimeForm;
