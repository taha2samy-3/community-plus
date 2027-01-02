import { useMemo } from 'react';
import { Ellipsis } from '@signozhq/icons';
import { Button } from '@signozhq/ui/button';
import { Dropdown } from '@signozhq/ui/dropdown';
import type { CollectorCluster, CollectorUsage } from 'api/collectors';
import { useSafeNavigate } from 'hooks/useSafeNavigate';
import { AppLink } from 'lib/router/AppLink';

import { groupByRole, matchesSearch } from '../../fleet/roles';
import { useCluster } from '../../hooks/useCollectors';
import { addCollectorsLink, reviewLink } from '../../links';
import { describeCluster, formatLabels } from '../../utils';
import StatusBadge from '../StatusBadge';
import Text from '../Text';
import CollectorGroupRows from './CollectorGroupRows';

import styles from '../../Collectors.module.scss';

const COLUMN_COUNT = 8;

interface ClusterRowsProps {
	cluster: CollectorCluster;
	usages: CollectorUsage[];
	search: string;
	isAdmin: boolean;
	onEdit: (cluster: CollectorCluster) => void;
	onRotate: (cluster: CollectorCluster) => void;
	onDelete: (cluster: CollectorCluster) => void;
}

/** A cluster with its collectors below it. */
function ClusterRows({
	cluster,
	usages,
	search,
	isAdmin,
	onEdit,
	onRotate,
	onDelete,
}: ClusterRowsProps): JSX.Element | null {
	const { id, name, labels, dataEndpoint } = cluster;
	const { safeNavigate } = useSafeNavigate();
	const { data: details } = useCluster(id);
	const isWholeCluster = name
		.toLowerCase()
		.includes(search.trim().toLowerCase());
	const collectors = (details?.collectors ?? []).filter(
		(collector) => isWholeCluster || matchesSearch(collector, search),
	);

	const actions = useMemo(
		() => [
			{
				type: 'item' as const,
				value: 'versions',
				label: 'Versions',
				onClick: (): void => safeNavigate(reviewLink(id, undefined, 'clusters')),
				testId: `versions-${name}`,
			},
			{
				type: 'item' as const,
				value: 'edit',
				label: 'Edit',
				onClick: (): void => onEdit(cluster),
				testId: `edit-cluster-${name}`,
			},
			{
				type: 'item' as const,
				value: 'token',
				label: 'New token',
				onClick: (): void => onRotate(cluster),
				testId: `rotate-cluster-${name}`,
			},
			{
				type: 'item' as const,
				value: 'delete',
				label: 'Delete',
				danger: true,
				onClick: (): void => onDelete(cluster),
				testId: `delete-cluster-${name}`,
			},
		],
		[cluster, id, name, onDelete, onEdit, onRotate, safeNavigate],
	);

	if (!isWholeCluster && collectors.length === 0) {
		return null;
	}
	const canReview = cluster.unappliedChanges || cluster.configState === 'failed';
	let status = describeCluster(cluster);
	if (!dataEndpoint) {
		status = { label: 'No address for the data', color: 'danger' };
	} else if (cluster.configState === 'failed' && !cluster.unappliedChanges) {
		status = { label: 'Settings failed', color: 'danger' };
	} else if (cluster.unappliedChanges && cluster.collectorCount > 0) {
		status = { label: 'Changes to apply', color: 'warning' };
	}

	const versions = [
		...new Set(
			(details?.collectors ?? []).map(({ version }) => version).filter(Boolean),
		),
	];
	let versionSummary = '';
	if (versions.length === 1) {
		versionSummary = `v${versions[0]}`;
	} else if (versions.length > 1) {
		versionSummary = `${versions.length} versions`;
	}
	const labelSummary =
		Object.keys(labels).length > 0 ? formatLabels(labels) : '';

	return (
		<>
			<tr className={styles.clusterRow} data-testid={`cluster-${name}`}>
				<td>
					<Text strong color="main">
						{name}
					</Text>
				</td>
				<td>
					<StatusBadge status={status} testId={`cluster-settings-${name}`} />
				</td>
				<td colSpan={4}>
					<div className={styles.clusterMeta}>
						<Text>
							{`${cluster.connectedCount}/${cluster.collectorCount} connected`}
						</Text>
						{versionSummary && (
							<span className={styles.code} data-testid={`cluster-version-${name}`}>
								{versionSummary}
							</span>
						)}
						{labelSummary && <span className={styles.code}>{labelSummary}</span>}
					</div>
				</td>
				<td colSpan={2}>
					<div className={styles.actionsEnd}>
						{canReview && (
							<AppLink
								to={reviewLink(id, undefined, 'clusters')}
								className={styles.link}
								data-testid={`review-${name}`}
							>
								{isAdmin ? 'Review and apply' : 'See what changes'}
							</AppLink>
						)}
						{isAdmin && (
							<>
								<AppLink
									to={addCollectorsLink(id)}
									className={styles.link}
									data-testid={`add-to-${name}`}
								>
									Add collectors
								</AppLink>
								<Dropdown items={actions} nativeButton align="end" side="bottom">
									<Button
										variant="ghost"
										color="secondary"
										size="sm"
										icon
										aria-label={`More for ${name}`}
										testId={`cluster-menu-${name}`}
									>
										<Ellipsis size={14} />
									</Button>
								</Dropdown>
							</>
						)}
						{!isAdmin && !canReview && (
							<AppLink to={reviewLink(id)} className={styles.link}>
								Versions
							</AppLink>
						)}
					</div>
				</td>
			</tr>
			{groupByRole(collectors).map((group) => (
				<CollectorGroupRows
					key={group.role}
					group={group}
					usages={usages}
					isSearching={search.trim() !== '' && !isWholeCluster}
				/>
			))}
			{details && (details.collectors ?? []).length === 0 && (
				<tr>
					<td colSpan={COLUMN_COUNT} className={styles.indent}>
						<Text>No collector has connected yet.</Text>
					</td>
				</tr>
			)}
		</>
	);
}

export default ClusterRows;
