import { TIMEZONE_DATA } from 'components/CustomTimePicker/timezoneUtils';
import { Input } from '@signozhq/ui/input';

import { suggestFrom } from '../../../suggest/options';
import SuggestInput from '../../../suggest/SuggestInput';
import type { StepFormProps } from './types';
import WordsInput from './WordsInput';

import styles from '../PipelineEditor.module.scss';

const suggestZone = suggestFrom(
	TIMEZONE_DATA.map(({ value, offset }) => ({ label: value, detail: offset })),
);

function DedupForm({
	step,
	change,
	suggestions,
	testId,
}: StepFormProps): JSX.Element {
	return (
		<div className={styles.rowTwo}>
			<span className={styles.rowLabel}>Window interval</span>
			<Input
				aria-label="Window interval"
				value={step.interval ?? '30s'}
				placeholder="30s"
				onChange={(e): void => change({ interval: e.target.value })}
				testId={`${testId}-interval`}
			/>
			<span className={styles.rowLabel}>Count attribute</span>
			<Input
				aria-label="Count attribute"
				value={step.logCountAttribute ?? 'dedup_count'}
				placeholder="dedup_count"
				onChange={(e): void => change({ logCountAttribute: e.target.value })}
				testId={`${testId}-count-attr`}
			/>
			<span className={styles.rowLabel}>Exclude fields</span>
			<WordsInput
				label="Exclude fields"
				words={step.excludeFields ?? []}
				onChange={(excludeFields): void => change({ excludeFields })}
				suggest={suggestions.field}
				placeholder="request_id, body.timestamp"
				testId={`${testId}-exclude`}
			/>
			<span className={styles.rowLabel}>Time zone</span>
			<SuggestInput
				label="Time zone"
				value={step.timezone ?? ''}
				onChange={(timezone): void => change({ timezone })}
				suggest={suggestZone}
				placeholder="UTC"
				testId={`${testId}-timezone`}
			/>
		</div>
	);
}

export default DedupForm;
