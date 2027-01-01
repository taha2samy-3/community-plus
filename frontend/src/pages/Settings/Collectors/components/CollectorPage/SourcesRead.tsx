import type { SourceTelemetry } from 'api/collectors';

import { SIGNAL_TITLES } from '../../pipelines/constants';
import { formatCount } from '../../utils';
import Text from '../Text';

import styles from '../../Collectors.module.scss';

interface SourcesReadProps {
	sources: SourceTelemetry[];
}

function SourcesRead({ sources }: SourcesReadProps): JSX.Element {
	if (sources.length === 0) {
		return <Text>Nothing arrived in this time.</Text>;
	}
	return (
		<div className={styles.tableWrap}>
			<table className={styles.table} data-testid="collector-sources">
				<thead>
					<tr>
						<th>Source</th>
						<th>Data</th>
						<th className={styles.end}>Received</th>
						<th className={styles.end}>Refused</th>
						<th className={styles.end}>Failed reads</th>
					</tr>
				</thead>
				<tbody>
					{sources.map(({ name, signal, received, refused, errors }) => (
						<tr key={`${name} ${signal}`}>
							<td>{name}</td>
							<td className={styles.soft}>{SIGNAL_TITLES[signal]}</td>
							<td className={styles.numericEnd}>{formatCount(received)}</td>
							<td className={styles.numericEnd}>{formatCount(refused)}</td>
							<td className={styles.numericEnd}>{formatCount(errors)}</td>
						</tr>
					))}
				</tbody>
			</table>
		</div>
	);
}

export default SourcesRead;
