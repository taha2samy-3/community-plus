import { useMemo } from 'react';
import { Checkbox } from '@signozhq/ui/checkbox';
import { Input } from '@signozhq/ui/input';

import SuggestInput from '../../../suggest/SuggestInput';
import RowButton from './RowButton';
import { withoutRow, withRow } from './rows';
import type { StepFormProps } from './types';
import WordsInput from './WordsInput';

import styles from '../PipelineEditor.module.scss';

function MapForm({
	step,
	change,
	suggestions,
	testId,
}: StepFormProps): JSX.Element {
	const values = step.values ?? [];
	const { from = '', to = '' } = step;
	const suggestValue = useMemo(
		() => suggestions.valuesOf(from),
		[suggestions, from],
	);

	return (
		<>
			<div className={styles.rowTwo}>
				<span className={styles.rowLabel}>Read</span>
				<SuggestInput
					label="Read from"
					value={from}
					onChange={(next): void => change({ from: next })}
					suggest={suggestions.field}
					placeholder="http.status_code"
					testId={`${testId}-from`}
				/>
				<span className={styles.rowLabel}>Write to</span>
				<SuggestInput
					label="Write to"
					value={to}
					onChange={(next): void => change({ to: next })}
					suggest={suggestions.field}
					placeholder={from || 'The same field'}
					testId={`${testId}-to`}
				/>
			</div>
			<div className={styles.rowMap}>
				<span className={styles.rowHead}>When the value is</span>
				<span className={styles.rowHead}>Write</span>
				<span />
				{values.map((value, index) => (
					// Rows have no name of their own, and keep their place.
					// oxlint-disable-next-line react/no-array-index-key -- see above
					<div key={index} className={styles.contents}>
						<WordsInput
							label={`Values of row ${index + 1}`}
							words={value.from}
							onChange={(words): void =>
								change({ values: withRow(values, index, { from: words }) })
							}
							suggest={suggestValue}
							placeholder="500, 502, 503"
							testId={`${testId}-when-${index}`}
						/>
						<Input
							aria-label={`New value of row ${index + 1}`}
							value={value.to}
							placeholder="failed"
							onChange={(e): void =>
								change({ values: withRow(values, index, { to: e.target.value }) })
							}
							testId={`${testId}-value-${index}`}
						/>
						<RowButton
							label={`Remove row ${index + 1}`}
							onClick={(): void => change({ values: withoutRow(values, index) })}
							testId={`${testId}-remove-${index}`}
						/>
					</div>
				))}
				<span className={styles.rowLabel}>Anything else</span>
				<Input
					aria-label="Anything else"
					value={step.else ?? ''}
					placeholder={
						values.length === 0 ? 'The value as it is' : 'Leave it as it is'
					}
					onChange={(e): void => change({ else: e.target.value || undefined })}
					testId={`${testId}-else`}
				/>
				<span />
			</div>
			<div className={styles.formActions}>
				<RowButton
					add="Value"
					label="Add a value"
					onClick={(): void => change({ values: [...values, { from: [], to: '' }] })}
					testId={`${testId}-add`}
				/>
				{to && to !== from && (
					<Checkbox
						color="primary"
						value={step.removeFrom ?? false}
						onChange={(isOn): void => change({ removeFrom: isOn === true })}
						testId={`${testId}-remove-from`}
					>
						{`Remove ${from || 'the old field'} afterwards`}
					</Checkbox>
				)}
			</div>
		</>
	);
}

export default MapForm;
