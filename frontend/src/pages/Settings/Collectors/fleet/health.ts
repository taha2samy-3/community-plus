import type {
	ClusterHealth,
	CollectorCluster,
	CollectorUsage,
	HealthState,
} from 'api/collectors';
import { PANEL_TYPES } from 'constants/queryBuilder';
import {
	AlertThresholdMatchType,
	AlertThresholdOperator,
} from 'container/CreateAlert/context/types';
import { buildAlertUrl } from 'pages/DashboardPage/DashboardContainer/PanelsAndSectionsLayout/Panel/utils/buildCreateAlertUrl';
import { DataTypes } from 'types/api/queryBuilder/queryAutocompleteResponse';
import { EQueryType } from 'types/common/dashboard';
import { DataSource, ReduceOperators } from 'types/common/queryBuilder';

import type { StatusView } from '../types';

const HEALTH_VIEWS: Record<HealthState, StatusView> = {
	healthy: { label: 'Healthy', color: 'success' },
	warning: { label: 'Warning', color: 'warning' },
	error: { label: 'Error', color: 'danger' },
	unknown: { label: 'Unknown', color: 'secondary' },
};

export function describeHealth(health: ClusterHealth | undefined): StatusView {
	return HEALTH_VIEWS[health?.state ?? 'unknown'];
}

export function healthSeverity(state: HealthState): number {
	switch (state) {
		case 'error':
			return 3;
		case 'warning':
			return 2;
		case 'healthy':
			return 1;
		default:
			return 0;
	}
}

export interface ClusterTelemetrySummary {
	dropRatePercent: number | null;
	queuePeakPercent: number | null;
	failed: number;
	sent: number;
}

/** Aggregates per-cluster exporter delivery metrics from `CollectorUsage.clusterId`. */
export function summarizeClusterTelemetry(
	clusterId: string,
	usages: CollectorUsage[],
	health?: ClusterHealth,
): ClusterTelemetrySummary {
	const rows = usages.filter((usage) => usage.clusterId === clusterId);
	if (rows.length === 0) {
		return {
			dropRatePercent:
				health?.dropRatePercent !== undefined ? health.dropRatePercent : null,
			queuePeakPercent:
				health?.queuePeakPercent !== undefined ? health.queuePeakPercent : null,
			failed: 0,
			sent: 0,
		};
	}
	const sent = rows.reduce((sum, item) => sum + item.sent, 0);
	const failed = rows.reduce((sum, item) => sum + item.failed, 0);
	const total = sent + failed;
	const dropRatePercent =
		total > 0 ? Math.round((failed / total) * 1000) / 10 : 0;
	const queueRatios = rows
		.filter((item) => item.queueCapacity > 0)
		.map((item) => (item.queueBytes / item.queueCapacity) * 100);
	const queuePeakPercent =
		queueRatios.length > 0 ? Math.round(Math.max(...queueRatios) * 10) / 10 : 0;
	return { dropRatePercent, queuePeakPercent, failed, sent };
}

export function worstClusterHealth(clusters: CollectorCluster[]): HealthState {
	if (clusters.length === 0) {
		return 'unknown';
	}
	return clusters.reduce<HealthState>((worst, cluster) => {
		const candidate = cluster.health?.state ?? 'unknown';
		return healthSeverity(candidate) > healthSeverity(worst) ? candidate : worst;
	}, 'unknown');
}

export interface ReadyFleetAlert {
	id: string;
	title: string;
	description: string;
	href: string;
}

function buildPromAlertUrl(
	id: string,
	expr: string,
	thresholdValue: number,
	operator: AlertThresholdOperator,
	unit?: string,
): string {
	return buildAlertUrl(
		{
			id: `fleet-alert-${id}`,
			queryType: EQueryType.PROM,
			builder: {
				queryData: [
					{
						queryName: 'A',
						dataSource: DataSource.METRICS,
						expression: 'A',
						disabled: false,
						stepInterval: 60,
						aggregateAttribute: {
							id: '',
							key: '',
							dataType: DataTypes.EMPTY,
							type: '',
						},
						aggregateOperator: 'noop',
						timeAggregation: 'rate',
						spaceAggregation: 'sum',
						functions: [],
						filters: { items: [], op: 'AND' },
						groupBy: [],
						having: { expression: '' },
						limit: null,
						orderBy: [],
						legend: '',
						reduceTo: ReduceOperators.AVG,
					},
				],
				queryFormulas: [],
				queryTraceOperator: [],
			},
			promql: [{ name: 'A', query: expr, legend: '', disabled: false }],
			clickhouse_sql: [{ name: 'A', query: '', legend: '', disabled: false }],
		},
		PANEL_TYPES.TIME_SERIES,
		unit,
		{
			matchType: AlertThresholdMatchType.AT_LEAST_ONCE,
			operator,
			threshold: {
				id: `fleet-threshold-${id}`,
				label: 'critical',
				thresholdValue,
				recoveryThresholdValue: null,
				unit: unit ?? '',
				channels: [],
				color: '#E5484D',
			},
		},
	);
}

/** Prebuilt SigNoz alert links backed by the real OTel collector metrics already scraped. */
export function buildReadyFleetAlerts(): ReadyFleetAlert[] {
	return [
		{
			id: 'export-failures',
			title: 'Exporter failures',
			description:
				'Alerts when collectors fail to export logs, spans, or metrics.',
			href: buildPromAlertUrl(
				'export-failures',
				'sum(rate(otelcol_exporter_send_failed_log_records[5m])) + sum(rate(otelcol_exporter_send_failed_spans[5m])) + sum(rate(otelcol_exporter_send_failed_metric_points[5m]))',
				0,
				AlertThresholdOperator.IS_ABOVE,
			),
		},
		{
			id: 'queue-saturation',
			title: 'Exporter queue >= 90%',
			description: 'Alerts before retry queues fill up and drop telemetry.',
			href: buildPromAlertUrl(
				'queue-saturation',
				'max(otelcol_exporter_queue_size / clamp_min(otelcol_exporter_queue_capacity, 1)) * 100',
				90,
				AlertThresholdOperator.IS_ABOVE_OR_EQUAL_TO,
				'percent',
			),
		},
		{
			id: 'memory-pressure',
			title: 'High collector memory',
			description: 'Alerts when a collector exceeds 1 GB RSS memory.',
			href: buildPromAlertUrl(
				'memory-pressure',
				'max by ("service.instance.id") (otelcol_process_memory_rss) / 1073741824',
				1,
				AlertThresholdOperator.IS_ABOVE,
				'gbytes',
			),
		},
	];
}
