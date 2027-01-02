import { useState } from 'react';
import { TriangleAlert } from '@signozhq/icons';
import { Button } from '@signozhq/ui/button';
import { Callout } from '@signozhq/ui/callout';
import { Skeleton } from '@signozhq/ui/skeleton';
import {
	abortRollout,
	CollectorCluster,
	continueRolloutStage,
	pauseRollout,
	restoreClusterVersion,
	resumeRollout,
} from 'api/collectors';
import { useSafeNavigate } from 'hooks/useSafeNavigate';

import { useApply } from '../../hooks/useApply';
import {
	useCluster,
	useClusterChanges,
	useClusters,
	useClusterVersions,
	useCollectorMutation,
	useRestorePreflight,
} from '../../hooks/useCollectors';
import { reviewLink, tabLink } from '../../links';
import { describeRollout } from '../../review/rounds';
import type { CollectorsTab } from '../../types';
import { getErrorMessage } from '../../utils';
import ConfirmDialog from '../ConfirmDialog';
import ErrorCallout from '../ErrorCallout';
import PageHeader from '../PageHeader';
import Text from '../Text';
import AffectedAlerts from './AffectedAlerts';
import RolloutOptionsDialog from './RolloutOptionsDialog';
import Rounds from './Rounds';
import SettingsYaml from './SettingsYaml';
import VersionChanges from './VersionChanges';
import VersionsTable from './VersionsTable';

import shared from '../../Collectors.module.scss';
import styles from './ReviewPage.module.scss';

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
	const [isOptionsOpen, setIsOptionsOpen] = useState(false);
	const [isAbortOpen, setIsAbortOpen] = useState(false);
	const { data, error } = useClusterChanges(cluster.id, version);
	const { data: versions } = useClusterVersions(cluster.id);
	const { data: allClusters } = useClusters();
	const { data: clusterDetail } = useCluster(cluster.id);
	const { data: preflight } = useRestorePreflight(cluster.id, version);
	const { apply, isApplying } = useApply();
	const restore = useCollectorMutation((number: number) =>
		restoreClusterVersion(cluster.id, number),
	);
	const pause = useCollectorMutation(() => pauseRollout(cluster.id));
	const resume = useCollectorMutation(() => resumeRollout(cluster.id));
	const continueStage = useCollectorMutation(() =>
		continueRolloutStage(cluster.id),
	);
	const abort = useCollectorMutation(() => abortRollout(cluster.id));

	const handleRestore = (number: number): void =>
		restore.mutate(number, {
			onSuccess: () => safeNavigate(reviewLink(cluster.id)),
		});

	const missingSecrets =
		preflight && !preflight.ok ? preflight.missingSecrets : [];
	const canApply = cluster.unappliedChanges || cluster.configState === 'failed';
	let action: JSX.Element | undefined;
	if (isAdmin && version) {
		action = (
			<Button
				variant="solid"
				color="primary"
				size="sm"
				loading={restore.isLoading}
				disabled={missingSecrets.length > 0}
				disabledTooltip={
					missingSecrets.length > 0
						? 'Recreate the missing secrets before restoring this version'
						: undefined
				}
				onClick={(): void => handleRestore(version)}
				testId="restore-version"
			>
				{`Go back to version ${version}`}
			</Button>
		);
	} else if (isAdmin) {
		action = (
			<div className={shared.actions}>
				<Button
					variant="outlined"
					color="secondary"
					size="sm"
					onClick={(): void => setIsOptionsOpen(true)}
					testId="open-rollout-options"
				>
					Rollout options
				</Button>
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
			</div>
		);
	}

	// Suppress current rollout stages and controls when viewing a historical version review.
	const rollout = version ? undefined : cluster.rollout;
	// `rollout.stages` from BuildStageStatuses already appends the implicit "Remaining" stage at the last index.
	const hasNextStage = Boolean(
		rollout?.stages &&
		rollout.stages.length > 0 &&
		(rollout.currentStage ?? 0) < rollout.stages.length - 1,
	);
	const canPause = Boolean(
		isAdmin &&
		rollout &&
		!rollout.paused &&
		!rollout.aborted &&
		rollout.waiting > 0,
	);
	const canResume = Boolean(
		isAdmin && rollout && rollout.paused && !rollout.aborted,
	);
	const canContinue = Boolean(
		isAdmin && rollout && hasNextStage && !rollout.aborted,
	);
	const canAbort = Boolean(
		isAdmin && rollout && !rollout.aborted && rollout.waiting > 0,
	);

	const failure =
		error ??
		restore.error ??
		pause.error ??
		resume.error ??
		continueStage.error ??
		abort.error;
	return (
		<div className={shared.stack} data-testid="review-page">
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
			{version && missingSecrets.length > 0 && (
				<Callout
					color="warning"
					size="sm"
					icon={<TriangleAlert />}
					testId="restore-preflight-warning"
				>
					{`Cannot restore version ${version} yet. Missing secret(s): ${missingSecrets.join(', ')}. Recreate them in Secrets first.`}
				</Callout>
			)}
			{!data && !error && <Skeleton active paragraph={{ rows: 5 }} />}
			{data && (
				<div className={shared.columns}>
					<section className={shared.section}>
						<div className={shared.toolbar}>
							<h2 className={shared.heading}>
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
					<section className={shared.section}>
						<h2 className={shared.heading}>Who gets it first</h2>
						<Text>
							The next round starts when the one before it runs well. A collector that
							cannot start with the new settings goes back to its last good ones, and
							the rest do not get them.
						</Text>
						<Rounds
							rounds={data.rounds}
							rollout={cluster.unappliedChanges || version ? undefined : rollout}
						/>
						{rollout?.stages && rollout.stages.length > 0 && (
							<div className={styles.stages} data-testid="rollout-stages">
								{rollout.stages.map((stage) => (
									<div
										key={stage.name}
										className={styles.stageItem}
										data-active={stage.active}
										data-completed={stage.completed}
									>
										<Text strong color="main">
											{stage.name}
											{stage.active ? ' (active)' : stage.completed ? ' (done)' : ''}
										</Text>
										<div className={styles.stageMeta}>
											<span>{`${stage.applied}/${stage.total} applied`}</span>
											{stage.failed > 0 && <span>{`${stage.failed} failed`}</span>}
											{stage.waiting > 0 && <span>{`${stage.waiting} waiting`}</span>}
										</div>
									</div>
								))}
							</div>
						)}
						{rollout && cluster.configVersion > 0 && (
							<Text testId="rollout-state">
								{`Version ${cluster.configVersion}: ${describeRollout(rollout)}`}
							</Text>
						)}
						{(canPause || canResume || canContinue || canAbort) && (
							<div className={styles.rolloutControls} data-testid="rollout-controls">
								{canPause && (
									<Button
										size="sm"
										variant="outlined"
										color="secondary"
										loading={pause.isLoading}
										onClick={(): void => pause.mutate(undefined)}
										testId="rollout-pause"
									>
										Pause
									</Button>
								)}
								{canResume && (
									<Button
										size="sm"
										variant="solid"
										color="primary"
										loading={resume.isLoading}
										onClick={(): void => resume.mutate(undefined)}
										testId="rollout-resume"
									>
										Resume
									</Button>
								)}
								{canContinue && (
									<Button
										size="sm"
										variant="solid"
										color="primary"
										loading={continueStage.isLoading}
										onClick={(): void => continueStage.mutate(undefined)}
										testId="rollout-continue"
									>
										Continue stage
									</Button>
								)}
								{canAbort && (
									<Button
										size="sm"
										variant="link"
										color="danger"
										loading={abort.isLoading}
										onClick={(): void => setIsAbortOpen(true)}
										testId="rollout-abort"
									>
										Abort
									</Button>
								)}
							</div>
						)}
						<h2 className={shared.heading}>Versions</h2>
						<VersionsTable
							clusterId={cluster.id}
							versions={versions ?? []}
							isAdmin={isAdmin}
						/>
					</section>
				</div>
			)}

			{isOptionsOpen && (
				<RolloutOptionsDialog
					cluster={cluster}
					clusters={allClusters ?? [cluster]}
					collectors={clusterDetail?.collectors}
					onClose={(): void => setIsOptionsOpen(false)}
				/>
			)}
			{isAbortOpen && (
				<ConfirmDialog
					title={`Abort rollout in ${cluster.name}`}
					description="Stops delivering this version to waiting collectors. Collectors that already applied it keep running it until you apply or restore another version."
					confirmText="Abort rollout"
					onConfirm={async (): Promise<void> => {
						await abort.mutateAsync(undefined);
					}}
					onClose={(): void => setIsAbortOpen(false)}
					testId="abort-rollout"
				/>
			)}
		</div>
	);
}

export default ReviewPage;
