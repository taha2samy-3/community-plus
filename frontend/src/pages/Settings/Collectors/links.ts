import ROUTES from 'constants/routes';
import type { PipelineSignal } from 'api/collectors';

import type { CollectorsTab } from './types';

const PIPELINE_PAGES: Record<PipelineSignal, string> = {
	logs: ROUTES.LOGS_PIPELINES,
	traces: ROUTES.TRACES_PIPELINES,
	metrics: ROUTES.METRICS_EXPLORER_PIPELINES,
};

function collectorsLink(params: Record<string, string>): string {
	return `${ROUTES.COLLECTORS}?${new URLSearchParams(params).toString()}`;
}

export function tabLink(tab: CollectorsTab): string {
	return collectorsLink({ tab });
}

/** Without a version, the changes that are saved and not applied. */
export function reviewLink(
	clusterId: string,
	version?: number,
	from?: CollectorsTab,
): string {
	return collectorsLink({
		view: 'review',
		cluster: clusterId,
		...(version ? { version: String(version) } : {}),
		...(from ? { from } : {}),
	});
}

export function addCollectorsLink(clusterId?: string): string {
	return collectorsLink({
		view: 'add',
		...(clusterId ? { cluster: clusterId } : {}),
	});
}

export function collectorLink(clusterId: string, collectorId: string): string {
	return collectorsLink({
		view: 'collector',
		cluster: clusterId,
		collector: collectorId,
	});
}

export function pipelineLink(signal: PipelineSignal, id: string): string {
	return `${PIPELINE_PAGES[signal]}?${new URLSearchParams({ pipeline: id }).toString()}`;
}
