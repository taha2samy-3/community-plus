import { useState } from 'react';
import { ArrowLeft } from '@signozhq/icons';
import { Button } from '@signozhq/ui/button';
import { Input } from '@signozhq/ui/input';
import type { CollectorCluster } from 'api/collectors';

import type { UsePipelineDraftReturn } from '../../hooks/usePipelineDraft';
import ConfirmDialog from '../ConfirmDialog';
import Text from '../Text';
import ClusterPicker from './ClusterPicker';

import styles from './PipelineEditor.module.scss';

interface EditorHeaderProps {
	draft: UsePipelineDraftReturn;
	clusters: CollectorCluster[];
	canEdit: boolean;
	onClose: () => void;
}

function EditorHeader({
	draft,
	clusters,
	canEdit,
	onClose,
}: EditorHeaderProps): JSX.Element {
	const [isLeaving, setIsLeaving] = useState(false);
	const { values, change, missing, isChanged, isSaving, save } = draft;
	const asksFirst = canEdit && isChanged;

	return (
		<header className={styles.header}>
			<Button
				variant="ghost"
				color="secondary"
				size="sm"
				icon
				aria-label="Back to the pipelines"
				onClick={asksFirst ? (): void => setIsLeaving(true) : onClose}
				testId="pipeline-back"
			>
				<ArrowLeft size={14} />
			</Button>
			<div className={styles.name}>
				<Input
					aria-label="Name"
					placeholder="Name of the pipeline"
					value={values.name}
					onChange={(event): void => change({ name: event.target.value })}
					testId="pipeline-name"
				/>
			</div>
			<ClusterPicker
				clusters={clusters}
				allClusters={values.allClusters}
				clusterIds={values.clusterIds}
				onChange={change}
			/>
			<div className={styles.headerEnd}>
				{canEdit ? (
					<>
						<Text>{isChanged ? (missing ?? 'Not saved') : ''}</Text>
						<Button
							variant="solid"
							color="primary"
							size="sm"
							loading={isSaving}
							disabled={Boolean(missing) || !isChanged}
							disabledTooltip={missing ?? 'Nothing changed'}
							onClick={save}
							testId="save-pipeline"
						>
							Save
						</Button>
					</>
				) : (
					<Text>You can try changes here. Only admins can save them.</Text>
				)}
			</div>
			{isLeaving && (
				<ConfirmDialog
					title="Leave without saving"
					description="The changes to this pipeline are lost."
					confirmText="Leave"
					onConfirm={async (): Promise<void> => onClose()}
					onClose={(): void => setIsLeaving(false)}
					testId="leave-pipeline"
				/>
			)}
		</header>
	);
}

export default EditorHeader;
