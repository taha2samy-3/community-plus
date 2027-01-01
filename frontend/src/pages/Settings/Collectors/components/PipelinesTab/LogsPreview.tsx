import { useState } from 'react';
import { InputField } from '@signozhq/ui/input';
import {
	CollectorCluster,
	LogPreviewResponse,
	LogProcessingRule,
	LogSample,
	previewLogsRules,
} from 'api/collectors';

import { STATUS_WINDOWS } from '../../constants';
import { usePreview } from '../../hooks/usePreview';
import { formatLabels, formatSampleCount } from '../../utils';
import PreviewForm from './PreviewForm';
import PreviewResult from './PreviewResult';

interface LogsPreviewProps {
	rules: LogProcessingRule[];
	/** All when it is empty. */
	clusters: CollectorCluster[];
}

function formatLog({ body, attributes }: LogSample): string {
	return attributes && Object.keys(attributes).length > 0
		? `${body} ${formatLabels(attributes)}`
		: body;
}

/** Counts all logs when the rules drop some, and the newest logs otherwise. */
function summarize(
	{ effect, diffs, beforeCount, droppedCount }: LogPreviewResponse,
	window: string,
): string {
	const changed = diffs.filter(({ changes }) => changes?.length).length;
	const newest = `Of the newest ${beforeCount} logs, ${droppedCount} are dropped and ${changed} changed.`;
	if (!effect) {
		return newest;
	}
	const left = effect.total - effect.dropped;
	return `${formatSampleCount(effect.total)} logs of the last ${window} become ${formatSampleCount(left)} (${effect.reductionPercent}% fewer). ${newest}`;
}

function LogsPreview({ rules, clusters }: LogsPreviewProps): JSX.Element {
	const [window, setWindow] = useState(STATUS_WINDOWS[0]);
	const [service, setService] = useState('');
	const [filter, setFilter] = useState('');
	const { result, error, isRunning, run } = usePreview(previewLogsRules, {
		window,
		service: service.trim() || undefined,
		filter: filter.trim() || undefined,
		clusterIds: clusters.length > 0 ? clusters.map(({ id }) => id) : undefined,
		rules,
	});

	return (
		<>
			<PreviewForm
				window={window}
				onWindowChange={setWindow}
				clusters={clusters}
				error={error}
				isRunning={isRunning}
				onRun={run}
				filters={
					<>
						<InputField
							label="Service"
							placeholder="All services"
							value={service}
							onChange={(e): void => setService(e.target.value)}
							testId="preview-service"
						/>
						<InputField
							label="Filter"
							placeholder="severity_text = 'ERROR'"
							value={filter}
							onChange={(e): void => setFilter(e.target.value)}
							testId="preview-filter"
						/>
					</>
				}
			/>
			{result && (
				<PreviewResult
					summary={summarize(result, window)}
					reductionPercent={
						result.effect?.reductionPercent ?? result.reductionPercent
					}
					notes={result.notes}
					rows={result.diffs.map(({ before, after, dropped, reason, changes }) => ({
						before: [before.serviceName, before.severity, formatLog(before)]
							.filter(Boolean)
							.join(' '),
						after: after ? formatLog(after) : '-',
						dropped,
						note: [reason, ...(changes ?? [])].filter(Boolean).join(', '),
					}))}
					yaml={result.generatedYaml}
				/>
			)}
		</>
	);
}

export default LogsPreview;
