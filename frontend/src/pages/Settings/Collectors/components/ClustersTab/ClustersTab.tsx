import { useCallback, useState } from 'react';
import { Plus } from '@signozhq/icons';
import { Button } from '@signozhq/ui/button';
import { Input } from '@signozhq/ui/input';
import { Skeleton } from '@signozhq/ui/skeleton';
import { CollectorCluster, deleteCluster } from 'api/collectors';
import { useSafeNavigate } from 'hooks/useSafeNavigate';

import { useCollectorMutation, useTelemetry } from '../../hooks/useCollectors';
import { addCollectorsLink } from '../../links';
import ConfirmDialog from '../ConfirmDialog';
import EmptyState from '../EmptyState';
import Text from '../Text';
import ClusterFormDialog from './ClusterFormDialog';
import ClusterRows from './ClusterRows';
import RotateTokenDialog from './RotateTokenDialog';

import styles from '../../Collectors.module.scss';

interface ClustersTabProps {
	clusters?: CollectorCluster[];
	isAdmin: boolean;
}

function ClustersTab({ clusters, isAdmin }: ClustersTabProps): JSX.Element {
	const { safeNavigate } = useSafeNavigate();
	const [search, setSearch] = useState('');
	const [editing, setEditing] = useState<CollectorCluster | null>(null);
	const [rotating, setRotating] = useState<CollectorCluster | null>(null);
	const [deleting, setDeleting] = useState<CollectorCluster | null>(null);
	const { mutateAsync: remove } = useCollectorMutation(deleteCluster);
	const { data: telemetry } = useTelemetry('1h');
	const handleRotate = useCallback(
		(target: CollectorCluster): void => setRotating(target),
		[],
	);

	if (!clusters) {
		return (
			<div className={styles.tab}>
				<Skeleton active paragraph={{ rows: 4 }} />
			</div>
		);
	}

	const addButton = isAdmin ? (
		<Button
			variant="solid"
			color="primary"
			size="sm"
			prefix={<Plus size={14} />}
			onClick={(): void => safeNavigate(addCollectorsLink())}
			testId="add-cluster"
		>
			Add collectors
		</Button>
	) : undefined;
	const total = clusters.reduce((sum, item) => sum + item.collectorCount, 0);
	const connected = clusters.reduce((sum, item) => sum + item.connectedCount, 0);

	return (
		<section className={styles.tab}>
			{clusters.length === 0 ? (
				<EmptyState
					title="No collectors yet"
					description="One command adds collectors to a Kubernetes cluster, or to a machine with Linux, Windows or Docker."
					action={addButton}
				/>
			) : (
				<>
					<div className={styles.toolbar}>
						<Text testId="collectors-count">
							{total === connected
								? `${total} connected`
								: `${connected} connected, ${total - connected} not`}
						</Text>
						<div className={styles.actions}>
							<Input
								aria-label="Search collectors"
								placeholder="Name, host or address"
								value={search}
								onChange={(event): void => setSearch(event.target.value)}
								testId="search-collectors"
							/>
							{addButton}
						</div>
					</div>
					<div className={styles.tableWrap}>
						<table className={styles.table} data-testid="clusters-table">
							<thead>
								<tr>
									<th>Collector</th>
									<th>State</th>
									<th>Runs on</th>
									<th>Settings</th>
									<th className={styles.end}>Sent in 1h</th>
									<th className={styles.end}>CPU</th>
									<th className={styles.end}>Memory</th>
									<th className={styles.end}>Program</th>
								</tr>
							</thead>
							<tbody>
								{clusters.map((cluster) => (
									<ClusterRows
										key={cluster.id}
										cluster={cluster}
										usages={telemetry?.collectors ?? []}
										search={search}
										isAdmin={isAdmin}
										onEdit={setEditing}
										onRotate={handleRotate}
										onDelete={setDeleting}
									/>
								))}
							</tbody>
						</table>
					</div>
				</>
			)}

			{editing && (
				<ClusterFormDialog
					cluster={editing}
					onClose={(): void => setEditing(null)}
				/>
			)}
			{rotating && (
				<RotateTokenDialog
					cluster={rotating}
					onClose={(): void => setRotating(null)}
				/>
			)}
			{deleting && (
				<ConfirmDialog
					title={`Delete ${deleting.name}`}
					description="SigNoz stops controlling the collectors of this cluster and forgets its versions. The collectors keep running until you remove them from the cluster."
					confirmText="Delete cluster"
					onConfirm={(): Promise<void> => remove(deleting.id)}
					onClose={(): void => setDeleting(null)}
					testId="delete-cluster"
				/>
			)}
		</section>
	);
}

export default ClustersTab;
