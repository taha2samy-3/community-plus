import { Button } from '@signozhq/ui/button';
import { Skeleton } from '@signozhq/ui/skeleton';
import type { CollectorCluster } from 'api/collectors';
import { restoreClusterVersion } from 'api/collectors';
import { useSafeNavigate } from 'hooks/useSafeNavigate';

import { useApply } from '../../hooks/useApply';
import {
	useClusterChanges,
	useClusterVersions,
	useCollectorMutation,
} from '../../hooks/useCollectors';
import { reviewLink, tabLink } from '../../links';
import { describeRollout } from '../../review/rounds';
import type { CollectorsTab } from '../../types';
import { getErrorMessage } from '../../utils';
import ErrorCallout from '../ErrorCallout';
import PageHeader from '../PageHeader';
import Text from '../Text';
import AffectedAlerts from './AffectedAlerts';
import Rounds from './Rounds';
import SettingsYaml from './SettingsYaml';
import VersionChanges from './VersionChanges';
import VersionsTable from './VersionsTable';

import styles from '../../Collectors.module.scss';

const TAB_LABELS: Record<CollectorsTab, string> = {
	overview: 'Overview',
	clusters: 'Collectors',
	sources: 'Sources',
	pipelines: 'Pipelines',
	secrets: 'Secrets',
};

interface ReviewPageProps {
	cluster: CollectorCluster;
	/** An old version to go back to, instead of what is saved. */
	version?: number;
	fromTab?: CollectorsTab;
	isAdmin: boolean;
}

/** What changes for a cluster, before its collectors get it. */
function ReviewPage({
	cluster,
	version,
	fromTab = 'clusters',
	isAdmin,
}: ReviewPageProps): JSX.Element {
	const { safeNavigate } = useSafeNavigate();
	const { data, error } = useClusterChanges(cluster.id, version);
	const { data: versions } = useClusterVersions(cluster.id);
	const { apply, isApplying } = useApply();
	const restore = useCollectorMutation((number: number) =>
		restoreClusterVersion(cluster.id, number),
	);

	const handleRestore = (number: number): void =>
		restore.mutate(number, {
			onSuccess: () => safeNavigate(reviewLink(cluster.id)),
		});

	const canApply = cluster.unappliedChanges || cluster.configState === 'failed';
	let action: JSX.Element | undefined;
	if (isAdmin && version) {
		action = (
			<Button
				variant="solid"
				color="primary"
				size="sm"
				loading={restore.isLoading}
				onClick={(): void => handleRestore(version)}
				testId="restore-version"
			>
				{`Go back to version ${version}`}
			</Button>
		);
	} else if (isAdmin) {
		action = (
			<Button
				variant="solid"
				color="primary"
				size="sm"
				loading={isApplying}
				disabled={!canApply || !data}
				disabledTooltip={
					canApply
						? 'The changes are not loaded yet'
						: 'The collectors already have these settings'
				}
				onClick={(): Promise<void> => apply([cluster], data?.revision)}
				testId="apply-changes"
			>
				{cluster.unappliedChanges || !canApply
					? `Apply to ${cluster.name}`
					: 'Try again'}
			</Button>
		);
	}

	const failure = error ?? restore.error;
	return (
		<div className={styles.stack} data-testid="review-page">
			<PageHeader
				backTo={tabLink(fromTab)}
				backText={TAB_LABELS[fromTab]}
				title={
					version
						? `Go back to version ${version} in ${cluster.name}`
						: `Settings of ${cluster.name}`
				}
				actions={action}
			/>
			<ErrorCallout
				message={
					failure
						? getErrorMessage(failure, 'The changes could not be loaded.')
						: null
				}
				testId="review-error"
			/>
			{!data && !error && <Skeleton active paragraph={{ rows: 5 }} />}
			{data && (
				<div className={styles.columns}>
					<section className={styles.section}>
						<div className={styles.toolbar}>
							<h2 className={styles.heading}>
								{data.fromVersion > 0
									? `What changes from version ${data.fromVersion}`
									: 'What the first version has'}
							</h2>
							<SettingsYaml fromYaml={data.fromYaml} yaml={data.toYaml} />
						</div>
						{data.changes.length === 0 ? (
							<Text testId="no-changes">
								{version
									? 'This version is the same as the newest one.'
									: 'Nothing. Everything that is saved was sent to the collectors.'}
							</Text>
						) : (
							<>
								<VersionChanges changes={data.changes} clusterId={cluster.id} />
								<AffectedAlerts changes={data.changes} />
							</>
						)}
						{version && (
							<Text>
								Your saved sources and pipelines stay as they are. The next time you
								apply, they replace this version.
							</Text>
						)}
					</section>
					<section className={styles.section}>
						<h2 className={styles.heading}>Who gets it first</h2>
						<Text>
							The next round starts when the one before it runs well. A collector that
							cannot start with the new settings goes back to its last good ones, and
							the rest do not get them.
						</Text>
						<Rounds
							rounds={data.rounds}
							rollout={
								cluster.unappliedChanges || version ? undefined : cluster.rollout
							}
						/>
						{cluster.rollout && cluster.configVersion > 0 && (
							<Text testId="rollout-state">
								{`Version ${cluster.configVersion}: ${describeRollout(cluster.rollout)}`}
							</Text>
						)}
						<h2 className={styles.heading}>Versions</h2>
						<VersionsTable
							clusterId={cluster.id}
							versions={versions ?? []}
							isAdmin={isAdmin}
						/>
					</section>
				</div>
			)}
		</div>
	);
}

export default ReviewPage;
