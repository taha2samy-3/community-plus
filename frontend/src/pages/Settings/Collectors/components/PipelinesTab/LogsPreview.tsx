import { useState } from 'react';
import { InputField } from '@signozhq/ui/input';
import {
	CollectorCluster,
	LogPreviewResponse,
	LogProcessingRule,
	LogSample,
	previewLogsRules,
	PreviewTarget,
} from 'api/collectors';

import { STATUS_WINDOWS } from '../../constants';
import { usePreview } from '../../hooks/usePreview';
import { formatLabels, formatSampleCount } from '../../utils';
import PreviewForm from './PreviewForm';
import PreviewResult from './PreviewResult';

interface LogsPreviewProps {
	rules: LogProcessingRule[];
	/** Undefined for all clusters. */
	clusters?: CollectorCluster[];
	pipeline: PreviewTarget;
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
	const changed = diffs.filter(
		({ steps, dropped, older }) => !older && !dropped && steps?.length,
	).length;
	const newest = `Of the newest ${beforeCount} logs, ${droppedCount} are dropped and ${changed} changed.`;
	if (!effect) {
		return newest;
	}
	const left = effect.total - effect.dropped;
	const how = effect.estimatedFrom
		? ` This pipeline alone, estimated from the newest ${effect.estimatedFrom}.`
		: ' This pipeline alone.';
	return `${formatSampleCount(effect.total)} logs of the last ${window} become ${formatSampleCount(left)} (${effect.reductionPercent}% fewer).${how} ${newest}`;
}

function LogsPreview({
	rules,
	clusters,
	pipeline,
}: LogsPreviewProps): JSX.Element {
	const [window, setWindow] = useState(STATUS_WINDOWS[0]);
	const [service, setService] = useState('');
	const [filter, setFilter] = useState('');
	const { result, error, isRunning, run } = usePreview(previewLogsRules, {
		window,
		service: service.trim() || undefined,
		filter: filter.trim() || undefined,
		pipeline,
		clusterIds: clusters?.map(({ id }) => id),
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
					rows={result.diffs.map(({ before, after, dropped, steps, older }) => ({
						before: [before.serviceName, before.severity, formatLog(before)]
							.filter(Boolean)
							.join(' '),
						after: after ? formatLog(after) : '-',
						dropped,
						steps: steps ?? [],
						older,
					}))}
					yaml={result.generatedYaml}
					target={pipeline.name ?? ''}
				/>
			)}
		</>
	);
}

export default LogsPreview;
