import { useState } from 'react';
import {
	CollectorPipeline,
	createPipeline,
	UpdatePipelineInput,
	updatePipeline,
} from 'api/collectors';

import { LOG_RULES, METRIC_RULES, TRACE_RULES } from '../constants';
import type {
	PipelineFormValues,
	UsePipelineFormArgs,
	UsePipelineFormReturn,
} from '../types';
import {
	getErrorMessage,
	toLogRule,
	toMetricRule,
	toRuleDrafts,
	toTraceRule,
} from '../utils';
import { useCollectorMutation } from './useCollectors';
import { useRuleDrafts } from './useRuleDrafts';

function toFormValues(pipeline: CollectorPipeline | null): PipelineFormValues {
	return {
		name: pipeline?.name ?? '',
		description: pipeline?.description ?? '',
		allClusters: pipeline?.allClusters ?? true,
		clusterIds: pipeline?.clusterIds ?? [],
	};
}

export function usePipelineForm({
	signal,
	pipeline,
	onSaved,
}: UsePipelineFormArgs): UsePipelineFormReturn {
	const [values, setValues] = useState(() => toFormValues(pipeline));
	const [error, setError] = useState<string | null>(null);
	const metricDrafts = useRuleDrafts(
		toRuleDrafts(pipeline?.metricRules, METRIC_RULES[0].type),
	);
	const traceDrafts = useRuleDrafts(
		toRuleDrafts(pipeline?.traceRules, TRACE_RULES[0].type),
	);
	const logDrafts = useRuleDrafts(
		toRuleDrafts(pipeline?.logRules, LOG_RULES[0].type),
	);
	const { mutateAsync: persist, isLoading: isSaving } = useCollectorMutation(
		(input: UpdatePipelineInput) =>
			pipeline
				? updatePipeline(pipeline.id, input)
				: createPipeline({ ...input, signal }),
	);

	const ruleCount = {
		metrics: metricDrafts.rules.length,
		traces: traceDrafts.rules.length,
		logs: logDrafts.rules.length,
	}[signal];
	let missing: string | null = null;
	if (!values.name.trim()) {
		missing = 'Enter a name';
	} else if (ruleCount === 0) {
		missing = 'Add at least one rule';
	} else if (!values.allClusters && values.clusterIds.length === 0) {
		missing = 'Choose at least one cluster';
	}

	const change = (patch: Partial<PipelineFormValues>): void =>
		setValues((prev) => ({ ...prev, ...patch }));

	const save = async (): Promise<void> => {
		setError(null);
		try {
			await persist({
				...values,
				enabled: pipeline?.enabled ?? true,
				...{
					metrics: { metricRules: metricDrafts.rules.map(toMetricRule) },
					traces: { traceRules: traceDrafts.rules.map(toTraceRule) },
					logs: { logRules: logDrafts.rules.map(toLogRule) },
				}[signal],
			});
			onSaved();
		} catch (err) {
			setError(getErrorMessage(err, 'The pipeline could not be saved.'));
		}
	};

	return {
		values,
		change,
		metricDrafts,
		traceDrafts,
		logDrafts,
		missing,
		error,
		isSaving,
		save,
	};
}
