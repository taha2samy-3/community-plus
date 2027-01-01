import { useState } from 'react';
import { useMutation } from 'react-query';
import { InputField } from '@signozhq/ui/input';
import { MetricProcessingRule, previewMetricsRules } from 'api/collectors';

import { STATUS_WINDOWS } from '../../constants';
import { formatLabels, getErrorMessage } from '../../utils';
import PreviewForm from './PreviewForm';
import PreviewResult from './PreviewResult';

interface MetricsPreviewProps {
	rules: MetricProcessingRule[];
}

function MetricsPreview({ rules }: MetricsPreviewProps): JSX.Element {
	const [window, setWindow] = useState(STATUS_WINDOWS[0]);
	const [metricName, setMetricName] = useState('');
	const [jobName, setJobName] = useState('');
	const { mutate, data, error, isLoading } = useMutation(previewMetricsRules);

	const run = (): void =>
		mutate({
			window,
			metricName: metricName.trim() || undefined,
			jobName: jobName.trim() || undefined,
			rules,
		});

	return (
		<>
			<PreviewForm
				window={window}
				onWindowChange={setWindow}
				error={error ? getErrorMessage(error, 'The preview failed.') : data?.error}
				isRunning={isLoading}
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
			{data && !data.error && (
				<PreviewResult
					summary={`${data.uniqueSeriesBefore} series become ${data.uniqueSeriesAfter} (${data.reductionPercent}% fewer), ${data.droppedCount} of ${data.beforeCount} samples dropped`}
					notes={data.notes}
					rows={data.diffs.map(({ before, after, dropped, changes }) => ({
						before: `${before.name} ${formatLabels(before.labels)}`,
						after: after ? `${after.name} ${formatLabels(after.labels)}` : '-',
						dropped,
						note: changes?.join(', ') ?? '',
					}))}
					yaml={data.generatedYaml}
				/>
			)}
		</>
	);
}

export default MetricsPreview;
