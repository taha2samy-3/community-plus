import type { CollectorSource, SourceTelemetry } from 'api/collectors';

import { STATUS_WINDOWS } from '../../constants';
import { UNITS } from '../../pipelines/constants';
import { sourceKindOf } from '../../sources/kinds';
import type { CheckState } from '../../types';
import { formatCount } from '../../utils';
import Text from '../Text';
import SourceYaml from './SourceYaml';

import styles from '../../Collectors.module.scss';

interface SourceCountsProps {
	source: CollectorSource;
	counts: SourceTelemetry | undefined;
	check: CheckState;
}

const WITHOUT_COUNTS: Record<CheckState, string> = {
	running: 'Checking what arrived…',
	failed: 'The counts of the collectors could not be read.',
	done: `Nothing arrived in the last ${STATUS_WINDOWS[0]}. Check that the change is applied and that a collector of the cluster is connected.`,
};

/** What the collectors counted for a source that has no targets to check one by one. */
function SourceCounts({
	source,
	counts,
	check,
}: SourceCountsProps): JSX.Element {
	const unit = UNITS[sourceKindOf(source.kind).signal];
	const time = STATUS_WINDOWS[0];

	return (
		<div className={styles.toolbar} data-testid="source-counts">
			<div className={styles.lines}>
				{counts ? (
					<>
						<Text color="main">{`${formatCount(counts.received)} ${unit} arrived in the last ${time}.`}</Text>
						{counts.errors > 0 && (
							<Text color="danger">{`${formatCount(counts.errors)} reads failed. Open the collector to see its last error.`}</Text>
						)}
						{counts.refused > 0 && (
							<Text color="danger">{`${formatCount(counts.refused)} ${unit} were refused, because the collector is out of memory or SigNoz does not take them fast enough.`}</Text>
						)}
					</>
				) : (
					<Text>{WITHOUT_COUNTS[check]}</Text>
				)}
			</div>
			<SourceYaml source={source} />
		</div>
	);
}

export default SourceCounts;
