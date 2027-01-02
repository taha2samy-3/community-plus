import { useCallback, useMemo } from 'react';
import {
	closestCenter,
	DndContext,
	type DragEndEvent,
	KeyboardSensor,
	PointerSensor,
	useSensor,
	useSensors,
} from '@dnd-kit/core';
import { restrictToVerticalAxis } from '@dnd-kit/modifiers';
import {
	SortableContext,
	sortableKeyboardCoordinates,
	verticalListSortingStrategy,
} from '@dnd-kit/sortable';
import { Layers } from '@signozhq/icons';
import { Button } from '@signozhq/ui/button';
import { Popover } from '@signozhq/ui/popover';
import type {
	CollectorBundle,
	PipelineSignal,
	PipelineStep,
	SourceStatusWindow,
} from 'api/collectors';

import cx from 'classnames';

import type { UsePipelineDraftReturn } from '../../hooks/usePipelineDraft';
import type { UsePipelinePreviewReturn } from '../../hooks/usePipelinePreview';
import { UNITS } from '../../pipelines/constants';
import type { KnownField } from '../../suggest/types';
import { fieldsBefore } from '../../suggest/options';
import { useSuggestions } from '../../suggest/useSuggestions';
import { formatCount } from '../../utils';
import AddStep from './AddStep';
import FlowBar from './FlowBar';
import StepForm from './StepForm';
import StepRow from './StepRow';

import styles from './PipelineEditor.module.scss';

const MODIFIERS = [restrictToVerticalAxis];

interface StepListProps {
	signal: PipelineSignal;
	draft: UsePipelineDraftReturn;
	preview: UsePipelinePreviewReturn;
	window: SourceStatusWindow;
	known: KnownField[];
	isSnapshot?: boolean;
	bundles?: CollectorBundle[];
}

/** The steps from top to bottom, with the data that is left after each. */
function StepList({
	signal,
	draft,
	preview: { result, stepIds, isOutdated },
	window,
	known,
	isSnapshot = false,
	bundles = [],
}: StepListProps): JSX.Element {
	const { values, drafts, openId, open, add, changeStep, remove, move } = draft;
	const ids = useMemo(() => drafts.map(({ id }) => id), [drafts]);
	const sensors = useSensors(
		useSensor(PointerSensor, { activationConstraint: { distance: 4 } }),
		useSensor(KeyboardSensor, { coordinateGetter: sortableKeyboardCoordinates }),
	);
	const isSampling = drafts.some(
		({ id, step }) => id === openId && step.type === 'sample',
	);
	const openStep = ids.findIndex((id) => id === openId) + 1;
	const available = useMemo(
		() => fieldsBefore(known, openStep),
		[known, openStep],
	);
	const suggestions = useSuggestions({
		signal,
		known: available,
		hasTraceDuration: signal === 'traces' && isSampling,
	});

	const handleDragEnd = ({ active, over }: DragEndEvent): void => {
		const from = ids.findIndex((id) => id === active.id);
		const to = ids.findIndex((id) => id === over?.id);
		if (to >= 0 && from !== to) {
			move(from, to);
		}
	};
	const handleAdd = useCallback(
		(step: PipelineStep): void => add([step]),
		[add],
	);

	const insertBundleTrigger =
		bundles.length > 0 ? (
			<Popover
				align="start"
				side="bottom"
				nativeButton
				trigger={
					<Button
						variant="ghost"
						color="secondary"
						size="sm"
						prefix={<Layers size={14} />}
						testId="insert-bundle"
					>
						Insert bundle
					</Button>
				}
			>
				<div className={styles.bundleMenu} data-testid="insert-bundle-menu">
					{bundles.map((bundle) => (
						<button
							key={bundle.id}
							type="button"
							className={styles.bundleMenuItem}
							onClick={(): void => add(bundle.steps)}
							data-testid={`insert-bundle-${bundle.name}`}
						>
							<span className={styles.bundleMenuTitle}>{bundle.name}</span>
							<span className={styles.bundleMenuMeta}>
								{`${bundle.steps.length} ${bundle.steps.length === 1 ? 'step' : 'steps'}`}
							</span>
						</button>
					))}
				</div>
			</Popover>
		) : null;

	const total = result?.arrived ?? 0;
	const counts = result?.steps ?? [];
	const left = counts.length > 0 ? counts[counts.length - 1].left : total;
	const percent = total > 0 ? Math.round((1 - left / total) * 100) : 0;

	return (
		<div className={cx(isOutdated && styles.isOutdated)} data-testid="steps">
			{drafts.length === 0 ? (
				<div className={styles.emptyFlow}>
					<span className={styles.edge}>
						<span className={styles.edgeTotal}>
							{isSnapshot ? 'Snapshot records' : `Arrive in ${window}`}
						</span>
						<span data-testid="steps-arrived">
							{result ? `${formatCount(total)} ${UNITS[signal]}` : ''}
						</span>
					</span>
					<AddStep signal={signal} onAdd={handleAdd} />
				</div>
			) : (
				<>
					<div className={styles.stepRow}>
						<span className={styles.edge}>
							{isSnapshot ? 'Snapshot records' : `Arrive in ${window}`}
						</span>
						<FlowBar total={total} left={total} />
						<span className={styles.count} data-testid="steps-arrived">
							{result ? formatCount(total) : ''}
						</span>
					</div>
					<DndContext
						sensors={sensors}
						collisionDetection={closestCenter}
						modifiers={MODIFIERS}
						onDragEnd={handleDragEnd}
					>
						<SortableContext items={ids} strategy={verticalListSortingStrategy}>
							{drafts.map((item, index) => {
								const { id, step } = item;
								return (
									<StepRow
										key={id}
										signal={signal}
										draft={item}
										number={index + 1}
										filter={values.filter}
										count={counts.find((count) => stepIds[count.step - 1] === id)}
										total={total}
										isOpen={openId === id}
										onToggle={(): void => open(openId === id ? null : id)}
									>
										<StepForm
											signal={signal}
											step={step}
											change={(patch): void => changeStep(id, patch)}
											suggestions={suggestions}
											testId={`step-${index + 1}`}
										/>
										<div className={styles.formActions}>
											<Button
												variant="outlined"
												color="secondary"
												size="sm"
												onClick={(): void => open(null)}
												testId={`step-${index + 1}-done`}
											>
												Done
											</Button>
											<Button
												variant="ghost"
												color="secondary"
												size="sm"
												onClick={(): void => changeStep(id, { disabled: !step.disabled })}
												testId={`step-${index + 1}-off`}
											>
												{step.disabled ? 'Turn on' : 'Turn off'}
											</Button>
											<Button
												variant="ghost"
												color="secondary"
												size="sm"
												onClick={(): void => add([step], index + 1)}
												testId={`step-${index + 1}-copy`}
											>
												Duplicate
											</Button>
											<Button
												variant="link"
												color="danger"
												size="sm"
												onClick={(): void => remove(id)}
												testId={`step-${index + 1}-delete`}
											>
												Delete
											</Button>
										</div>
									</StepRow>
								);
							})}
						</SortableContext>
					</DndContext>
					<div className={styles.stepRow}>
						<span className={styles.edge}>
							<div className={styles.addRow}>
								<AddStep signal={signal} onAdd={handleAdd} />
								{insertBundleTrigger}
							</div>
						</span>
						<FlowBar total={total} left={left} />
						<span />
					</div>
					<div className={styles.stepRow}>
						<span className={styles.edge}>
							<span className={styles.edgeTotal}>After this pipeline</span>
							<span data-testid="steps-reduction">
								{result && (percent > 0 ? `${percent}% fewer ${UNITS[signal]}` : '')}
							</span>
						</span>
						<FlowBar total={total} left={left} />
						<span className={styles.count} data-testid="steps-left">
							{result ? formatCount(left) : ''}
						</span>
					</div>
				</>
			)}
		</div>
	);
}

export default StepList;
