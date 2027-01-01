import { useState } from 'react';
import {
	ChevronDown,
	ChevronRight,
	KeyRound,
	Pencil,
	Trash2,
} from '@signozhq/icons';
import { Button } from '@signozhq/ui/button';
import { toast } from '@signozhq/ui/toast';
import { applyClusterConfig, CollectorCluster } from 'api/collectors';

import { useCollectorMutation } from '../../hooks/useCollectors';
import {
	describeCluster,
	describeVersionState,
	formatRelativeTime,
	getErrorMessage,
} from '../../utils';
import StatusBadge from '../StatusBadge';
import ClusterDetails from './ClusterDetails';

import styles from '../../Collectors.module.scss';

const COLUMN_COUNT = 7;

interface ClusterRowProps {
	cluster: CollectorCluster;
	isAdmin: boolean;
	onEdit: (cluster: CollectorCluster) => void;
	onRotate: (cluster: CollectorCluster) => void;
	onDelete: (cluster: CollectorCluster) => void;
}

function ClusterRow({
	cluster,
	isAdmin,
	onEdit,
	onRotate,
	onDelete,
}: ClusterRowProps): JSX.Element {
	const [isOpen, setIsOpen] = useState(false);
	const { mutateAsync: apply, isLoading: isApplying } =
		useCollectorMutation(applyClusterConfig);

	const canRetry = cluster.configState === 'failed' && !cluster.unappliedChanges;

	const handleApply = async (): Promise<void> => {
		try {
			const version = await apply(cluster.id);
			toast.success(
				version.state === 'pending'
					? `Version ${version.version} is saved and waits for a collector of ${cluster.name}`
					: `Version ${version.version} is sent to ${cluster.name}`,
			);
		} catch (err) {
			toast.danger(getErrorMessage(err, 'The changes could not be applied.'), {
				action: { label: 'Dismiss' },
			});
		}
	};

	return (
		<>
			<tr data-testid={`cluster-${cluster.name}`}>
				<td>
					<Button
						variant="ghost"
						color="secondary"
						size="sm"
						prefix={isOpen ? <ChevronDown size={14} /> : <ChevronRight size={14} />}
						aria-expanded={isOpen}
						onClick={(): void => setIsOpen((prev) => !prev)}
						testId={`cluster-toggle-${cluster.name}`}
					>
						{cluster.name}
					</Button>
				</td>
				<td>
					<StatusBadge status={describeCluster(cluster)} />
				</td>
				<td className={styles.numeric}>
					{cluster.connectedCount} of {cluster.collectorCount}
				</td>
				<td>
					<div className={styles.actions}>
						{cluster.configVersion > 0 && (
							<span className={styles.numeric}>v{cluster.configVersion}</span>
						)}
						<StatusBadge
							status={
								cluster.unappliedChanges
									? { label: 'Changes to apply', color: 'warning' }
									: describeVersionState(cluster.configState)
							}
							testId={`cluster-settings-${cluster.name}`}
						/>
					</div>
				</td>
				<td className={styles.code}>
					{cluster.dataEndpoint || (
						<span className={styles.danger}>Not set: data is dropped</span>
					)}
				</td>
				<td className={styles.numeric}>{formatRelativeTime(cluster.lastSeenAt)}</td>
				<td>
					{isAdmin && (
						<div className={styles.actionsEnd}>
							{(cluster.unappliedChanges || canRetry) && (
								<Button
									variant="solid"
									color="primary"
									size="sm"
									loading={isApplying}
									onClick={handleApply}
									testId={`apply-${cluster.name}`}
								>
									{canRetry ? 'Retry' : 'Apply'}
								</Button>
							)}
							<Button
								variant="ghost"
								color="secondary"
								size="sm"
								icon
								aria-label={`Edit ${cluster.name}`}
								onClick={(): void => onEdit(cluster)}
								testId={`edit-cluster-${cluster.name}`}
							>
								<Pencil size={14} />
							</Button>
							<Button
								variant="ghost"
								color="secondary"
								size="sm"
								icon
								aria-label={`New token for ${cluster.name}`}
								onClick={(): void => onRotate(cluster)}
								testId={`rotate-cluster-${cluster.name}`}
							>
								<KeyRound size={14} />
							</Button>
							<Button
								variant="ghost"
								color="secondary"
								size="sm"
								icon
								aria-label={`Delete ${cluster.name}`}
								onClick={(): void => onDelete(cluster)}
								testId={`delete-cluster-${cluster.name}`}
							>
								<Trash2 size={14} />
							</Button>
						</div>
					)}
				</td>
			</tr>
			{isOpen && (
				<tr>
					<td colSpan={COLUMN_COUNT} className={styles.detailCell}>
						<ClusterDetails clusterId={cluster.id} isAdmin={isAdmin} />
					</td>
				</tr>
			)}
		</>
	);
}

export default ClusterRow;
