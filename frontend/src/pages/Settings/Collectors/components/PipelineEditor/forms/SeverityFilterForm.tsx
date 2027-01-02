import { MIN_SEVERITIES } from '../../../pipelines/constants';
import SuggestInput from '../../../suggest/SuggestInput';
import Choice from '../../Choice';
import type { StepFormProps } from './types';

import styles from '../PipelineEditor.module.scss';

const MIN_ITEMS = MIN_SEVERITIES.map((value) => ({
	value,
	label: `${value} and above`,
}));

function SeverityFilterForm({
	step,
	change,
	suggestions,
	testId,
}: StepFormProps): JSX.Element {
	return (
		<div className={styles.rowTwo}>
			<span className={styles.rowLabel}>Minimum severity</span>
			<Choice
				label="Minimum severity"
				items={MIN_ITEMS}
				value={step.minSeverity ?? 'INFO'}
				onChange={(minSeverity): void => change({ minSeverity })}
				testId={`${testId}-min`}
			/>
			<span className={styles.rowLabel}>Always keep where</span>
			<SuggestInput
				label="Always keep where"
				value={step.keepWhere ?? ''}
				onChange={(keepWhere): void => change({ keepWhere })}
				suggest={suggestions.filter}
				placeholder="deployment.environment = 'dev'"
				isFilter
				testId={`${testId}-keep-where`}
			/>
		</div>
	);
}

export default SeverityFilterForm;
