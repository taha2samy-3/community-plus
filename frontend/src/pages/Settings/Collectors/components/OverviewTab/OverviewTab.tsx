import { useMemo, useState } from 'react';
import { Button } from '@signozhq/ui/button';
import { Skeleton } from '@signozhq/ui/skeleton';
import { ToggleGroup } from '@signozhq/ui/toggle-group';
import type {
	CollectorCluster,
	PipelineSignal,
	SourceStatusWindow,
} from 'api/collectors';
import { useSafeNavigate } from 'hooks/useSafeNavigate';

import { STATUS_WINDOWS } from '../../constants';
import { usePipelines, useTelemetry } from '../../hooks/useCollectors';
import { addCollectorsLink, reviewLink, tabLink } from '../../links';
import { getErrorMessage } from '../../utils';
import Choice from '../Choice';
import EmptyState from '../EmptyState';
import ErrorCallout from '../ErrorCallout';
import StatusBadge from '../StatusBadge';
import Text from '../Text';
import OverviewPipelines from './OverviewPipelines';
import SignalFlow from './SignalFlow';
import { AppLink } from 'lib/router/AppLink';

import shared from '../../Collectors.module.scss';
import styles from './OverviewTab.module.scss';

const SIGNALS: PipelineSignal[] = ['logs', 'traces', 'metrics'];
const WINDOW_ITEMS = STATUS_WINDOWS.map((value) => ({ value, label: value }));
const ALL = 'all';

interface OverviewTabProps {
	clusters?: CollectorCluster[];
	isAdmin: boolean;
}

/** Where the data comes from, and what becomes of it. */
function OverviewTab({ clusters, isAdmin }: OverviewTabProps): JSX.Element {
	const { safeNavigate } = useSafeNavigate();
	const [window, setWindow] = useState<SourceStatusWindow>('1h');
	const [clusterId, setClusterId] = useState(ALL);
	const { data: telemetry, error } = useTelemetry(window, {
		cluster: clusterId === ALL ? undefined : clusterId,
	});
	const { data: logs } = usePipelines('logs');
	const { data: traces } = usePipelines('traces');
	const { data: metrics } = usePipelines('metrics');
	const pipelines = useMemo(
		() => [...(logs ?? []), ...(traces ?? []), ...(metrics ?? [])],
		[logs, traces, metrics],
	);
	const fleetHealth = useMemo(() => {
		if (!clusters || clusters.length === 0) {
			return null;
		}
		const totalCollectors = clusters.reduce(
			(sum, item) => sum + item.collectorCount,
			0,
		);
		const connectedCollectors = clusters.reduce(
			(sum, item) => sum + item.connectedCount,
			0,
		);
		const disconnectedCollectors = Math.max(
			0,
			totalCollectors - connectedCollectors,
		);
		const failedRollouts = clusters.filter(
			({ configState }) => configState === 'failed',
		);
		const queuePressured = (telemetry?.collectors ?? []).filter(
			({ queueBytes, queueCapacity }) =>
				queueCapacity > 0 && queueBytes / queueCapacity >= 0.8,
		).length;
		const failedExports = (telemetry?.signals ?? []).reduce(
			(sum, item) => sum + item.failed,
			0,
		);

		let tone: 'success' | 'warning' | 'danger' = 'success';
		let label = 'Healthy';
		if (
			failedRollouts.length > 0 ||
			(totalCollectors > 0 && connectedCollectors === 0) ||
			failedExports > 0
		) {
			tone = 'danger';
			label = 'Action needed';
		} else if (disconnectedCollectors > 0 || queuePressured > 0) {
			tone = 'warning';
			label = 'Degraded';
		}

		return {
			tone,
			label,
			totalCollectors,
			connectedCollectors,
			disconnectedCollectors,
			failedRollouts,
			queuePressured,
			failedExports,
		};
	}, [clusters, telemetry]);

	if (!clusters) {
		return (
			<div className={shared.tab}>
				<Skeleton active paragraph={{ rows: 6 }} />
			</div>
		);
	}
	if (clusters.length === 0) {
		return (
			<div className={shared.tab}>
				<EmptyState
					title="No collectors yet"
					description="Collectors read your logs, metrics and traces where they are, change or drop what you choose, and send the rest to SigNoz. One command adds them."
					action={
						isAdmin ? (
							<Button
								variant="solid"
								color="primary"
								size="sm"
								onClick={(): void => safeNavigate(addCollectorsLink())}
								testId="overview-add"
							>
								Add collectors
							</Button>
						) : undefined
					}
				/>
			</div>
		);
	}

	return (
		<section className={shared.tab} data-testid="overview-tab">
			{fleetHealth && (
				<div className={shared.healthStrip} data-testid="fleet-health-strip">
					<div className={shared.healthItems}>
						<StatusBadge
							status={{ label: fleetHealth.label, color: fleetHealth.tone }}
							testId="fleet-health-badge"
						/>
						<Text>
							{`${fleetHealth.connectedCollectors}/${fleetHealth.totalCollectors} collectors connected`}
						</Text>
						{fleetHealth.failedRollouts.length > 0 && (
							<AppLink
								to={reviewLink(fleetHealth.failedRollouts[0].id, undefined, 'overview')}
								className={shared.link}
								data-testid="fleet-health-failed-rollout"
							>
								{`${fleetHealth.failedRollouts.length} rollout failed`}
							</AppLink>
						)}
						{fleetHealth.queuePressured > 0 && (
							<Text color="danger">
								{`${fleetHealth.queuePressured} collector queue ≥80% full`}
							</Text>
						)}
						{fleetHealth.failedExports > 0 && (
							<Text color="danger">
								{`${fleetHealth.failedExports} export failures in ${window}`}
							</Text>
						)}
					</div>
					<AppLink to={tabLink('clusters')} className={shared.link}>
						View collectors
					</AppLink>
				</div>
			)}
			<div className={shared.actions}>
				{clusters.length > 1 && (
					<div className={shared.picker}>
						<Choice
							label="Cluster"
							items={[
								{ value: ALL, label: 'All clusters' },
								...clusters.map(({ id, name }) => ({ value: id, label: name })),
							]}
							value={clusterId}
							onChange={setClusterId}
							placeholder="All clusters"
							testId="overview-cluster"
						/>
					</div>
				)}
				<ToggleGroup
					type="single"
					variant="outlined"
					color="secondary"
					size="sm"
					aria-label="Time range"
					items={WINDOW_ITEMS}
					value={window}
					onChange={(next): void =>
						setWindow(STATUS_WINDOWS.find((item) => item === next) ?? window)
					}
					testId="overview-window"
				/>
			</div>
			<ErrorCallout
				message={
					error
						? getErrorMessage(error, 'The numbers could not be loaded.')
						: telemetry?.error
				}
				testId="overview-error"
			/>
			{telemetry ? (
				<div className={styles.flows}>
					{SIGNALS.map((signal) => (
						<SignalFlow
							key={signal}
							signal={signal}
							telemetry={telemetry}
							pipelines={pipelines}
						/>
					))}
				</div>
			) : (
				!error && <Skeleton active paragraph={{ rows: 6 }} />
			)}
			{pipelines.length > 0 && (
				<OverviewPipelines pipelines={pipelines} telemetry={telemetry} />
			)}
		</section>
	);
}

export default OverviewTab;
