import SuggestInput from '../../../suggest/SuggestInput';
import RowButton from './RowButton';
import { withoutRow, withRow } from './rows';
import type { StepFormProps } from './types';

import styles from '../PipelineEditor.module.scss';

/** Renames fields, or metrics for a step of type rename_metric. */
function RenameForm({
	step,
	change,
	suggestions,
	testId,
}: StepFormProps): JSX.Element {
	const fields = step.fields ?? [];
	const suggest =
		step.type === 'rename_metric' ? suggestions.metric : suggestions.field;

	return (
		<>
			<div className={styles.rowMap}>
				<span className={styles.rowHead}>Name</span>
				<span className={styles.rowHead}>New name</span>
				<span />
				{fields.map((field, index) => (
					// Rows have no name of their own, and keep their place.
					// oxlint-disable-next-line react/no-array-index-key -- see above
					<div key={index} className={styles.contents}>
						<SuggestInput
							label={`Name ${index + 1}`}
							value={field.from ?? ''}
							onChange={(from): void =>
								change({ fields: withRow(fields, index, { from }) })
							}
							suggest={suggest}
							placeholder="Old name"
							testId={`${testId}-from-${index}`}
						/>
						<SuggestInput
							label={`New name ${index + 1}`}
							value={field.to ?? ''}
							onChange={(to): void =>
								change({ fields: withRow(fields, index, { to }) })
							}
							suggest={suggest}
							placeholder="New name"
							testId={`${testId}-to-${index}`}
						/>
						<RowButton
							label={`Remove row ${index + 1}`}
							onClick={(): void => change({ fields: withoutRow(fields, index) })}
							testId={`${testId}-remove-${index}`}
						/>
					</div>
				))}
			</div>
			<div className={styles.formActions}>
				<RowButton
					add="Name"
					label="Add a name"
					onClick={(): void => change({ fields: [...fields, { from: '', to: '' }] })}
					testId={`${testId}-add`}
				/>
			</div>
		</>
	);
}

export default RenameForm;
