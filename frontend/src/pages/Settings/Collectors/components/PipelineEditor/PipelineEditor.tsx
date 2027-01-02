import { useCallback, useMemo, useState } from 'react';
import { useQuery, useQueryClient } from 'react-query';
import {
	CollectorCluster,
	CollectorPipeline,
	CollectorSnapshot,
	deleteSnapshot,
	listSnapshots,
	PipelineSignal,
	PreviewRequest,
	SourceStatusWindow,
} from 'api/collectors';

import { useNavigationBlocker } from 'hooks/useNavigationBlocker';

import { usePipelineDraft } from '../../hooks/usePipelineDraft';
import { usePipelinePreview } from '../../hooks/usePipelinePreview';
import { PREVIEW_SAMPLES, UNITS } from '../../pipelines/constants';
import { knownFields } from '../../pipelines/records';
import {
	addToFilter,
	stepForField,
	toPreviewSpec,
} from '../../pipelines/steps';
import type { FieldAction, PipelineTemplate } from '../../pipelines/types';
import { fieldsBefore } from '../../suggest/options';
import SuggestInput from '../../suggest/SuggestInput';
import { useSuggestions } from '../../suggest/useSuggestions';
import ErrorCallout from '../ErrorCallout';
import Text from '../Text';
import DataPane from './DataPane';
import EditorHeader from './EditorHeader';
import LeaveDialog from './LeaveDialog';
import StepList from './StepList';
import Templates from './Templates';

import styles from './PipelineEditor.module.scss';

interface PipelineEditorProps {
	signal: PipelineSignal;
	/** Null for a new one. */
	pipeline: CollectorPipeline | null;
	clusters: CollectorCluster[];
	isAdmin: boolean;
	onClose: () => void;
}

/** One filter and its steps on the left, and what they do to real data on the right. */
function PipelineEditor({
	signal,
	pipeline,
	clusters,
	isAdmin,
	onClose,
}: PipelineEditorProps): JSX.Element {
	const draft = usePipelineDraft({ signal, pipeline });
	const { values, drafts, openId, add, change, isChanged } = draft;
	const { isBlocked, confirmNavigation, cancelNavigation, allowNextNavigation } =
		useNavigationBlocker(isAdmin && isChanged);
	const [window, setWindow] = useState<SourceStatusWindow>('1h');
	const [search, setSearch] = useState('');
	const [snapshotId, setSnapshotId] = useState('');
	const queryClient = useQueryClient();
	const snapshotsQuery = useQuery(
		['collectors', 'snapshots', signal],
		() => listSnapshots(signal),
		{ enabled: isAdmin, retry: false, staleTime: 30_000 },
	);
	const snapshots = snapshotsQuery.data ?? [];
	const openStep = drafts.findIndex(({ id }) => id === openId) + 1;

	const request = (until?: number): PreviewRequest => ({
		...toPreviewSpec(values.filter, drafts, until),
		pipeline: { id: pipeline?.id, name: values.name || undefined },
		window,
		limit: PREVIEW_SAMPLES,
		search: search.trim() || undefined,
		clusterIds: values.allClusters ? undefined : values.clusterIds,
		snapshotId: snapshotId || undefined,
	});
	const stepIds = drafts.map(({ id }) => id);
	const whole = usePipelinePreview(signal, request(), { stepIds });
	const isPartial = openStep > 0 && openStep < drafts.length;
	const partial = usePipelinePreview(
		signal,
		request(isPartial ? openStep : undefined),
		{ enabled: isPartial },
	);

	const samples = whole.result?.samples;
	const known = useMemo(
		() => knownFields(signal, samples ?? [], pipeline?.id),
		[signal, samples, pipeline?.id],
	);
	const arriving = useMemo(() => fieldsBefore(known, 1), [known]);
	const suggestions = useSuggestions({ signal, known: arriving });

	const handleAction = (action: FieldAction): void => {
		const step = stepForField(signal, action);
		if (step) {
			add([step]);
			return;
		}
		change({ filter: addToFilter(values.filter, action) });
	};
	const handleTemplate = ({ name, steps }: PipelineTemplate): void => {
		add(steps);
		if (!values.name) {
			change({ name });
		}
	};
	const handleSave = async (): Promise<void> => {
		if (await draft.save()) {
			allowNextNavigation();
			onClose();
		}
	};
	const handleSnapshotSaved = useCallback(
		(snapshot: CollectorSnapshot): void => {
			setSnapshotId(snapshot.id);
			void queryClient.invalidateQueries(['collectors', 'snapshots', signal]);
		},
		[queryClient, signal],
	);
	const handleSnapshotDelete = useCallback(
		async (id: string): Promise<void> => {
			await deleteSnapshot(id);
			setSnapshotId((current) => (current === id ? '' : current));
			await queryClient.invalidateQueries(['collectors', 'snapshots', signal]);
		},
		[queryClient, signal],
	);
	const handleFilter = useCallback(
		(filter: string): void => change({ filter }),
		// oxlint-disable-next-line react-hooks/exhaustive-deps -- only calls setters
		[],
	);

	return (
		<div className={styles.editor} data-testid="pipeline-editor">
			<EditorHeader
				draft={draft}
				clusters={clusters}
				canEdit={isAdmin}
				onSave={handleSave}
				onClose={onClose}
			/>
			<LeaveDialog
				open={isBlocked}
				onLeave={confirmNavigation}
				onStay={cancelNavigation}
			/>
			{draft.error && (
				<div className={styles.notes}>
					<ErrorCallout message={draft.error} testId="pipeline-save-error" />
				</div>
			)}
			<div className={styles.panes}>
				<div className={styles.pane}>
					<div className={styles.scope}>
						<Text>{`Which ${UNITS[signal]} go through the steps. The others stay as they are.`}</Text>
						<SuggestInput
							label="Filter"
							value={values.filter}
							onChange={handleFilter}
							suggest={suggestions.filter}
							placeholder={`All ${UNITS[signal]}`}
							isFilter
							testId="pipeline-filter"
						/>
					</div>
					<StepList
						signal={signal}
						draft={draft}
						preview={whole}
						window={window}
						known={known}
						isSnapshot={Boolean(snapshotId)}
					/>
					{drafts.length === 0 && (
						<Templates signal={signal} onUse={handleTemplate} />
					)}
				</div>
				<DataPane
					signal={signal}
					preview={isPartial ? partial : whole}
					pipelineId={pipeline?.id}
					openStep={openStep}
					window={window}
					onWindowChange={setWindow}
					search={search}
					onSearchChange={setSearch}
					suggestions={suggestions}
					onAction={handleAction}
					isAdmin={isAdmin}
					snapshots={snapshots}
					snapshotId={snapshotId}
					onSnapshotChange={setSnapshotId}
					onSnapshotSaved={handleSnapshotSaved}
					onSnapshotDelete={handleSnapshotDelete}
				/>
			</div>
		</div>
	);
}

export default PipelineEditor;
