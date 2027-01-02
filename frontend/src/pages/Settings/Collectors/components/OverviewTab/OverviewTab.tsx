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
import { AppLink } from 'lib/router/AppLink';

import { STATUS_WINDOWS } from '../../constants';
import {
	buildReadyFleetAlerts,
	describeHealth,
	summarizeClusterTelemetry,
	worstClusterHealth,
} from '../../fleet/health';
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
	const readyAlerts = useMemo(() => buildReadyFleetAlerts(), []);

	const visibleClusters = useMemo(() => {
		if (!clusters) {
			return [];
		}
		return clusterId === ALL
			? clusters
			: clusters.filter((item) => item.id === clusterId);
	}, [clusters, clusterId]);

	const fleetHealth = useMemo(() => {
		if (visibleClusters.length === 0) {
			return null;
		}
		const totalCollectors = visibleClusters.reduce(
			(sum, item) => sum + item.collectorCount,
			0,
		);
		const connectedCollectors = visibleClusters.reduce(
			(sum, item) => sum + item.connectedCount,
			0,
		);
		const failedRollouts = visibleClusters.filter(
			({ configState }) => configState === 'failed',
		);
		const queuePressured = (telemetry?.collectors ?? []).filter(
			({ queueBytes, queueCapacity }) =>
				queueCapacity > 0 && queueBytes / queueCapacity >= 0.9,
		).length;
		const failedExports = (telemetry?.signals ?? []).reduce(
			(sum, item) => sum + item.failed,
			0,
		);

		const overallState = worstClusterHealth(visibleClusters);
		const fallbackBadge = describeHealth({
			state:
				overallState !== 'unknown'
					? overallState
					: failedRollouts.length > 0 || failedExports > 0
						? 'error'
						: queuePressured > 0
							? 'warning'
							: totalCollectors > 0 && connectedCollectors > 0
								? 'healthy'
								: 'unknown',
			destinationState: 'unknown',
			reasons: [],
		});

		return {
			badge: fallbackBadge,
			totalCollectors,
			connectedCollectors,
			failedRollouts,
			queuePressured,
			failedExports,
		};
	}, [visibleClusters, telemetry]);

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
						<StatusBadge status={fleetHealth.badge} testId="fleet-health-badge" />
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
								{`${fleetHealth.queuePressured} collector queue >=90% full`}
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

			{visibleClusters.length > 0 && (
				<div className={shared.healthGrid} data-testid="cluster-health-grid">
					{visibleClusters.map((cluster) => {
						const summary = summarizeClusterTelemetry(
							cluster.id,
							telemetry?.collectors ?? [],
							cluster.health,
						);
						const reasonText = (cluster.health?.reasons ?? [])
							.map((r) => r.message)
							.join(' ');
						return (
							<div
								key={cluster.id}
								className={shared.healthCard}
								data-testid={`health-card-${cluster.name}`}
							>
								<div className={shared.healthCardHead}>
									<Text strong color="main">
										{cluster.name}
									</Text>
									<StatusBadge
										status={describeHealth(cluster.health)}
										title={reasonText || undefined}
										testId={`health-badge-${cluster.name}`}
									/>
								</div>
								<Text>
									{`${cluster.connectedCount}/${cluster.collectorCount} connected`}
									{summary.dropRatePercent !== null
										? ` · ${summary.dropRatePercent}% dropped`
										: ''}
									{summary.queuePeakPercent !== null
										? ` · queue ${summary.queuePeakPercent}%`
										: ''}
								</Text>
								{cluster.health?.reasons && cluster.health.reasons.length > 0 && (
									<Text>{cluster.health.reasons[0].message}</Text>
								)}
							</div>
						);
					})}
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

			<section className={shared.section} data-testid="ready-fleet-alerts">
				<h2 className={shared.heading}>Ready fleet alerts</h2>
				<div className={shared.readyAlerts}>
					{readyAlerts.map((alert) => (
						<div key={alert.id} className={shared.readyAlertItem}>
							<div className={shared.lines}>
								<Text strong color="main">
									{alert.title}
								</Text>
								<Text>{alert.description}</Text>
							</div>
							<AppLink
								to={alert.href}
								className={shared.link}
								data-testid={`ready-alert-${alert.id}`}
							>
								Create alert rule
							</AppLink>
						</div>
					))}
				</div>
			</section>
		</section>
	);
}

export default OverviewTab;
