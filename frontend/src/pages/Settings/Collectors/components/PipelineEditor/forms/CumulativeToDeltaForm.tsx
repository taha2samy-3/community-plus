import { Input } from '@signozhq/ui/input';

import type { StepFormProps } from './types';
import WordsInput from './WordsInput';

import styles from '../PipelineEditor.module.scss';

function CumulativeToDeltaForm({
	step,
	change,
	suggestions,
	testId,
}: StepFormProps): JSX.Element {
	return (
		<div className={styles.rowTwo}>
			<span className={styles.rowLabel}>Include metrics</span>
			<WordsInput
				label="Include metrics"
				words={step.includeMetrics ?? []}
				onChange={(includeMetrics): void => change({ includeMetrics })}
				suggest={suggestions.metric}
				placeholder="All cumulative metrics"
				testId={`${testId}-include`}
			/>
			<span className={styles.rowLabel}>Exclude metrics</span>
			<WordsInput
				label="Exclude metrics"
				words={step.excludeMetrics ?? []}
				onChange={(excludeMetrics): void => change({ excludeMetrics })}
				suggest={suggestions.metric}
				placeholder="None"
				testId={`${testId}-exclude`}
			/>
			<span className={styles.rowLabel}>Max staleness</span>
			<Input
				aria-label="Max staleness"
				value={step.maxStaleness ?? ''}
				placeholder="1h"
				onChange={(e): void => change({ maxStaleness: e.target.value })}
				testId={`${testId}-staleness`}
			/>
		</div>
	);
}

export default CumulativeToDeltaForm;
