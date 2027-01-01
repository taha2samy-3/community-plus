import type { SampleMetricPoint } from 'api/collectors';

import {
	formatLabels,
	formatMetricValue,
	formatRelativeTime,
} from '../../utils';
import Text from '../Text';

import styles from '../../Collectors.module.scss';

interface SampleMetricsTableProps {
	metrics: SampleMetricPoint[];
}

function SampleMetricsTable({ metrics }: SampleMetricsTableProps): JSX.Element {
	return (
		<div className={styles.section}>
			<Text strong color="main">
				Values that arrived
			</Text>
			<div className={styles.tableWrap}>
				<table className={styles.table} data-testid="sample-metrics-table">
					<thead>
						<tr>
							<th>Metric</th>
							<th>Value</th>
							<th>Labels</th>
							<th>Time</th>
						</tr>
					</thead>
					<tbody>
						{metrics.map((metric) => (
							<tr key={JSON.stringify([metric.name, metric.labels])}>
								<td className={styles.code}>{metric.name}</td>
								<td className={styles.numeric}>{formatMetricValue(metric.value)}</td>
								<td className={styles.code}>{formatLabels(metric.labels)}</td>
								<td className={styles.numeric}>
									{formatRelativeTime(metric.timestamp)}
								</td>
							</tr>
						))}
					</tbody>
				</table>
			</div>
		</div>
	);
}

export default SampleMetricsTable;
