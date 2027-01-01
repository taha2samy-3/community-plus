import { useState } from 'react';
import { InputField } from '@signozhq/ui/input';
import {
	CollectorCluster,
	TraceProcessingRule,
	previewTracesRules,
} from 'api/collectors';

import { STATUS_WINDOWS } from '../../constants';
import { usePreview } from '../../hooks/usePreview';
import { formatLabels } from '../../utils';
import PreviewForm from './PreviewForm';
import PreviewResult from './PreviewResult';

interface TracesPreviewProps {
	rules: TraceProcessingRule[];
	/** All when it is empty. */
	clusters: CollectorCluster[];
}

function TracesPreview({ rules, clusters }: TracesPreviewProps): JSX.Element {
	const [window, setWindow] = useState(STATUS_WINDOWS[0]);
	const [service, setService] = useState('');
	const [filter, setFilter] = useState('');
	const { result, error, isRunning, run } = usePreview(previewTracesRules, {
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
					rows={result.diffs.map(({ before, after, dropped, reason, changes }) => ({
						before: `${before.serviceName} ${before.name} (${Math.round(before.durationMs)} ms, ${before.statusCode}) ${formatLabels(before.attributes)}`,
						after: after ? formatLabels(after.attributes) : '-',
						dropped,
						note: [reason, ...(changes ?? [])].filter(Boolean).join(', '),
					}))}
					yaml={result.generatedYaml}
				/>
			)}
		</>
	);
}

export default TracesPreview;
