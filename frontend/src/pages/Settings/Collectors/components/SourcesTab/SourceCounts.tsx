import { useMemo, useState } from 'react';
import { Select } from '@signozhq/ui/select';
import { ToggleGroup } from '@signozhq/ui/toggle-group';
import type {
	CollectorCluster,
	CollectorSource,
	PipelineSignal,
	SourceStatusWindow,
	SourceTelemetry,
} from 'api/collectors';
import ROUTES from 'constants/routes';
import { AppLink } from 'lib/router/AppLink';

import { STATUS_WINDOWS } from '../../constants';
import { useTelemetry } from '../../hooks/useCollectors';
import { UNITS } from '../../pipelines/constants';
import { sourceKindOf } from '../../sources/kinds';
import type { CheckState } from '../../types';
import { formatCount } from '../../utils';
import Text from '../Text';
import SourceYaml from './SourceYaml';

import styles from '../../Collectors.module.scss';

const ALL_CLUSTERS = '__all__';
const WINDOW_ITEMS = STATUS_WINDOWS.map((value) => ({ value, label: value }));

const EXPLORER_ROUTES: Record<PipelineSignal, string> = {
	logs: ROUTES.LOGS_EXPLORER,
	metrics: ROUTES.METRICS_EXPLORER,
	traces: ROUTES.TRACES_EXPLORER,
};

interface SourceCountsProps {
	source: CollectorSource;
	clusters: CollectorCluster[];
	counts: SourceTelemetry | undefined;
	check: CheckState;
}

/** What the collectors counted for a source that has no targets to check one by one. */
function SourceCounts({
	source,
	clusters,
	counts: defaultCounts,
	check: defaultCheck,
}: SourceCountsProps): JSX.Element {
	const [window, setWindow] = useState<SourceStatusWindow>(STATUS_WINDOWS[0]);
	const [clusterId, setClusterId] = useState(ALL_CLUSTERS);
	const isDefaultQuery =
		window === STATUS_WINDOWS[0] && clusterId === ALL_CLUSTERS;
	const { data: scopedTelemetry, isError: hasScopedError } = useTelemetry(
		window,
		{ cluster: clusterId === ALL_CLUSTERS ? undefined : clusterId },
		!isDefaultQuery,
	);

	const counts = isDefaultQuery
		? defaultCounts
		: scopedTelemetry?.sources.find(({ sourceId }) => sourceId === source.id);
	let check: CheckState = defaultCheck;
	if (!isDefaultQuery) {
		if (hasScopedError || scopedTelemetry?.error) {
			check = 'failed';
		} else {
			check = scopedTelemetry ? 'done' : 'running';
		}
	}

	const clusterItems = useMemo(
		() => [
			{ type: 'item' as const, value: ALL_CLUSTERS, label: 'All clusters' },
			...clusters.map(({ id, name }) => ({
				type: 'item' as const,
				value: id,
				label: name,
			})),
		],
		[clusters],
	);

	const { signal } = sourceKindOf(source.kind);
	const unit = UNITS[signal];

	const emptyText: Record<CheckState, string> = {
		running: 'Checking what arrived…',
		failed: 'The counts of the collectors could not be read.',
		done: `Nothing arrived in the last ${window}. Check that the change is applied and that a collector of the cluster is connected.`,
	};

	return (
		<div className={styles.details} data-testid="source-counts">
			<div className={styles.toolbar}>
				<div className={styles.actions}>
					<ToggleGroup
						type="single"
						variant="outlined"
						color="secondary"
						size="sm"
						aria-label="Time range"
						items={WINDOW_ITEMS}
						value={window}
						onChange={(next): void =>
							setWindow((prev) => STATUS_WINDOWS.find((w) => w === next) ?? prev)
						}
						testId="source-counts-window"
					/>
					{clusters.length > 1 && (
						<Select
							aria-label="Cluster"
							placeholder="All clusters"
							items={clusterItems}
							value={clusterId}
							onChange={setClusterId}
							width={180}
							testId="source-counts-cluster"
						/>
					)}
				</div>
				<div className={styles.actions}>
					<AppLink
						to={EXPLORER_ROUTES[signal]}
						className={styles.link}
						data-testid="source-view-data"
					>
						View data
					</AppLink>
					<SourceYaml source={source} />
				</div>
			</div>
			<div className={styles.lines}>
				{counts ? (
					<>
						<Text color="main">{`${formatCount(counts.received)} ${unit} arrived in the last ${window}.`}</Text>
						{counts.errors > 0 && (
							<Text color="danger">{`${formatCount(counts.errors)} reads failed. Open the collector to see its last error.`}</Text>
						)}
						{counts.refused > 0 && (
							<Text color="danger">{`${formatCount(counts.refused)} ${unit} were refused, because the collector is out of memory or SigNoz does not take them fast enough.`}</Text>
						)}
					</>
				) : (
					<Text>{emptyText[check]}</Text>
				)}
			</div>
		</div>
	);
}

export default SourceCounts;
