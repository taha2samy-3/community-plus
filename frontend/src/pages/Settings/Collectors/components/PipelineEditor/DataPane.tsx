import { useState } from 'react';
import { Bookmark, RefreshCw, Trash2 } from '@signozhq/icons';
import { Button } from '@signozhq/ui/button';
import { Skeleton } from '@signozhq/ui/skeleton';
import { ToggleGroup } from '@signozhq/ui/toggle-group';
import type {
	CollectorSnapshot,
	PipelineSignal,
	PreviewRecord,
	SourceStatusWindow,
} from 'api/collectors';
import cx from 'classnames';

import { STATUS_WINDOWS } from '../../constants';
import type { UsePipelinePreviewReturn } from '../../hooks/usePipelinePreview';
import { UNITS } from '../../pipelines/constants';
import { isShown } from '../../pipelines/records';
import type { FieldAction, SampleView } from '../../pipelines/types';
import SuggestInput from '../../suggest/SuggestInput';
import type { Suggestions } from '../../suggest/types';
import Choice from '../Choice';
import ConfirmDialog from '../ConfirmDialog';
import ErrorCallout from '../ErrorCallout';
import Text from '../Text';
import SampleFields from './SampleFields';
import SampleRow from './SampleRow';
import SaveSnapshotDialog from './SaveSnapshotDialog';

import styles from './PipelineEditor.module.scss';

const LIVE_SOURCE = '__live__';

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
	isAdmin: boolean;
	snapshots: CollectorSnapshot[];
	snapshotId: string;
	onSnapshotChange: (id: string) => void;
	onSnapshotSaved: (snapshot: CollectorSnapshot) => void;
	onSnapshotDelete: (id: string) => Promise<void>;
}

/** Real data (or a saved snapshot recording) before and after the steps. */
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
	isAdmin,
	snapshots,
	snapshotId,
	onSnapshotChange,
	onSnapshotSaved,
	onSnapshotDelete,
}: DataPaneProps): JSX.Element {
	const [view, setView] = useState<SampleView>('all');
	const [openIndex, setOpenIndex] = useState<number | null | undefined>();
	const [snapshotDraft, setSnapshotDraft] = useState<PreviewRecord[] | null>(
		null,
	);
	const [isDeletingSnapshot, setIsDeletingSnapshot] = useState(false);
	const samples = (result?.samples ?? []).filter((sample) =>
		isShown(sample, view),
	);
	const activeSnapshot = snapshotId
		? snapshots.find(({ id }) => id === snapshotId)
		: undefined;
	const sourceMismatch = snapshotId
		? result?.sampleSource !== 'snapshot'
		: result?.sampleSource === 'snapshot' || result?.sampleSource === 'provided';
	const canSaveSnapshot =
		isAdmin &&
		!snapshotId &&
		!isRunning &&
		!isOutdated &&
		!error &&
		!sourceMismatch &&
		Boolean(result && result.samples.length > 0);
	const isShownFromDifferentSource = Boolean(result) && sourceMismatch;
	const sourceItems = [
		{ value: LIVE_SOURCE, label: 'Live data' },
		...snapshots.map((snap) => ({
			value: snap.id,
			label: `${snap.name} (${snap.sampleCount})`,
		})),
	];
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
				{isAdmin && (
					<div className={styles.dataSource}>
						<Choice
							label="Preview source"
							items={sourceItems}
							value={snapshotId || LIVE_SOURCE}
							onChange={(next): void => {
								onSnapshotChange(next === LIVE_SOURCE ? '' : next);
								setOpenIndex(undefined);
							}}
							testId="preview-source"
						/>
					</div>
				)}
				{!snapshotId && (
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
				)}
				{canSaveSnapshot && result && (
					<Button
						variant="ghost"
						color="secondary"
						size="sm"
						icon
						aria-label="Save snapshot"
						onClick={(): void =>
							setSnapshotDraft(result.samples.map((sample) => sample.before))
						}
						testId="snapshot-save"
					>
						<Bookmark size={14} />
					</Button>
				)}
				{isAdmin && activeSnapshot && (
					<Button
						variant="ghost"
						color="secondary"
						size="sm"
						icon
						aria-label="Delete snapshot"
						onClick={(): void => setIsDeletingSnapshot(true)}
						testId="snapshot-delete"
					>
						<Trash2 size={14} />
					</Button>
				)}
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
			{(error ||
				activeSnapshot ||
				isShownFromDifferentSource ||
				(result?.notes?.length ?? 0) > 0) && (
				<div className={styles.notes}>
					<ErrorCallout message={error} testId="preview-error" />
					{error && result && (
						<Text>
							Below is the last result that worked, without your newest changes.
						</Text>
					)}
					{activeSnapshot && (
						<Text testId="snapshot-active-note">
							{!sourceMismatch && !isOutdated
								? `Replaying saved snapshot "${activeSnapshot.name}" (${activeSnapshot.sampleCount} ${activeSnapshot.sampleCount === 1 ? 'record' : 'records'}).`
								: `Loading saved snapshot "${activeSnapshot.name}"…`}
						</Text>
					)}
					{!activeSnapshot && isShownFromDifferentSource && (
						<Text testId="snapshot-switching-note">
							Loading live data… Below is the last result from the previous source.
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
			{snapshotDraft && (
				<SaveSnapshotDialog
					signal={signal}
					samples={snapshotDraft}
					onSaved={onSnapshotSaved}
					onClose={(): void => setSnapshotDraft(null)}
				/>
			)}
			{isDeletingSnapshot && activeSnapshot && (
				<ConfirmDialog
					title={`Delete snapshot "${activeSnapshot.name}"`}
					description="This encrypted recording will be permanently deleted."
					confirmText="Delete snapshot"
					onConfirm={(): Promise<void> => onSnapshotDelete(activeSnapshot.id)}
					onClose={(): void => setIsDeletingSnapshot(false)}
					testId="snapshot-delete-confirm"
				/>
			)}
		</section>
	);
}

export default DataPane;
