import type { ReactNode } from 'react';
import { useSortable } from '@dnd-kit/sortable';
import { CSS } from '@dnd-kit/utilities';
import { GripVertical } from '@signozhq/icons';
import type { PipelineSignal, PreviewStepCount } from 'api/collectors';
import cx from 'classnames';

import { definitionOf, missingIn, summarizeStep } from '../../pipelines/steps';
import type { StepDraft } from '../../pipelines/types';
import { formatCount } from '../../utils';
import FlowBar from './FlowBar';

import styles from './PipelineEditor.module.scss';

interface StepRowProps {
	signal: PipelineSignal;
	draft: StepDraft;
	/** From 1. */
	number: number;
	/** Of the pipeline. */
	filter: string;
	count: PreviewStepCount | undefined;
	total: number;
	isOpen: boolean;
	onToggle: () => void;
	/** The form, while it is open. */
	children: ReactNode;
}

function StepRow({
	signal,
	draft: { id, step },
	number,
	filter,
	count,
	total,
	isOpen,
	onToggle,
	children,
}: StepRowProps): JSX.Element {
	const sortable = useSortable({ id });
	const gone = (count?.dropped ?? 0) + (count?.merged ?? 0);
	const missing = missingIn(step, filter);

	let effect = '';
	if (step.disabled) {
		effect = 'Off';
	} else if (gone > 0) {
		effect = `−${formatCount(gone)}`;
	} else if (count && !missing) {
		effect = `${formatCount(count.changed)} changed`;
	}

	return (
		<div
			ref={sortable.setNodeRef}
			// oxlint-disable-next-line react/forbid-dom-props -- follows the pointer
			style={{
				transform: CSS.Translate.toString(sortable.transform),
				transition: sortable.transition,
			}}
			className={cx(sortable.isDragging && styles.isDragging)}
			data-testid={`step-${number}`}
		>
			<div className={styles.stepRow}>
				<div
					className={cx(
						styles.stepHead,
						isOpen && styles.isOpen,
						step.disabled && styles.isOff,
					)}
				>
					<button
						type="button"
						className={styles.grip}
						aria-label={`Move step ${number}`}
						data-testid={`step-${number}-move`}
						{...sortable.attributes}
						{...sortable.listeners}
					>
						<GripVertical size={14} />
					</button>
					<button
						type="button"
						className={styles.stepToggle}
						aria-expanded={isOpen}
						onClick={onToggle}
						data-testid={`step-${number}-toggle`}
					>
						<span className={styles.stepTitle}>
							{`${number}. ${definitionOf(signal, step)?.label ?? step.type}`}
						</span>
						<span className={styles.stepSummary}>
							{missing ?? summarizeStep(step)}
						</span>
					</button>
				</div>
				<FlowBar total={total} left={count?.left ?? 0} dropped={gone} />
				<span
					className={cx(styles.count, gone > 0 && styles.countDropped)}
					data-testid={`step-${number}-effect`}
				>
					{effect}
				</span>
			</div>
			{isOpen && <div className={styles.form}>{children}</div>}
		</div>
	);
}

export default StepRow;
