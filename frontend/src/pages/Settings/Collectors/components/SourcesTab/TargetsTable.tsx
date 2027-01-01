import type { TargetScrapeStatus } from 'api/collectors';

import {
	describeTarget,
	formatDurationMs,
	formatRelativeTime,
	formatSampleCount,
} from '../../utils';
import StatusBadge from '../StatusBadge';
import Text from '../Text';

import styles from '../../Collectors.module.scss';

interface TargetsTableProps {
	targets: TargetScrapeStatus[];
}

function TargetsTable({ targets }: TargetsTableProps): JSX.Element {
	return (
		<div className={styles.section}>
			<Text strong color="main">
				Targets
			</Text>
			<div className={styles.tableWrap}>
				<table className={styles.table} data-testid="targets-table">
					<thead>
						<tr>
							<th>Cluster</th>
							<th>Address</th>
							<th>State</th>
							<th>Samples</th>
							<th>Scrape time</th>
							<th>Last scrape</th>
						</tr>
					</thead>
					<tbody>
						{targets.map((target) => (
							<tr key={JSON.stringify([target.cluster, target.instance])}>
								<td>{target.cluster || '-'}</td>
								<td className={styles.code}>{target.instance}</td>
								<td>
									<StatusBadge status={describeTarget(target.state)} />
								</td>
								<td className={styles.numeric}>
									{formatSampleCount(target.samplesScraped)}
								</td>
								<td className={styles.numeric}>
									{formatDurationMs(target.scrapeDurationSeconds)}
								</td>
								<td className={styles.numeric}>
									{formatRelativeTime(target.lastScrapeAt)}
								</td>
							</tr>
						))}
					</tbody>
				</table>
			</div>
		</div>
	);
}

export default TargetsTable;
