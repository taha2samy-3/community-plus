import { ArrowLeft } from '@signozhq/icons';
import { Button } from '@signozhq/ui/button';
import { Input } from '@signozhq/ui/input';
import type { CollectorCluster } from 'api/collectors';

import type { UsePipelineDraftReturn } from '../../hooks/usePipelineDraft';
import Text from '../Text';
import ClusterPicker from './ClusterPicker';

import styles from './PipelineEditor.module.scss';

interface EditorHeaderProps {
	draft: UsePipelineDraftReturn;
	clusters: CollectorCluster[];
	canEdit: boolean;
	onSave: () => Promise<void>;
	onSaveBundle?: () => void;
	onClose: () => void;
}

function EditorHeader({
	draft,
	clusters,
	canEdit,
	onSave,
	onSaveBundle,
	onClose,
}: EditorHeaderProps): JSX.Element {
	const { values, drafts, change, missing, isChanged, isSaving } = draft;

	return (
		<header className={styles.header}>
			<Button
				variant="ghost"
				color="secondary"
				size="sm"
				icon
				aria-label="Back to the pipelines"
				onClick={onClose}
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
				labelSelector={values.labelSelector}
				onChange={change}
			/>
			<div className={styles.headerEnd}>
				{canEdit ? (
					<>
						{onSaveBundle && drafts.length > 0 && (
							<Button
								variant="ghost"
								color="secondary"
								size="sm"
								onClick={onSaveBundle}
								testId="save-as-bundle"
							>
								Save as bundle
							</Button>
						)}
						<Text>{isChanged ? (missing ?? 'Not saved') : ''}</Text>
						<Button
							variant="solid"
							color="primary"
							size="sm"
							loading={isSaving}
							disabled={Boolean(missing) || !isChanged}
							disabledTooltip={missing ?? 'Nothing changed'}
							onClick={onSave}
							testId="save-pipeline"
						>
							Save
						</Button>
					</>
				) : (
					<Text>You can try changes here. Only admins can save them.</Text>
				)}
			</div>
		</header>
	);
}

export default EditorHeader;
