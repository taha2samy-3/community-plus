import { useState } from 'react';
import { InputField } from '@signozhq/ui/input';
import {
	CollectorCluster,
	MetricProcessingRule,
	previewMetricsRules,
	PreviewTarget,
} from 'api/collectors';

import { STATUS_WINDOWS } from '../../constants';
import { usePreview } from '../../hooks/usePreview';
import { formatLabels } from '../../utils';
import PreviewForm from './PreviewForm';
import PreviewResult from './PreviewResult';

interface MetricsPreviewProps {
	rules: MetricProcessingRule[];
	/** Undefined for all clusters. */
	clusters?: CollectorCluster[];
	pipeline: PreviewTarget;
}

function MetricsPreview({
	rules,
	clusters,
	pipeline,
}: MetricsPreviewProps): JSX.Element {
	const [window, setWindow] = useState(STATUS_WINDOWS[0]);
	const [metricName, setMetricName] = useState('');
	const [jobName, setJobName] = useState('');
	const { result, error, isRunning, run } = usePreview(previewMetricsRules, {
		window,
		metricName: metricName.trim() || undefined,
		jobName: jobName.trim() || undefined,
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
							label="Metric"
							placeholder="All metrics"
							value={metricName}
							onChange={(e): void => setMetricName(e.target.value)}
							testId="preview-metric"
						/>
						<InputField
							label="Source"
							placeholder="All sources"
							value={jobName}
							onChange={(e): void => setJobName(e.target.value)}
							testId="preview-job"
						/>
					</>
				}
			/>
			{result && (
				<PreviewResult
					summary={`${result.uniqueSeriesBefore} series become ${result.uniqueSeriesAfter} (${result.reductionPercent}% fewer), ${result.droppedCount} of ${result.beforeCount} samples dropped`}
					reductionPercent={result.reductionPercent}
					notes={result.notes}
					rows={result.diffs.map(({ before, after, dropped, steps }) => ({
						before: `${before.name} ${formatLabels(before.labels)}`,
						after: after ? `${after.name} ${formatLabels(after.labels)}` : '-',
						dropped,
						steps: steps ?? [],
					}))}
					yaml={result.generatedYaml}
					target={pipeline.name ?? ''}
				/>
			)}
		</>
	);
}

export default MetricsPreview;
