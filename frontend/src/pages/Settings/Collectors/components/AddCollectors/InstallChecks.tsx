import { Check, LoaderCircle } from '@signozhq/icons';
import cx from 'classnames';

import { useCluster, useTelemetry } from '../../hooks/useCollectors';
import { installChecks } from '../../install/command';
import Text from '../Text';

import styles from './AddCollectors.module.scss';

interface InstallChecksProps {
	clusterId: string;
}

/** Follows an install while the page is open. */
function InstallChecks({ clusterId }: InstallChecksProps): JSX.Element {
	const { data: cluster } = useCluster(clusterId);
	const { data: telemetry } = useTelemetry('15m', { cluster: clusterId });

	return (
		<div data-testid="install-checks">
			{installChecks(cluster?.collectors ?? [], telemetry).map(
				({ title, text, isDone }) => (
					<div
						key={title}
						className={cx(styles.check, isDone && styles.isDone)}
						data-testid={`check-${title.toLowerCase()}`}
					>
						{isDone ? <Check size={16} /> : <LoaderCircle size={16} />}
						<Text color="main">{title}</Text>
						<Text>{text}</Text>
					</div>
				),
			)}
		</div>
	);
}

export default InstallChecks;
