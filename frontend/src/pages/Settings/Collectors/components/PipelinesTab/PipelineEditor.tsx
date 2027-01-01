import { Button } from '@signozhq/ui/button';
import { Checkbox } from '@signozhq/ui/checkbox';
import { InputField } from '@signozhq/ui/input';
import type {
	CollectorCluster,
	CollectorPipeline,
	PipelineSignal,
} from 'api/collectors';

import {
	LOG_RULES,
	LOG_TEMPLATES,
	METRIC_RULES,
	METRIC_TEMPLATES,
	RULE_ORDER,
	TRACE_RULES,
	TRACE_TEMPLATES,
} from '../../constants';
import { usePipelineForm } from '../../hooks/usePipelineForm';
import { toLogRule, toMetricRule, toTraceRule } from '../../utils';
import ErrorCallout from '../ErrorCallout';
import FormFooter from '../FormFooter';
import Text from '../Text';
import LogsPreview from './LogsPreview';
import MetricsPreview from './MetricsPreview';
import RuleSection from './RuleSection';
import TracesPreview from './TracesPreview';

import styles from '../../Collectors.module.scss';

interface PipelineEditorProps {
	signal: PipelineSignal;
	pipeline: CollectorPipeline | null;
	clusters: CollectorCluster[];
	isAdmin: boolean;
	onClose: () => void;
}

/** Without the admin role, rules can be tried but not saved. */
function PipelineEditor({
	signal,
	pipeline,
	clusters,
	isAdmin,
	onClose,
}: PipelineEditorProps): JSX.Element {
	const form = usePipelineForm({ signal, pipeline, onSaved: onClose });
	const { values, change, metricDrafts, traceDrafts, logDrafts } = form;
	const section = {
		order: RULE_ORDER[signal],
		showTemplates: !pipeline,
		onNameChange: (name: string): void => change({ name }),
	};

	const toggleCluster = (id: string, isChosen: boolean): void =>
		change({
			clusterIds: isChosen
				? [...values.clusterIds, id]
				: values.clusterIds.filter((item) => item !== id),
		});

	const targets = values.allClusters
		? undefined
		: clusters.filter(({ id }) => values.clusterIds.includes(id));

	const target = {
		id: pipeline?.id,
		name: values.name.trim() || 'This pipeline',
	};

	let title = pipeline ? `Edit ${pipeline.name}` : `New ${signal} pipeline`;
	if (!isAdmin) {
		title = pipeline?.name ?? 'Try rules';
	}

	return (
		<div className={styles.stack} data-testid="pipeline-editor">
			<div className={styles.toolbar}>
				<Text strong color="main">
					{title}
				</Text>
				{isAdmin ? (
					<FormFooter
						submitText={pipeline ? 'Save' : 'Add pipeline'}
						isSaving={form.isSaving}
						missing={form.missing}
						onCancel={onClose}
						onSubmit={form.save}
					/>
				) : (
					<Button
						variant="outlined"
						color="secondary"
						size="sm"
						onClick={onClose}
						testId="pipeline-back"
					>
						Back
					</Button>
				)}
			</div>
			<ErrorCallout message={form.error} testId="pipeline-form-error" />
			{isAdmin && (
				<div className={styles.card}>
					<div className={styles.formRow}>
						<InputField
							label="Name"
							required
							value={values.name}
							placeholder="Drop noisy data"
							onChange={(e): void => change({ name: e.target.value })}
							testId="pipeline-name"
						/>
						<InputField
							label="Description"
							value={values.description}
							onChange={(e): void => change({ description: e.target.value })}
							testId="pipeline-description"
						/>
					</div>
					<div className={styles.section}>
						<Text strong color="main">
							Runs in
						</Text>
						<div className={styles.checks}>
							<Checkbox
								color="primary"
								value={values.allClusters}
								onChange={(isOn): void => change({ allClusters: isOn === true })}
								testId="pipeline-all-clusters"
							>
								All clusters, also new ones
							</Checkbox>
							{!values.allClusters &&
								clusters.map(({ id, name }) => (
									<Checkbox
										key={id}
										color="primary"
										value={values.clusterIds.includes(id)}
										onChange={(isOn): void => toggleCluster(id, isOn === true)}
										testId={`pipeline-in-${name}`}
									>
										{name}
									</Checkbox>
								))}
						</div>
					</div>
				</div>
			)}
			{signal === 'metrics' && (
				<>
					<RuleSection
						definitions={METRIC_RULES}
						templates={METRIC_TEMPLATES}
						drafts={metricDrafts}
						{...section}
					/>
					<MetricsPreview
						pipeline={target}
						clusters={targets}
						rules={metricDrafts.rules.map(toMetricRule)}
					/>
				</>
			)}
			{signal === 'traces' && (
				<>
					<RuleSection
						definitions={TRACE_RULES}
						templates={TRACE_TEMPLATES}
						drafts={traceDrafts}
						{...section}
					/>
					<TracesPreview
						pipeline={target}
						clusters={targets}
						rules={traceDrafts.rules.map(toTraceRule)}
					/>
				</>
			)}
			{signal === 'logs' && (
				<>
					<RuleSection
						definitions={LOG_RULES}
						templates={LOG_TEMPLATES}
						drafts={logDrafts}
						{...section}
					/>
					<LogsPreview
						pipeline={target}
						clusters={targets}
						rules={logDrafts.rules.map(toLogRule)}
					/>
				</>
			)}
		</div>
	);
}

export default PipelineEditor;
