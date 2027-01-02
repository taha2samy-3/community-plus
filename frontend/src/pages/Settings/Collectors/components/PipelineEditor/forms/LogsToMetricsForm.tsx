import { Input } from '@signozhq/ui/input';

import SuggestInput from '../../../suggest/SuggestInput';
import type { StepFormProps } from './types';
import WordsInput from './WordsInput';

import styles from '../PipelineEditor.module.scss';

function LogsToMetricsForm({
	step,
	change,
	suggestions,
	testId,
}: StepFormProps): JSX.Element {
	return (
		<div className={styles.rowTwo}>
			<span className={styles.rowLabel}>Metric name</span>
			<SuggestInput
				label="Metric name"
				value={step.metricName ?? ''}
				onChange={(metricName): void => change({ metricName })}
				suggest={suggestions.metric}
				placeholder="log.error.count"
				testId={`${testId}-metric`}
			/>
			<span className={styles.rowLabel}>Description</span>
			<Input
				aria-label="Description"
				value={step.description ?? ''}
				placeholder="Count of matching logs"
				onChange={(e): void => change({ description: e.target.value })}
				testId={`${testId}-description`}
			/>
			<span className={styles.rowLabel}>Group by fields</span>
			<WordsInput
				label="Group by fields"
				words={step.groupBy ?? []}
				onChange={(groupBy): void => change({ groupBy })}
				suggest={suggestions.field}
				placeholder="service.name, http.route"
				testId={`${testId}-group-by`}
			/>
		</div>
	);
}

export default LogsToMetricsForm;
