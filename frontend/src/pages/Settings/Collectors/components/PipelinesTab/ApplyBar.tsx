import { CircleAlert, Info } from '@signozhq/icons';
import { Button } from '@signozhq/ui/button';
import { Callout } from '@signozhq/ui/callout';
import { toast } from '@signozhq/ui/toast';
import { applyClusterConfig, CollectorCluster } from 'api/collectors';
import ROUTES from 'constants/routes';
import { AppLink } from 'lib/router/AppLink';

import { useCollectorMutation } from '../../hooks/useCollectors';
import { getErrorMessage } from '../../utils';

import styles from '../../Collectors.module.scss';

interface ApplyBarProps {
	clusters: CollectorCluster[];
	isAdmin: boolean;
}

/** Sends the saved settings to the clusters that do not run them. */
function ApplyBar({ clusters, isAdmin }: ApplyBarProps): JSX.Element | null {
	const { mutateAsync: apply, isLoading } = useCollectorMutation(
		(targets: CollectorCluster[]) =>
			Promise.allSettled(targets.map(({ id }) => applyClusterConfig(id))),
	);

	if (clusters.length === 0) {
		return (
			<Callout
				color="info"
				size="sm"
				icon={<Info />}
				testId="pipelines-no-clusters"
			>
				Pipelines run in the collectors of your clusters.{' '}
				<AppLink to={ROUTES.COLLECTORS} className={styles.link}>
					Add a cluster
				</AppLink>{' '}
				to use them.
			</Callout>
		);
	}

	const targets = clusters.filter(
		({ unappliedChanges, configState }) =>
			unappliedChanges || configState === 'failed',
	);
	if (targets.length === 0) {
		return null;
	}

	const handleApply = async (chosen: CollectorCluster[]): Promise<void> => {
		const results = await apply(chosen);
		results.forEach((result, index) => {
			const { name } = chosen[index];
			if (result.status === 'rejected') {
				toast.danger(
					`${name}: ${getErrorMessage(result.reason, 'the changes could not be applied.')}`,
					{ action: { label: 'Dismiss' } },
				);
			} else {
				toast.success(
					result.value.state === 'pending'
						? `Version ${result.value.version} is saved and waits for a collector of ${name}`
						: `Version ${result.value.version} is sent to ${name}`,
				);
			}
		});
	};

	return (
		<Callout
			color={
				targets.some(({ unappliedChanges }) => !unappliedChanges)
					? 'danger'
					: 'warning'
			}
			size="sm"
			icon={<CircleAlert />}
			testId="pipelines-apply-bar"
		>
			<div className={styles.stack}>
				<div className={styles.toolbar}>
					<span>
						Apply sends everything that is saved for a cluster, also its sources and
						its other pipelines.{' '}
						<AppLink
							to={ROUTES.COLLECTORS}
							className={styles.link}
							data-testid="pipelines-review"
						>
							See the clusters
						</AppLink>
					</span>
					{isAdmin && targets.length > 1 && (
						<Button
							variant="outlined"
							color="secondary"
							size="sm"
							loading={isLoading}
							onClick={(): Promise<void> => handleApply(targets)}
							testId="pipelines-apply-all"
						>
							Apply to all {targets.length} clusters
						</Button>
					)}
				</div>
				{targets.map((target) => (
					<div key={target.id} className={styles.toolbar}>
						<span data-testid={`pipelines-waiting-${target.name}`}>
							{`${target.name}: ${
								target.unappliedChanges
									? 'saved changes are not applied yet'
									: 'the last settings failed'
							}`}
						</span>
						{isAdmin && (
							<Button
								variant="solid"
								color="primary"
								size="sm"
								loading={isLoading}
								onClick={(): Promise<void> => handleApply([target])}
								testId={`pipelines-apply-${target.name}`}
							>
								{target.unappliedChanges ? 'Apply' : 'Retry'}
							</Button>
						)}
					</div>
				))}
			</div>
		</Callout>
	);
}

export default ApplyBar;
