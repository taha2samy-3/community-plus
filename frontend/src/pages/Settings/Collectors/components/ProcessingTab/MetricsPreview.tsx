import { useState } from 'react';
import { useMutation } from 'react-query';
import { InputField } from '@signozhq/ui/input';
import { previewMetricsRules } from 'api/collectors';

import { METRIC_RULES, STATUS_WINDOWS } from '../../constants';
import { useRuleDrafts } from '../../hooks/useRuleDrafts';
import { formatLabels, getErrorMessage, toMetricRule } from '../../utils';
import PreviewForm from './PreviewForm';
import PreviewResult from './PreviewResult';
import RuleList from './RuleList';

function MetricsPreview(): JSX.Element {
	const [window, setWindow] = useState(STATUS_WINDOWS[0]);
	const [metricName, setMetricName] = useState('');
	const [jobName, setJobName] = useState('');
	const drafts = useRuleDrafts({
		type: METRIC_RULES[2].type,
		values: { label: 'instance' },
	});
	const { mutate, data, error, isLoading } = useMutation(previewMetricsRules);

	const run = (): void =>
		mutate({
			window,
			metricName: metricName.trim() || undefined,
			jobName: jobName.trim() || undefined,
			rules: drafts.rules.map(toMetricRule),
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
				rules={<RuleList definitions={METRIC_RULES} drafts={drafts} />}
			/>
			{data && !data.error && (
				<PreviewResult
					summary={`${data.uniqueSeriesBefore} series become ${data.uniqueSeriesAfter} (${data.reductionPercent}% fewer), ${data.droppedCount} of ${data.beforeCount} samples dropped`}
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
