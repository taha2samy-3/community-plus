import { useState } from 'react';
import type { StepField } from 'api/collectors';

import { IF_EXISTS_ITEMS } from '../../../pipelines/constants';
import SuggestInput from '../../../suggest/SuggestInput';
import Choice from '../../Choice';
import RowButton from './RowButton';
import { withoutRow, withRow } from './rows';
import { fromValueText, toValueText } from './setValue';
import type { StepFormProps } from './types';

import styles from '../PipelineEditor.module.scss';

function SetForm({
	step,
	change,
	suggestions,
	testId,
}: StepFormProps): JSX.Element {
	const fields = step.fields ?? [];
	// What is typed, because `'` alone is neither a text nor a field yet.
	const [texts, setTexts] = useState(() => fields.map(toValueText));

	const update = (next: StepField[]): void => change({ fields: next });

	return (
		<>
			<div className={styles.rowSet}>
				<span className={styles.rowHead}>Field</span>
				<span className={styles.rowHead}>Value, or another field</span>
				<span className={styles.rowHead}>If it has a value</span>
				<span />
				{fields.map((field, index) => (
					// Rows have no name of their own, and keep their place.
					// oxlint-disable-next-line react/no-array-index-key -- see above
					<div key={index} className={styles.contents}>
						<SuggestInput
							label={`Field ${index + 1}`}
							value={field.to ?? ''}
							onChange={(to): void => update(withRow(fields, index, { to }))}
							suggest={suggestions.field}
							placeholder="team"
							testId={`${testId}-to-${index}`}
						/>
						<SuggestInput
							label={`Value ${index + 1}`}
							value={texts[index] ?? ''}
							onChange={(text): void => {
								setTexts(texts.map((old, at) => (at === index ? text : old)));
								update(withRow(fields, index, fromValueText(text)));
							}}
							suggest={suggestions.fieldOrText}
							placeholder="'payments' or service.name"
							isFilter
							testId={`${testId}-value-${index}`}
						/>
						<Choice
							label={`If field ${index + 1} has a value`}
							items={IF_EXISTS_ITEMS}
							value={field.ifExists ?? 'replace'}
							onChange={(next): void =>
								update(
									withRow(fields, index, {
										ifExists: next === 'keep' || next === 'only' ? next : undefined,
									}),
								)
							}
							testId={`${testId}-exists-${index}`}
						/>
						<RowButton
							label={`Remove field ${index + 1}`}
							onClick={(): void => {
								setTexts(withoutRow(texts, index));
								update(withoutRow(fields, index));
							}}
							testId={`${testId}-remove-${index}`}
						/>
					</div>
				))}
			</div>
			<div className={styles.formActions}>
				<RowButton
					add="Field"
					label="Add a field"
					onClick={(): void => {
						setTexts([...texts, '']);
						update([...fields, { to: '', value: '' }]);
					}}
					testId={`${testId}-add`}
				/>
			</div>
		</>
	);
}

export default SetForm;
