import { useCallback, useMemo, useState } from 'react';
import { Plus } from '@signozhq/icons';
import { Button } from '@signozhq/ui/button';
import { Input } from '@signozhq/ui/input';
import { Skeleton } from '@signozhq/ui/skeleton';
import { CollectorCluster, deleteCluster } from 'api/collectors';
import { useSafeNavigate } from 'hooks/useSafeNavigate';

import { parseFleetQuery } from '../../fleet/querySyntax';
import { useCollectorMutation, useTelemetry } from '../../hooks/useCollectors';
import { addCollectorsLink } from '../../links';
import ConfirmDialog from '../ConfirmDialog';
import EmptyState from '../EmptyState';
import RolloutOptionsDialog from '../ReviewPage/RolloutOptionsDialog';
import Text from '../Text';
import ClusterFormDialog from './ClusterFormDialog';
import ClusterRows from './ClusterRows';
import DeliveryOptionsDialog from './DeliveryOptionsDialog';
import HealthOptionsDialog from './HealthOptionsDialog';
import RotateTokenDialog from './RotateTokenDialog';

import styles from '../../Collectors.module.scss';

const QUICK_FILTERS: { label: string; token: string }[] = [
	{ label: 'All', token: '' },
	{ label: 'Error', token: 'status:error' },
	{ label: 'Warning', token: 'health:warning' },
	{ label: 'Disconnected', token: 'status:disconnected' },
	{ label: 'Incompatible', token: 'incompatible:true' },
	{ label: 'Ephemeral', token: 'ephemeral:true' },
];

interface ClustersTabProps {
	clusters?: CollectorCluster[];
	isAdmin: boolean;
}

function ClustersTab({ clusters, isAdmin }: ClustersTabProps): JSX.Element {
	const { safeNavigate } = useSafeNavigate();
	const [search, setSearch] = useState('');
	const [editing, setEditing] = useState<CollectorCluster | null>(null);
	const [deliveryTarget, setDeliveryTarget] = useState<CollectorCluster | null>(
		null,
	);
	const [healthTarget, setHealthTarget] = useState<CollectorCluster | null>(
		null,
	);
	const [rolloutTarget, setRolloutTarget] = useState<CollectorCluster | null>(
		null,
	);
	const [rotating, setRotating] = useState<CollectorCluster | null>(null);
	const [deleting, setDeleting] = useState<CollectorCluster | null>(null);
	const { mutateAsync: remove } = useCollectorMutation(deleteCluster);
	const { data: telemetry } = useTelemetry('1h');
	const parsedQuery = useMemo(() => parseFleetQuery(search), [search]);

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
							<div className={styles.queryInput}>
								<Input
									aria-label="Search collectors"
									placeholder="status:error platform:linux -version:0.167.0"
									value={search}
									onChange={(event): void => setSearch(event.target.value)}
									testId="search-collectors"
								/>
							</div>
							{addButton}
						</div>
					</div>
					<div className={styles.filterRow} data-testid="fleet-quick-filters">
						{QUICK_FILTERS.map(({ label, token }) => {
							const active = search.trim() === token;
							const testId = `quick-filter-${label.toLowerCase()}`;
							const onClick = (): void => setSearch(token);
							return active ? (
								<Button
									key={label}
									size="sm"
									variant="solid"
									color="primary"
									onClick={onClick}
									testId={testId}
								>
									{label}
								</Button>
							) : (
								<Button
									key={label}
									size="sm"
									variant="outlined"
									color="secondary"
									onClick={onClick}
									testId={testId}
								>
									{label}
								</Button>
							);
						})}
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
										query={parsedQuery}
										isAdmin={isAdmin}
										onEdit={setEditing}
										onDeliveryOptions={setDeliveryTarget}
										onHealthOptions={setHealthTarget}
										onRolloutOptions={setRolloutTarget}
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
			{deliveryTarget && (
				<DeliveryOptionsDialog
					cluster={deliveryTarget}
					onClose={(): void => setDeliveryTarget(null)}
				/>
			)}
			{healthTarget && (
				<HealthOptionsDialog
					cluster={healthTarget}
					onClose={(): void => setHealthTarget(null)}
				/>
			)}
			{rolloutTarget && (
				<RolloutOptionsDialog
					cluster={rolloutTarget}
					clusters={clusters}
					onClose={(): void => setRolloutTarget(null)}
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
