import type { CollectorConfigVersion, CollectorInstance } from 'api/collectors';

import { describeVersionState, formatRelativeTime } from '../../utils';
import StatusBadge from '../StatusBadge';
import Text from '../Text';

import styles from '../../Collectors.module.scss';

interface CollectorsTableProps {
	collectors: CollectorInstance[];
	versions: CollectorConfigVersion[];
}

const STATE_VIEW = {
	connected: { label: 'Connected', color: 'success' },
	disconnected: { label: 'Disconnected', color: 'danger' },
	error: { label: 'Error', color: 'danger' },
} as const;

function CollectorsTable({
	collectors,
	versions,
}: CollectorsTableProps): JSX.Element {
	if (collectors.length === 0) {
		return (
			<Text>
				No collector has connected yet. Create a new token to see the install
				command again.
			</Text>
		);
	}
	return (
		<div className={styles.tableWrap}>
			<table className={styles.table} data-testid="collectors-table">
				<thead>
					<tr>
						<th>Collector</th>
						<th>State</th>
						<th>Runs settings</th>
						<th>Program version</th>
						<th>Last contact</th>
						<th>Problem</th>
					</tr>
				</thead>
				<tbody>
					{collectors.map((collector) => {
						const version = versions.find(
							(item) => item.hash === collector.configHash,
						);
						const problem = collector.configError || collector.lastError;
						return (
							<tr key={collector.id}>
								<td className={styles.code} title={collector.instanceUid}>
									{collector.instanceUid.slice(0, 13)}
								</td>
								<td>
									<StatusBadge status={STATE_VIEW[collector.state]} />
								</td>
								<td>
									<div className={styles.actions}>
										{version && (
											<span className={styles.numeric}>v{version.version}</span>
										)}
										<StatusBadge status={describeVersionState(collector.configState)} />
									</div>
								</td>
								<td className={styles.code}>{collector.version || '-'}</td>
								<td className={styles.numeric}>
									{formatRelativeTime(collector.lastSeenAt)}
								</td>
								<td className={problem ? styles.danger : styles.muted}>
									{problem || '-'}
								</td>
							</tr>
						);
					})}
				</tbody>
			</table>
		</div>
	);
}

export default CollectorsTable;
