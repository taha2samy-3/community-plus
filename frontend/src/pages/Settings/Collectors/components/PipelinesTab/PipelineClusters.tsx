import type { CollectorPipeline } from 'api/collectors';

import { describePipelineState, formatLabels } from '../../utils';
import StatusBadge from '../StatusBadge';
import Text from '../Text';

import styles from '../../Collectors.module.scss';

interface PipelineClustersProps {
	pipeline: CollectorPipeline;
}

function PipelineClusters({ pipeline }: PipelineClustersProps): JSX.Element {
	const hasSelector =
		!pipeline.allClusters &&
		Boolean(pipeline.labelSelector) &&
		Object.keys(pipeline.labelSelector ?? {}).length > 0;
	const selectorText = hasSelector
		? formatLabels(pipeline.labelSelector ?? {})
		: '';

	if (pipeline.clusters.length === 0) {
		return (
			<div className={styles.lines}>
				{selectorText && (
					<span
						className={styles.code}
						data-testid={`pipeline-selector-${pipeline.name}`}
					>
						{selectorText}
					</span>
				)}
				<Text>
					{pipeline.enabled
						? hasSelector
							? 'No matching clusters'
							: 'No clusters'
						: 'Off'}
				</Text>
			</div>
		);
	}
	return (
		<div className={styles.lines}>
			{selectorText && (
				<span
					className={styles.code}
					data-testid={`pipeline-selector-${pipeline.name}`}
				>
					{selectorText}
				</span>
			)}
			{pipeline.clusters.map(({ clusterId, clusterName, state, error }) => (
				<div key={clusterId} className={styles.lines}>
					<div className={styles.actions}>
						<span className={styles.nowrap}>{clusterName}</span>
						<StatusBadge
							status={describePipelineState(state)}
							testId={`pipeline-state-${pipeline.name}-${clusterName}`}
						/>
					</div>
					{error && <span className={styles.failure}>{error}</span>}
				</div>
			))}
		</div>
	);
}

export default PipelineClusters;
