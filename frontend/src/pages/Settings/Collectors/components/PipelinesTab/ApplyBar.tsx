import { CircleAlert, Info } from '@signozhq/icons';
import { Button } from '@signozhq/ui/button';
import { Callout } from '@signozhq/ui/callout';
import type { CollectorCluster } from 'api/collectors';
import { AppLink } from 'lib/router/AppLink';

import { useApply } from '../../hooks/useApply';
import { addCollectorsLink, reviewLink } from '../../links';
import type { CollectorsTab } from '../../types';

import styles from '../../Collectors.module.scss';

interface ApplyBarProps {
	clusters: CollectorCluster[];
	isAdmin: boolean;
	fromTab?: CollectorsTab;
	showNoClustersNotice?: boolean;
	showPendingChanges?: boolean;
}

/** The clusters that do not run the saved settings, each with a way to review them. */
function ApplyBar({
	clusters,
	isAdmin,
	fromTab,
	showNoClustersNotice = true,
	showPendingChanges = true,
}: ApplyBarProps): JSX.Element | null {
	const { apply, isApplying } = useApply();

	if (clusters.length === 0) {
		if (!showNoClustersNotice) {
			return null;
		}
		return (
			<Callout
				color="info"
				size="sm"
				icon={<Info />}
				testId="pipelines-no-clusters"
			>
				Pipelines run in the collectors of your clusters.{' '}
				{isAdmin ? (
					<AppLink to={addCollectorsLink()} className={styles.link}>
						Add collectors to use them
					</AppLink>
				) : (
					<span>An admin can add collectors to use them.</span>
				)}
			</Callout>
		);
	}

	if (!showPendingChanges) {
		return null;
	}

	const targets = clusters.filter(
		({ unappliedChanges, configState }) =>
			unappliedChanges || configState === 'failed',
	);
	if (targets.length === 0) {
		return null;
	}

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
			<div className={styles.lines}>
				{targets.map(({ id, name, unappliedChanges }) => (
					<span key={id} data-testid={`pipelines-waiting-${name}`}>
						{`${name}: ${
							unappliedChanges
								? 'saved changes are not applied yet.'
								: 'the last settings failed.'
						} `}
						<AppLink
							to={reviewLink(id, undefined, fromTab)}
							className={styles.link}
							data-testid={`pipelines-review-${name}`}
						>
							{isAdmin ? 'Review and apply' : 'See what changes'}
						</AppLink>
					</span>
				))}
				{isAdmin && targets.length > 1 && (
					<span>
						<Button
							variant="outlined"
							color="secondary"
							size="sm"
							loading={isApplying}
							onClick={(): Promise<void> => apply(targets)}
							testId="pipelines-apply-all"
						>
							{`Apply to all ${targets.length} without a review`}
						</Button>
					</span>
				)}
			</div>
		</Callout>
	);
}

export default ApplyBar;
