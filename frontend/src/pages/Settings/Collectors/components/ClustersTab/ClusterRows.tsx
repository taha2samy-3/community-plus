import { useCallback, useMemo } from 'react';
import { Ellipsis } from '@signozhq/icons';
import { Button } from '@signozhq/ui/button';
import { Dropdown } from '@signozhq/ui/dropdown';
import { toast } from '@signozhq/ui/toast';
import {
	type CollectorCluster,
	type CollectorUsage,
	getClusterSupportBundle,
} from 'api/collectors';
import { useSafeNavigate } from 'hooks/useSafeNavigate';
import { AppLink } from 'lib/router/AppLink';

import { describeHealth } from '../../fleet/health';
import {
	matchesClusterQuery,
	matchesCollectorQuery,
	ParsedFleetQuery,
} from '../../fleet/querySyntax';
import { groupByRole } from '../../fleet/roles';
import { useCluster } from '../../hooks/useCollectors';
import { addCollectorsLink, reviewLink } from '../../links';
import {
	describeCluster,
	formatLabels,
	formatRelativeTime,
	getErrorMessage,
} from '../../utils';
import StatusBadge from '../StatusBadge';
import Text from '../Text';
import CollectorGroupRows from './CollectorGroupRows';

import styles from '../../Collectors.module.scss';

const COLUMN_COUNT = 8;

interface ClusterRowsProps {
	cluster: CollectorCluster;
	usages: CollectorUsage[];
	query: ParsedFleetQuery;
	isAdmin: boolean;
	onEdit: (cluster: CollectorCluster) => void;
	onDeliveryOptions: (cluster: CollectorCluster) => void;
	onHealthOptions: (cluster: CollectorCluster) => void;
	onRolloutOptions: (cluster: CollectorCluster) => void;
	onRotate: (cluster: CollectorCluster) => void;
	onDelete: (cluster: CollectorCluster) => void;
}

/** A cluster with its collectors below it. */
function ClusterRows({
	cluster,
	usages,
	query,
	isAdmin,
	onEdit,
	onDeliveryOptions,
	onHealthOptions,
	onRolloutOptions,
	onRotate,
	onDelete,
}: ClusterRowsProps): JSX.Element | null {
	const { id, name, labels, dataEndpoint } = cluster;
	const { safeNavigate } = useSafeNavigate();
	const { data: details } = useCluster(id);
	const hasQuery =
		query.tokens.length > 0 ||
		query.terms.length > 0 ||
		query.excludedTerms.length > 0;
	const isWholeCluster = matchesClusterQuery(cluster, query);
	const collectors = (details?.collectors ?? []).filter(
		(collector) =>
			isWholeCluster || matchesCollectorQuery(collector, cluster, query),
	);

	const handleDownloadSupportBundle = useCallback(async (): Promise<void> => {
		try {
			const bundle = await getClusterSupportBundle(id);
			const blob = new Blob([JSON.stringify(bundle, null, 2)], {
				type: 'application/json',
			});
			const url = URL.createObjectURL(blob);
			const link = document.createElement('a');
			const stamp = new Date().toISOString().slice(0, 10);
			const safeName = name.replace(/[^a-zA-Z0-9._-]+/g, '-');
			link.href = url;
			link.download = `support-bundle-${safeName}-${stamp}.json`;
			document.body.appendChild(link);
			link.click();
			document.body.removeChild(link);
			URL.revokeObjectURL(url);
			toast.success(`Downloaded redacted support bundle for ${name}.`);
		} catch (err) {
			toast.danger(
				getErrorMessage(err, 'Could not download the support bundle.'),
				{ action: { label: 'Dismiss' } },
			);
		}
	}, [id, name]);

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
				value: 'delivery-options',
				label: 'Destinations & routing',
				onClick: (): void => onDeliveryOptions(cluster),
				testId: `delivery-options-${name}`,
			},
			{
				type: 'item' as const,
				value: 'health-options',
				label: 'Health options',
				onClick: (): void => onHealthOptions(cluster),
				testId: `health-options-${name}`,
			},
			{
				type: 'item' as const,
				value: 'rollout-options',
				label: 'Rollout options',
				onClick: (): void => onRolloutOptions(cluster),
				testId: `rollout-options-${name}`,
			},
			{
				type: 'item' as const,
				value: 'support-bundle',
				label: 'Download support bundle',
				onClick: (): void => {
					void handleDownloadSupportBundle();
				},
				testId: `support-bundle-${name}`,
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
		[
			cluster,
			handleDownloadSupportBundle,
			id,
			name,
			onDelete,
			onDeliveryOptions,
			onEdit,
			onHealthOptions,
			onRolloutOptions,
			onRotate,
			safeNavigate,
		],
	);

	if (hasQuery && !isWholeCluster && collectors.length === 0) {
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

	const healthReasons = (cluster.health?.reasons ?? [])
		.map((r) => r.message)
		.join(' ');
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
	const hasActivePrevToken =
		Boolean(cluster.prevTokenExpiresAt) &&
		Date.parse(cluster.prevTokenExpiresAt as string) > Date.now();

	return (
		<>
			<tr className={styles.clusterRow} data-testid={`cluster-${name}`}>
				<td>
					<Text strong color="main">
						{name}
					</Text>
				</td>
				<td>
					<div className={styles.tagRow}>
						<StatusBadge status={status} testId={`cluster-settings-${name}`} />
						{cluster.health && (
							<StatusBadge
								status={describeHealth(cluster.health)}
								title={healthReasons || undefined}
								testId={`cluster-health-${name}`}
							/>
						)}
					</div>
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
						{cluster.destinationConfig?.paused && (
							<span
								className={styles.tag}
								data-tone="warning"
								data-testid={`cluster-paused-${name}`}
							>
								Export paused
							</span>
						)}
						{cluster.destinationConfig?.protocol === 'otlp_grpc' && (
							<span className={styles.code}>gRPC</span>
						)}
						{(cluster.extraDestinations?.length ?? 0) > 0 && (
							<span className={styles.tag}>
								{`+${cluster.extraDestinations?.length} dest`}
							</span>
						)}
						{(cluster.routingRules?.length ?? 0) > 0 && (
							<span className={styles.tag}>
								{`${cluster.routingRules?.length} routing`}
							</span>
						)}
						{hasActivePrevToken && (
							<span
								className={styles.tag}
								data-tone="warning"
								title={`Previous token valid until ${cluster.prevTokenExpiresAt}`}
							>
								{`Old token active (${formatRelativeTime(cluster.prevTokenExpiresAt)})`}
							</span>
						)}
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
					isSearching={hasQuery && !isWholeCluster}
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
