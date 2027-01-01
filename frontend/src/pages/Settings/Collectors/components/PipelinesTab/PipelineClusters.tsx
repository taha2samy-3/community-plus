import type { CollectorPipeline } from 'api/collectors';

import { describePipelineState } from '../../utils';
import StatusBadge from '../StatusBadge';
import Text from '../Text';

import styles from '../../Collectors.module.scss';

interface PipelineClustersProps {
	pipeline: CollectorPipeline;
}

function PipelineClusters({ pipeline }: PipelineClustersProps): JSX.Element {
	if (!pipeline.enabled) {
		return <Text>Off</Text>;
	}
	if (pipeline.clusters.length === 0) {
		return <Text>No clusters</Text>;
	}
	return (
		<div className={styles.lines}>
			{pipeline.clusters.map(({ clusterId, clusterName, state, error }) => (
				<div key={clusterId} className={styles.lines}>
					<div className={styles.actions}>
						<Text color="main">{clusterName}</Text>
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
