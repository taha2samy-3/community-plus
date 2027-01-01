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

/** Sends the saved settings to every cluster that does not run them. */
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

	const waiting = clusters.filter(({ unappliedChanges }) => unappliedChanges);
	const failed = clusters.filter(
		({ unappliedChanges, configState }) =>
			!unappliedChanges && configState === 'failed',
	);
	const targets = [...waiting, ...failed];
	if (targets.length === 0) {
		return null;
	}

	const names = (items: CollectorCluster[]): string =>
		items.map(({ name }) => name).join(', ');

	const message = [
		waiting.length > 0 &&
			`Saved collector settings are not applied yet in: ${names(waiting)}.`,
		failed.length > 0 && `The last settings failed in: ${names(failed)}.`,
	]
		.filter(Boolean)
		.join(' ');

	const handleApply = async (): Promise<void> => {
		const results = await apply(targets);
		results.forEach((result, index) => {
			const { name } = targets[index];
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
			color={failed.length > 0 ? 'danger' : 'warning'}
			size="sm"
			icon={<CircleAlert />}
			testId="pipelines-apply-bar"
		>
			<div className={styles.toolbar}>
				<span>{message}</span>
				{isAdmin && (
					<Button
						variant="solid"
						color="primary"
						size="sm"
						loading={isLoading}
						onClick={handleApply}
						testId="pipelines-apply"
					>
						{waiting.length > 0 ? 'Apply' : 'Retry'}
					</Button>
				)}
			</div>
		</Callout>
	);
}

export default ApplyBar;
