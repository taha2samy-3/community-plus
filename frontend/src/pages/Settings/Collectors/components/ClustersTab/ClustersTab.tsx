import { useCallback, useState } from 'react';
import { Plus } from '@signozhq/icons';
import { Button } from '@signozhq/ui/button';
import { Skeleton } from '@signozhq/ui/skeleton';
import {
	CollectorCluster,
	CollectorClusterWithToken,
	deleteCluster,
	rotateClusterToken,
} from 'api/collectors';

import { useCollectorMutation } from '../../hooks/useCollectors';
import ConfirmDialog from '../ConfirmDialog';
import EmptyState from '../EmptyState';
import Text from '../Text';
import ClusterFormDialog from './ClusterFormDialog';
import ClusterRow from './ClusterRow';
import InstallDialog from './InstallDialog';

import styles from '../../Collectors.module.scss';

interface ClustersTabProps {
	clusters?: CollectorCluster[];
	isAdmin: boolean;
}

function ClustersTab({ clusters, isAdmin }: ClustersTabProps): JSX.Element {
	const [isAdding, setIsAdding] = useState(false);
	const [editing, setEditing] = useState<CollectorCluster | null>(null);
	const [deleting, setDeleting] = useState<CollectorCluster | null>(null);
	const [rotating, setRotating] = useState<CollectorCluster | null>(null);
	const [issued, setIssued] = useState<CollectorClusterWithToken | null>(null);
	const { mutateAsync: remove } = useCollectorMutation(deleteCluster);
	const { mutateAsync: rotate } = useCollectorMutation(rotateClusterToken);

	const openAdd = useCallback((): void => setIsAdding(true), []);
	const closeForm = useCallback((): void => {
		setIsAdding(false);
		setEditing(null);
	}, []);
	const handleCreated = useCallback(
		(cluster: CollectorClusterWithToken): void => {
			setIsAdding(false);
			setIssued(cluster);
		},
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
			onClick={openAdd}
			testId="add-cluster"
		>
			Add cluster
		</Button>
	) : undefined;

	return (
		<section className={styles.tab}>
			{clusters.length === 0 ? (
				<EmptyState
					title="No clusters yet"
					description="Add a cluster to get one command that installs a collector there and connects it to SigNoz."
					action={addButton}
				/>
			) : (
				<>
					<div className={styles.toolbar}>
						<Text>
							Changes to clusters and sources reach the collectors when you apply them.
						</Text>
						{addButton}
					</div>
					<div className={styles.tableWrap}>
						<table className={styles.table} data-testid="clusters-table">
							<thead>
								<tr>
									<th>Cluster</th>
									<th>State</th>
									<th>Collectors</th>
									<th>Settings</th>
									<th>Sends data to</th>
									<th>Last contact</th>
									<th aria-label="Actions" />
								</tr>
							</thead>
							<tbody>
								{clusters.map((cluster) => (
									<ClusterRow
										key={cluster.id}
										cluster={cluster}
										isAdmin={isAdmin}
										onEdit={setEditing}
										onRotate={setRotating}
										onDelete={setDeleting}
									/>
								))}
							</tbody>
						</table>
					</div>
				</>
			)}

			{(isAdding || editing) && (
				<ClusterFormDialog
					cluster={editing}
					onClose={closeForm}
					onCreated={handleCreated}
				/>
			)}
			{issued && (
				<InstallDialog
					issued={issued}
					cluster={clusters.find((item) => item.id === issued.id)}
					onClose={(): void => setIssued(null)}
				/>
			)}
			{rotating && (
				<ConfirmDialog
					title={`New token for ${rotating.name}`}
					description="The current token stops working at once. The collectors keep running with their last settings, but they cannot reach SigNoz until you install the new token."
					confirmText="Create new token"
					onConfirm={async (): Promise<void> => setIssued(await rotate(rotating.id))}
					onClose={(): void => setRotating(null)}
					testId="rotate-token"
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
