import { Checkbox } from '@signozhq/ui/checkbox';
import { Input } from '@signozhq/ui/input';

import { MASK_DATA, MASK_TEXT } from '../../../pipelines/constants';
import Choice from '../../Choice';
import RowButton from './RowButton';
import { withoutRow } from './rows';
import type { StepFormProps } from './types';
import WordsInput from './WordsInput';

import styles from '../PipelineEditor.module.scss';

const MASK_WITH = [
	{ value: 'text', label: MASK_TEXT },
	{ value: 'hash', label: 'A hash, equal for equal values' },
];

function MaskForm({
	step,
	change,
	suggestions,
	testId,
}: StepFormProps): JSX.Element {
	const data = step.data ?? [];
	const patterns = step.patterns ?? [];

	return (
		<>
			<div className={styles.checks}>
				{MASK_DATA.map(({ value, label }) => (
					<Checkbox
						key={value}
						color="primary"
						value={data.includes(value)}
						onChange={(isOn): void =>
							change({
								data: isOn ? [...data, value] : data.filter((item) => item !== value),
							})
						}
						testId={`${testId}-${value}`}
					>
						{label}
					</Checkbox>
				))}
			</div>
			{patterns.length > 0 && (
				<div className={styles.rowOne}>
					{patterns.map((pattern, index) => (
						// Rows have no name of their own, and keep their place.
						// oxlint-disable-next-line react/no-array-index-key -- see above
						<div key={index} className={styles.contents}>
							<Input
								aria-label={`Pattern ${index + 1}`}
								value={pattern}
								placeholder="A regex, such as ORD-\d{8}"
								onChange={(e): void =>
									change({
										patterns: patterns.map((old, at) =>
											at === index ? e.target.value : old,
										),
									})
								}
								testId={`${testId}-pattern-${index}`}
							/>
							<RowButton
								label={`Remove pattern ${index + 1}`}
								onClick={(): void => change({ patterns: withoutRow(patterns, index) })}
								testId={`${testId}-remove-${index}`}
							/>
						</div>
					))}
				</div>
			)}
			<div className={styles.formActions}>
				<RowButton
					add="Your own pattern"
					label="Add a pattern"
					onClick={(): void => change({ patterns: [...patterns, ''] })}
					testId={`${testId}-add`}
				/>
			</div>
			<div className={styles.rowTwo}>
				<span className={styles.rowLabel}>Replace with</span>
				<Choice
					label="Replace with"
					items={MASK_WITH}
					value={step.maskWith ?? 'text'}
					onChange={(next): void =>
						change({ maskWith: next === 'hash' ? 'hash' : undefined })
					}
					testId={`${testId}-with`}
				/>
				<span className={styles.rowLabel}>Skip fields</span>
				<WordsInput
					label="Skip fields"
					words={step.skipFields ?? []}
					onChange={(skipFields): void => change({ skipFields })}
					suggest={suggestions.field}
					placeholder="order.id, trace_id"
					testId={`${testId}-skip`}
				/>
			</div>
		</>
	);
}

export default MaskForm;
