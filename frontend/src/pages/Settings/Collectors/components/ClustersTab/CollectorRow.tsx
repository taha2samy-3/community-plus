import type { CollectorInstance, CollectorUsage } from 'api/collectors';
import cx from 'classnames';
import { AppLink } from 'lib/router/AppLink';

import {
	collectorName,
	describeCollector,
	describePlace,
	formatBytes,
	formatCpu,
} from '../../fleet/roles';
import { collectorLink } from '../../links';
import { formatCount } from '../../utils';
import StatusBadge from '../StatusBadge';

import styles from '../../Collectors.module.scss';

interface CollectorRowProps {
	collector: CollectorInstance;
	usage: CollectorUsage | undefined;
	/** It is part of a group that has a row of its own. */
	isInGroup: boolean;
}

function CollectorRow({
	collector,
	usage,
	isInGroup,
}: CollectorRowProps): JSX.Element {
	const name = collectorName(collector);
	const problem = collector.configError || collector.lastError;

	return (
		<tr data-testid={`collector-${collector.instanceUid}`}>
			<td className={cx(isInGroup ? styles.indentTwice : styles.indent)}>
				<AppLink
					to={collectorLink(collector.clusterId, collector.instanceUid)}
					className={styles.quietLink}
				>
					{name}
				</AppLink>
			</td>
			<td>
				<div className={styles.lines}>
					<StatusBadge status={describeCollector(collector)} />
					{problem && (
						<span className={styles.failure} title={problem}>
							{problem}
						</span>
					)}
				</div>
			</td>
			<td className={styles.soft}>{describePlace(collector)}</td>
			<td className={styles.numeric}>
				{collector.configVersion > 0 ? `Version ${collector.configVersion}` : '-'}
			</td>
			<td className={styles.numericEnd}>
				{usage ? formatCount(usage.sent) : '-'}
			</td>
			<td className={styles.numericEnd}>{usage ? formatCpu(usage.cpu) : '-'}</td>
			<td className={styles.numericEnd}>
				{usage ? formatBytes(usage.memoryBytes) : '-'}
			</td>
			<td className={styles.numericEnd}>{collector.version || '-'}</td>
		</tr>
	);
}

export default CollectorRow;
