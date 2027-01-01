import { Checkbox } from '@signozhq/ui/checkbox';
import { Input } from '@signozhq/ui/input';

import SuggestInput from '../../../suggest/SuggestInput';
import PercentInput from './PercentInput';
import RowButton from './RowButton';
import { withoutRow, withRow } from './rows';
import type { StepFormProps } from './types';

import styles from '../PipelineEditor.module.scss';

/** The first rule that matches decides. */
function SampleForm({
	signal,
	step,
	change,
	suggestions,
	testId,
}: StepFormProps): JSX.Element {
	const rules = step.rules ?? [];
	const isTraces = signal === 'traces';

	return (
		<>
			<div className={styles.rowSample}>
				<span className={styles.rowHead}>
					{isTraces ? 'Traces with a span where' : 'Logs where'}
				</span>
				<span className={styles.rowHead}>Keep</span>
				<span />
				{rules.map((rule, index) => (
					// Rows have no name of their own, and keep their place.
					// oxlint-disable-next-line react/no-array-index-key -- see above
					<div key={index} className={styles.contents}>
						<SuggestInput
							label={`Condition of rule ${index + 1}`}
							value={rule.where}
							onChange={(where): void =>
								change({ rules: withRow(rules, index, { where }) })
							}
							suggest={suggestions.filter}
							placeholder={isTraces ? 'has_error = true' : "severity_text = 'ERROR'"}
							isFilter
							testId={`${testId}-where-${index}`}
						/>
						<PercentInput
							label={`Share of rule ${index + 1}`}
							value={rule.percent}
							onChange={(percent): void =>
								change({ rules: withRow(rules, index, { percent }) })
							}
							testId={`${testId}-percent-${index}`}
						/>
						<RowButton
							label={`Remove rule ${index + 1}`}
							onClick={(): void => change({ rules: withoutRow(rules, index) })}
							testId={`${testId}-remove-${index}`}
						/>
					</div>
				))}
				<span className={styles.rowLabel}>
					{rules.length > 0 ? 'Everything else' : 'Of everything'}
				</span>
				<PercentInput
					label="Share of everything else"
					value={step.percent ?? 100}
					onChange={(percent): void => change({ percent })}
					testId={`${testId}-percent`}
				/>
				<span />
			</div>
			<div className={styles.formActions}>
				<RowButton
					add="Rule"
					label="Add a rule"
					onClick={(): void =>
						change({ rules: [...rules, { where: '', percent: 100 }] })
					}
					testId={`${testId}-add`}
				/>
			</div>
			{isTraces && (
				<>
					<Checkbox
						color="primary"
						value={step.countRequests ?? false}
						onChange={(isOn): void => change({ countRequests: isOn === true })}
						testId={`${testId}-count`}
					>
						Count all requests before sampling, as traces.span.metrics
					</Checkbox>
					<div className={styles.rowTwo}>
						<span className={styles.rowLabel}>At most, for each rule</span>
						<Input
							type="number"
							aria-label="Spans per second"
							value={step.maxSpansPerSecond ? String(step.maxSpansPerSecond) : ''}
							placeholder="No limit"
							min={0}
							suffix="spans per second"
							onChange={(e): void =>
								change({
									maxSpansPerSecond: Math.max(0, Number(e.target.value)) || undefined,
								})
							}
							testId={`${testId}-limit`}
						/>
					</div>
				</>
			)}
		</>
	);
}

export default SampleForm;
