import { Dialog } from '@signozhq/ui/dialog';
import { Skeleton } from '@signozhq/ui/skeleton';
import { toast } from '@signozhq/ui/toast';
import type { CollectorCluster, CollectorPipeline } from 'api/collectors';

import { useMovePipelines } from '../../hooks/useMovePipelines';
import ErrorCallout from '../ErrorCallout';
import FormFooter from '../FormFooter';
import ClusterPicker from '../PipelineEditor/ClusterPicker';
import Text from '../Text';
import MoveTable from './MoveTable';

import styles from '../../Collectors.module.scss';

interface MoveDialogProps {
	clusters: CollectorCluster[];
	here: CollectorPipeline[];
	onClose: () => void;
}

function MoveDialog({ clusters, here, onClose }: MoveDialogProps): JSX.Element {
	const move = useMovePipelines(clusters, () => {
		toast.success(
			'The pipelines are here. Look at them on your data, then apply them to your clusters.',
		);
		onClose();
	});

	return (
		<Dialog
			open
			title="Move pipelines from SigNoz"
			description="Copies them as steps for your collectors. The old ones are not changed, so turn them off after your clusters run the new ones."
			width="wide"
			onClose={onClose}
			testId="move-dialog"
			footerSuffix={
				<FormFooter
					submitText={`Copy ${move.chosen.length || ''}`.trim()}
					isSaving={move.isSaving}
					missing={move.missing}
					onCancel={onClose}
					onSubmit={move.save}
				/>
			}
		>
			<div className={styles.form}>
				<ErrorCallout message={move.error} testId="move-error" />
				{move.isLoading && <Skeleton active paragraph={{ rows: 4 }} />}
				{move.pipelines?.length === 0 && (
					<Text testId="move-empty">SigNoz has no log pipelines.</Text>
				)}
				{move.pipelines && move.pipelines.length > 0 && (
					<>
						<div className={styles.actions}>
							<Text>Run them in</Text>
							<ClusterPicker
								clusters={clusters}
								allClusters={move.allClusters}
								clusterIds={move.clusterIds}
								onChange={move.changeClusters}
							/>
						</div>
						<MoveTable
							pipelines={move.pipelines}
							chosen={move.chosen}
							here={here}
							onToggle={move.toggle}
						/>
						<Text>
							They only see logs that pass through the collectors of these clusters.
						</Text>
					</>
				)}
			</div>
		</Dialog>
	);
}

export default MoveDialog;
