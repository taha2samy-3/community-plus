import { AppLink } from 'lib/router/AppLink';

import { useCluster } from '../../hooks/useCollectors';
import type { Platform } from '../../install/command';
import { tabLink } from '../../links';
import InstallChecks from './InstallChecks';
import InstallPanel from './InstallPanel';

import styles from '../../Collectors.module.scss';

interface InstallStepsProps {
	clusterId: string;
	platform: Platform;
	token: string;
}

function InstallSteps({
	clusterId,
	platform,
	token,
}: InstallStepsProps): JSX.Element | null {
	const { data: details } = useCluster(clusterId);
	if (!details) {
		return null;
	}
	return (
		<>
			<InstallPanel
				platform={platform}
				token={token}
				collectors={details.collectors ?? []}
			/>
			<h2 className={styles.heading}>Is it working</h2>
			<InstallChecks clusterId={clusterId} />
			<AppLink
				to={tabLink('clusters')}
				className={styles.link}
				data-testid="install-done"
			>
				Open the collectors
			</AppLink>
		</>
	);
}

export default InstallSteps;
