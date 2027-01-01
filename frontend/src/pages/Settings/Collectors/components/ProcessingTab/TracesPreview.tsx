import { useState } from 'react';
import { useMutation } from 'react-query';
import { InputField } from '@signozhq/ui/input';
import { previewTracesRules } from 'api/collectors';

import { STATUS_WINDOWS, TRACE_RULES } from '../../constants';
import { useRuleDrafts } from '../../hooks/useRuleDrafts';
import { formatLabels, getErrorMessage, toTraceRule } from '../../utils';
import PreviewForm from './PreviewForm';
import PreviewResult from './PreviewResult';
import RuleList from './RuleList';

function TracesPreview(): JSX.Element {
	const [window, setWindow] = useState(STATUS_WINDOWS[0]);
	const [service, setService] = useState('');
	const [filter, setFilter] = useState('');
	const drafts = useRuleDrafts({
		type: TRACE_RULES[0].type,
		values: { nameMatch: '/health$' },
	});
	const { mutate, data, error, isLoading } = useMutation(previewTracesRules);

	const run = (): void =>
		mutate({
			window,
			service: service.trim() || undefined,
			filter: filter.trim() || undefined,
			rules: drafts.rules.map(toTraceRule),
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
				rules={<RuleList definitions={TRACE_RULES} drafts={drafts} />}
			/>
			{data && !data.error && (
				<PreviewResult
					summary={`${data.beforeCount} spans become ${data.afterCount} (${data.reductionPercent}% fewer)`}
					notes={data.notes}
					rows={data.diffs.map(({ before, after, dropped, reason, changes }) => ({
						before: `${before.serviceName} ${before.name} (${Math.round(before.durationMs)} ms, ${before.statusCode}) ${formatLabels(before.attributes)}`,
						after: after ? formatLabels(after.attributes) : '-',
						dropped,
						note: [reason, ...(changes ?? [])].filter(Boolean).join(', '),
					}))}
					yaml={data.generatedYaml}
				/>
			)}
		</>
	);
}

export default TracesPreview;
