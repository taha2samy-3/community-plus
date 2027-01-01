import type { PipelineSignal, PreviewSample } from 'api/collectors';
import cx from 'classnames';

import { compareFields } from '../../pipelines/records';
import type { FieldAction } from '../../pipelines/types';
import FieldMenu from './FieldMenu';

import styles from './PipelineEditor.module.scss';

interface SampleFieldsProps {
	signal: PipelineSignal;
	sample: PreviewSample;
	pipelineId?: string;
	/** The number of the step that is open. */
	openStep: number;
	onAction: (action: FieldAction) => void;
}

/** Every field of a sample, before and after, with the step that changed it. */
function SampleFields({
	signal,
	sample,
	pipelineId,
	openStep,
	onAction,
}: SampleFieldsProps): JSX.Element {
	const hasAfter = Boolean(sample.after);
	return (
		<div className={styles.fields} data-testid="sample-fields">
			{compareFields(signal, sample, pipelineId).map((change) => {
				const { field, before, after, step, pipeline } = change;
				const isChanged = hasAfter && before !== after;
				return (
					<div
						key={field}
						className={cx(
							styles.fieldRow,
							step > 0 && step === openStep && styles.fieldCurrent,
						)}
					>
						<span>
							{field !== 'value' ? (
								<FieldMenu
									signal={signal}
									field={field}
									arrived={before}
									value={after || before}
									onAction={onAction}
								/>
							) : (
								<span className={styles.plainName}>{field}</span>
							)}
						</span>
						<span
							className={cx(isChanged && before && styles.fieldOld)}
							title={before}
						>
							{before}
						</span>
						<span
							className={cx(isChanged && after && styles.fieldNew)}
							title={after}
							data-testid={`after-${field}`}
						>
							{after || (isChanged ? 'removed' : '')}
						</span>
						<span className={styles.fieldStep} title={pipeline}>
							{step > 0 ? `step ${step}` : (pipeline ?? '')}
						</span>
					</div>
				);
			})}
		</div>
	);
}

export default SampleFields;
