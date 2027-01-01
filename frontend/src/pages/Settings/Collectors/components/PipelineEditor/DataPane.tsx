import { useState } from 'react';
import { RefreshCw } from '@signozhq/icons';
import { Button } from '@signozhq/ui/button';
import { Skeleton } from '@signozhq/ui/skeleton';
import { ToggleGroup } from '@signozhq/ui/toggle-group';
import type { PipelineSignal, SourceStatusWindow } from 'api/collectors';
import cx from 'classnames';

import { STATUS_WINDOWS } from '../../constants';
import type { UsePipelinePreviewReturn } from '../../hooks/usePipelinePreview';
import { UNITS } from '../../pipelines/constants';
import { isShown } from '../../pipelines/records';
import type { FieldAction, SampleView } from '../../pipelines/types';
import SuggestInput from '../../suggest/SuggestInput';
import type { Suggestions } from '../../suggest/types';
import Choice from '../Choice';
import ErrorCallout from '../ErrorCallout';
import Text from '../Text';
import SampleFields from './SampleFields';
import SampleRow from './SampleRow';

import styles from './PipelineEditor.module.scss';

const VIEWS: { value: SampleView; label: string }[] = [
	{ value: 'all', label: 'All' },
	{ value: 'changed', label: 'Changed' },
	{ value: 'dropped', label: 'Dropped' },
];
const WINDOW_ITEMS = STATUS_WINDOWS.map((value) => ({ value, label: value }));

interface DataPaneProps {
	signal: PipelineSignal;
	preview: UsePipelinePreviewReturn;
	pipelineId?: string;
	/** The open step, whose result is shown. 0 for the one of all steps. */
	openStep: number;
	window: SourceStatusWindow;
	onWindowChange: (window: SourceStatusWindow) => void;
	search: string;
	onSearchChange: (search: string) => void;
	suggestions: Suggestions;
	onAction: (action: FieldAction) => void;
}

/** Real data before and after the steps. */
function DataPane({
	signal,
	preview: { result, isOutdated, error, isRunning, refresh },
	pipelineId,
	openStep,
	window,
	onWindowChange,
	search,
	onSearchChange,
	suggestions,
	onAction,
}: DataPaneProps): JSX.Element {
	const [view, setView] = useState<SampleView>('all');
	const [openIndex, setOpenIndex] = useState<number | null | undefined>();
	const samples = (result?.samples ?? []).filter((sample) =>
		isShown(sample, view),
	);
	// Until the user opens one, the first that changed shows what the steps do.
	const shownIndex =
		openIndex === undefined
			? samples.findIndex((sample) => isShown(sample, 'changed'))
			: openIndex;
	const unit = UNITS[signal];

	return (
		<section className={styles.dataPane} aria-label="Data" aria-busy={isRunning}>
			<div className={styles.dataTools}>
				<ToggleGroup
					type="single"
					variant="outlined"
					color="secondary"
					size="sm"
					aria-label="Which data to show"
					items={VIEWS}
					value={view}
					onChange={(next): void => {
						setView(VIEWS.find(({ value }) => value === next)?.value ?? view);
						setOpenIndex(undefined);
					}}
					testId="preview-view"
				/>
				<div className={styles.dataSearch}>
					<SuggestInput
						label={`Show ${unit} where`}
						value={search}
						onChange={onSearchChange}
						suggest={suggestions.filter}
						placeholder={`Filter ${unit}…`}
						isFilter
						testId="preview-search"
					/>
				</div>
				<div className={styles.dataRange}>
					<Choice
						label="Time range"
						items={WINDOW_ITEMS}
						value={window}
						onChange={(next): void =>
							onWindowChange(STATUS_WINDOWS.find((item) => item === next) ?? window)
						}
						testId="preview-window"
					/>
				</div>
				<Button
					variant="ghost"
					color="secondary"
					size="sm"
					icon
					aria-label="Load newer data"
					loading={isRunning}
					onClick={refresh}
					testId="preview-refresh"
				>
					<RefreshCw size={14} />
				</Button>
			</div>
			{(error || (result?.notes?.length ?? 0) > 0) && (
				<div className={styles.notes}>
					<ErrorCallout message={error} testId="preview-error" />
					{error && result && (
						<Text>
							Below is the last result that worked, without your newest changes.
						</Text>
					)}
					{result?.notes?.map((note) => (
						<Text key={note}>{note}</Text>
					))}
				</div>
			)}
			<div className={cx(styles.compare, styles.compareHead)}>
				<span>Arrives as</span>
				<span data-testid="preview-after">
					{openStep > 0 ? `After step ${openStep}` : 'Is stored as'}
				</span>
			</div>
			{!result && !error && (
				<div className={styles.notes}>
					<Skeleton active paragraph={{ rows: 6 }} />
				</div>
			)}
			{result && samples.length === 0 && (
				<div className={styles.nothing} data-testid="preview-empty">
					<Text>
						{result.samples.length > 0
							? `None of these ${unit} are ${view}.`
							: `No ${unit} arrived in the last ${window} that match. Try a longer time, or another filter.`}
					</Text>
				</div>
			)}
			<div
				className={cx(isOutdated && styles.isOutdated)}
				data-testid="preview-samples"
			>
				{samples.map((sample, index) => (
					// Samples have no name of their own, and are replaced as a whole.
					// oxlint-disable-next-line react/no-array-index-key -- see above
					<div key={index}>
						<SampleRow
							signal={signal}
							sample={sample}
							pipelineId={pipelineId}
							isOpen={index === shownIndex}
							onToggle={(): void => setOpenIndex(index === shownIndex ? null : index)}
							testId={`sample-${index}`}
						/>
						{index === shownIndex && (
							<SampleFields
								signal={signal}
								sample={sample}
								pipelineId={pipelineId}
								openStep={openStep}
								onAction={onAction}
							/>
						)}
					</div>
				))}
			</div>
		</section>
	);
}

export default DataPane;
