import { Checkbox } from '@signozhq/ui/checkbox';
import { Input } from '@signozhq/ui/input';

import { PARSE_FORMATS } from '../../../pipelines/constants';
import SuggestInput from '../../../suggest/SuggestInput';
import Choice from '../../Choice';
import type { StepFormProps } from './types';

import styles from '../PipelineEditor.module.scss';

const PATTERNS: Partial<Record<string, { label: string; example: string }>> = {
	regex: { label: 'Regex', example: 'status=(?P<status>\\d+)' },
	grok: { label: 'Grok pattern', example: '%{IP:client} %{WORD:method}' },
};

function ParseForm({
	step,
	change,
	suggestions,
	testId,
}: StepFormProps): JSX.Element {
	const pattern = PATTERNS[step.format ?? ''];
	return (
		<>
			<div className={styles.rowTwo}>
				<span className={styles.rowLabel}>The text is</span>
				<Choice
					label="Format"
					items={PARSE_FORMATS}
					value={step.format ?? 'json'}
					onChange={(format): void => change({ format })}
					testId={`${testId}-format`}
				/>
				<span className={styles.rowLabel}>Read it from</span>
				<SuggestInput
					label="Read from"
					value={step.from ?? ''}
					onChange={(from): void => change({ from })}
					suggest={suggestions.field}
					placeholder="body"
					testId={`${testId}-from`}
				/>
				{pattern && (
					<>
						<span className={styles.rowLabel}>{pattern.label}</span>
						<Input
							aria-label={pattern.label}
							value={step.pattern ?? ''}
							placeholder={pattern.example}
							onChange={(e): void => change({ pattern: e.target.value })}
							testId={`${testId}-pattern`}
						/>
					</>
				)}
				<span className={styles.rowLabel}>Start new names with</span>
				<Input
					aria-label="Prefix"
					value={step.prefix ?? ''}
					placeholder="Nothing"
					onChange={(e): void => change({ prefix: e.target.value })}
					testId={`${testId}-prefix`}
				/>
			</div>
			<Checkbox
				color="primary"
				value={step.keepExisting ?? false}
				onChange={(isOn): void => change({ keepExisting: isOn === true })}
				testId={`${testId}-keep-existing`}
			>
				Leave fields alone that already have a value
			</Checkbox>
		</>
	);
}

export default ParseForm;
