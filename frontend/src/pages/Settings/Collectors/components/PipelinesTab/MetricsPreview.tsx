import { useState } from 'react';
import { InputField } from '@signozhq/ui/input';
import {
	CollectorCluster,
	MetricProcessingRule,
	previewMetricsRules,
} from 'api/collectors';

import { STATUS_WINDOWS } from '../../constants';
import { usePreview } from '../../hooks/usePreview';
import { formatLabels } from '../../utils';
import PreviewForm from './PreviewForm';
import PreviewResult from './PreviewResult';

interface MetricsPreviewProps {
	rules: MetricProcessingRule[];
	/** All when it is empty. */
	clusters: CollectorCluster[];
}

function MetricsPreview({ rules, clusters }: MetricsPreviewProps): JSX.Element {
	const [window, setWindow] = useState(STATUS_WINDOWS[0]);
	const [metricName, setMetricName] = useState('');
	const [jobName, setJobName] = useState('');
	const { result, error, isRunning, run } = usePreview(previewMetricsRules, {
		window,
		metricName: metricName.trim() || undefined,
		jobName: jobName.trim() || undefined,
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
					rows={result.diffs.map(({ before, after, dropped, changes }) => ({
						before: `${before.name} ${formatLabels(before.labels)}`,
						after: after ? `${after.name} ${formatLabels(after.labels)}` : '-',
						dropped,
						note: changes?.join(', ') ?? '',
					}))}
					yaml={result.generatedYaml}
				/>
			)}
		</>
	);
}

export default MetricsPreview;
