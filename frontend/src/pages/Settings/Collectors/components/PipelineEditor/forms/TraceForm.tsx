import SuggestInput from '../../../suggest/SuggestInput';
import type { StepFormProps } from './types';

import styles from '../PipelineEditor.module.scss';

const IDS = [
	{ key: 'traceIdFrom', label: 'Trace ID from', example: 'attribute.trace_id' },
	{ key: 'spanIdFrom', label: 'Span ID from', example: 'attribute.span_id' },
	{ key: 'traceFlagsFrom', label: 'Trace flags from', example: 'Nothing' },
] as const;

function TraceForm({
	step,
	change,
	suggestions,
	testId,
}: StepFormProps): JSX.Element {
	return (
		<div className={styles.rowTwo}>
			{IDS.map(({ key, label, example }) => [
				<span key={`${key}-label`} className={styles.rowLabel}>
					{label}
				</span>,
				<SuggestInput
					key={key}
					label={label}
					value={step[key] ?? ''}
					onChange={(from): void => change({ [key]: from })}
					suggest={suggestions.field}
					placeholder={example}
					testId={`${testId}-${key}`}
				/>,
			])}
		</div>
	);
}

export default TraceForm;
