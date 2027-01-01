import { useMemo, useState } from 'react';
import { Select } from '@signozhq/ui/select';
import { Skeleton } from '@signozhq/ui/skeleton';
import { ToggleGroup } from '@signozhq/ui/toggle-group';
import type { CollectorCluster, CollectorSource } from 'api/collectors';
import ROUTES from 'constants/routes';
import { AppLink } from 'lib/router/AppLink';

import { STATUS_WINDOWS } from '../../constants';
import { useSourceStatus } from '../../hooks/useCollectors';
import { getErrorMessage } from '../../utils';
import ErrorCallout from '../ErrorCallout';
import Text from '../Text';
import SampleMetricsTable from './SampleMetricsTable';
import SourceYaml from './SourceYaml';
import TargetsTable from './TargetsTable';

import styles from '../../Collectors.module.scss';

const ALL_CLUSTERS = '__all__';
const WINDOW_ITEMS = STATUS_WINDOWS.map((value) => ({ value, label: value }));

interface SourceDetailsProps {
	source: CollectorSource;
	clusters: CollectorCluster[];
}

function SourceDetails({ source, clusters }: SourceDetailsProps): JSX.Element {
	const [window, setWindow] = useState(STATUS_WINDOWS[0]);
	const [cluster, setCluster] = useState(ALL_CLUSTERS);
	const { data: status, error } = useSourceStatus(
		source.id,
		window,
		cluster === ALL_CLUSTERS ? undefined : cluster,
		true,
	);
	const clusterItems = useMemo(
		() => [
			{ type: 'item' as const, value: ALL_CLUSTERS, label: 'All clusters' },
			...clusters.map(({ name }) => ({
				type: 'item' as const,
				value: name,
				label: name,
			})),
		],
		[clusters],
	);
	const isEmpty =
		status?.targets.length === 0 && status.sampleMetrics.length === 0;

	return (
		<div className={styles.details} data-testid="source-details">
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
						testId="source-window"
					/>
					{clusters.length > 1 && (
						<Select
							aria-label="Cluster"
							placeholder="All clusters"
							items={clusterItems}
							value={cluster}
							onChange={setCluster}
							width={180}
							testId="source-cluster"
						/>
					)}
				</div>
				<div className={styles.actions}>
					<AppLink
						to={ROUTES.METRICS_EXPLORER}
						className={styles.link}
						data-testid="source-view-data"
					>
						View data
					</AppLink>
					<SourceYaml source={source} />
				</div>
			</div>

			<ErrorCallout
				message={
					error
						? getErrorMessage(error, 'The metrics could not be checked.')
						: status?.error
				}
				testId="source-status-error"
			/>
			{!status && !error && <Skeleton active paragraph={{ rows: 4 }} />}
			{isEmpty && !status?.error && (
				<Text testId="source-no-data">
					{`No metrics arrived in the last ${window}. Check that the change is applied, that the collector is connected, and that the address answers on ${source.spec.metricsPath ?? '/metrics'}.`}
				</Text>
			)}
			{status && status.targets.length > 0 && (
				<TargetsTable targets={status.targets} />
			)}
			{status && status.sampleMetrics.length > 0 && (
				<SampleMetricsTable metrics={status.sampleMetrics} />
			)}
		</div>
	);
}

export default SourceDetails;
