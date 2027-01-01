import { Input } from '@signozhq/ui/input';

import { COMBINE_ITEMS } from '../../../pipelines/constants';
import SuggestInput from '../../../suggest/SuggestInput';
import Choice from '../../Choice';
import RowButton from './RowButton';
import { withoutRow, withRow } from './rows';
import type { StepFormProps } from './types';

import styles from '../PipelineEditor.module.scss';

const MODES = [
	{ value: 'listed', label: 'Remove these' },
	{ value: 'others', label: 'Remove all except these' },
];

const COMBINE = ['sum', 'mean', 'max', 'min'] as const;

function RemoveForm({
	signal,
	step,
	change,
	suggestions,
	testId,
}: StepFormProps): JSX.Element {
	const fields = step.fields ?? [];

	return (
		<>
			<div className={styles.rowOne}>
				<Choice
					label="What to remove"
					items={MODES}
					value={step.onlyListed ? 'others' : 'listed'}
					onChange={(mode): void => change({ onlyListed: mode === 'others' })}
					testId={`${testId}-mode`}
				/>
				<span />
				{fields.map((field, index) => (
					// Rows have no name of their own, and keep their place.
					// oxlint-disable-next-line react/no-array-index-key -- see above
					<div key={index} className={styles.contents}>
						<SuggestInput
							label={`Field ${index + 1}`}
							value={field.from ?? ''}
							onChange={(from): void =>
								change({ fields: withRow(fields, index, { from }) })
							}
							suggest={suggestions.field}
							placeholder={signal === 'metrics' ? 'pod' : 'user.agent'}
							testId={`${testId}-from-${index}`}
						/>
						<RowButton
							label={`Remove field ${index + 1}`}
							onClick={(): void => change({ fields: withoutRow(fields, index) })}
							testId={`${testId}-remove-${index}`}
						/>
					</div>
				))}
			</div>
			<div className={styles.formActions}>
				<RowButton
					add={signal === 'metrics' ? 'Label' : 'Field'}
					label="Add a field"
					onClick={(): void => change({ fields: [...fields, { from: '' }] })}
					testId={`${testId}-add`}
				/>
			</div>
			<div className={styles.rowTwo}>
				<span className={styles.rowLabel}>And names that match</span>
				<Input
					aria-label="Names that match"
					value={step.pattern ?? ''}
					placeholder="A regex, such as ^tmp_"
					onChange={(e): void => change({ pattern: e.target.value })}
					testId={`${testId}-pattern`}
				/>
				{signal === 'metrics' && (
					<>
						<span className={styles.rowLabel}>Series that become equal</span>
						<Choice
							label="Series that become equal"
							items={COMBINE_ITEMS}
							value={step.combine ?? 'none'}
							onChange={(next): void =>
								change({ combine: COMBINE.find((item) => item === next) })
							}
							testId={`${testId}-combine`}
						/>
					</>
				)}
			</div>
		</>
	);
}

export default RemoveForm;
