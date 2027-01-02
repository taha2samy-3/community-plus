import SuggestInput from '../../../suggest/SuggestInput';
import RowButton from './RowButton';
import { withoutRow, withRow } from './rows';
import type { StepFormProps } from './types';

import styles from '../PipelineEditor.module.scss';

function DeleteEmptyForm({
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
				<span className={styles.rowHead}>
					{signal === 'metrics'
						? 'Labels to drop when empty'
						: 'Fields to drop when empty'}
				</span>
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
		</>
	);
}

export default DeleteEmptyForm;
