import { Skeleton } from '@signozhq/ui/skeleton';

import { useCluster, useClusterVersions } from '../../hooks/useCollectors';
import { formatLabels, getErrorMessage } from '../../utils';
import ErrorCallout from '../ErrorCallout';
import Text from '../Text';
import CollectorsTable from './CollectorsTable';
import VersionsTable from './VersionsTable';

import styles from '../../Collectors.module.scss';

interface ClusterDetailsProps {
	clusterId: string;
	isAdmin: boolean;
}

function ClusterDetails({
	clusterId,
	isAdmin,
}: ClusterDetailsProps): JSX.Element {
	const { data: cluster, error: clusterError } = useCluster(clusterId);
	const { data: versions, error: versionsError } = useClusterVersions(clusterId);
	const error = clusterError ?? versionsError;

	if (error) {
		return (
			<ErrorCallout
				message={getErrorMessage(error, 'The cluster could not be loaded.')}
				testId="cluster-details-error"
			/>
		);
	}
	if (!cluster || !versions) {
		return <Skeleton active paragraph={{ rows: 4 }} />;
	}
	return (
		<div className={styles.details} data-testid="cluster-details">
			<div className={styles.section}>
				<Text strong color="main">
					Labels on all metrics, logs and traces
				</Text>
				<span className={styles.code} data-testid="cluster-details-labels">
					{formatLabels({ 'k8s.cluster.name': cluster.name, ...cluster.labels })}
				</span>
			</div>
			<div className={styles.section}>
				<Text strong color="main">
					Collectors
				</Text>
				<CollectorsTable
					collectors={cluster.collectors ?? []}
					versions={versions}
				/>
			</div>
			<div className={styles.section}>
				<Text strong color="main">
					Versions of the settings
				</Text>
				<VersionsTable
					clusterId={clusterId}
					versions={versions}
					isAdmin={isAdmin}
				/>
			</div>
		</div>
	);
}

export default ClusterDetails;
