import { useState } from 'react';
import { InputField } from '@signozhq/ui/input';
import {
	CollectorCluster,
	TraceProcessingRule,
	previewTracesRules,
	PreviewTarget,
} from 'api/collectors';

import { STATUS_WINDOWS } from '../../constants';
import { usePreview } from '../../hooks/usePreview';
import { formatLabels } from '../../utils';
import PreviewForm from './PreviewForm';
import PreviewResult from './PreviewResult';

interface TracesPreviewProps {
	rules: TraceProcessingRule[];
	/** Undefined for all clusters. */
	clusters?: CollectorCluster[];
	pipeline: PreviewTarget;
}

function TracesPreview({
	rules,
	clusters,
	pipeline,
}: TracesPreviewProps): JSX.Element {
	const [window, setWindow] = useState(STATUS_WINDOWS[0]);
	const [service, setService] = useState('');
	const [filter, setFilter] = useState('');
	const { result, error, isRunning, run } = usePreview(previewTracesRules, {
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
							placeholder="has_error = true"
							value={filter}
							onChange={(e): void => setFilter(e.target.value)}
							testId="preview-filter"
						/>
					</>
				}
			/>
			{result && (
				<PreviewResult
					summary={`${result.beforeCount} spans become ${result.afterCount} (${result.reductionPercent}% fewer)`}
					reductionPercent={result.reductionPercent}
					notes={result.notes}
					rows={result.diffs.map(({ before, after, dropped, steps, older }) => ({
						before: `${before.serviceName} ${before.name} (${Math.round(before.durationMs)} ms, ${before.statusCode}) ${formatLabels(before.attributes)}`,
						after: after ? formatLabels(after.attributes) : '-',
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

export default TracesPreview;
