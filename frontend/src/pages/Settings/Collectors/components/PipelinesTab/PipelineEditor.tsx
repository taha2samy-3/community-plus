import { Button } from '@signozhq/ui/button';
import { Checkbox } from '@signozhq/ui/checkbox';
import { InputField } from '@signozhq/ui/input';
import type {
	CollectorCluster,
	CollectorPipeline,
	PipelineSignal,
} from 'api/collectors';

import { METRIC_RULES, RULE_ORDER, TRACE_RULES } from '../../constants';
import { usePipelineForm } from '../../hooks/usePipelineForm';
import { toMetricRule, toTraceRule } from '../../utils';
import ErrorCallout from '../ErrorCallout';
import FormFooter from '../FormFooter';
import Text from '../Text';
import MetricsPreview from './MetricsPreview';
import RuleList from './RuleList';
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
	const { values, change, metricDrafts, traceDrafts } = form;

	const toggleCluster = (id: string, isChosen: boolean): void =>
		change({
			clusterIds: isChosen
				? [...values.clusterIds, id]
				: values.clusterIds.filter((item) => item !== id),
		});

	const targets = values.allClusters
		? []
		: clusters.filter(({ id }) => values.clusterIds.includes(id));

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
			<div className={styles.card}>
				<Text>{RULE_ORDER[signal]}</Text>
				{signal === 'metrics' ? (
					<RuleList definitions={METRIC_RULES} drafts={metricDrafts} />
				) : (
					<RuleList definitions={TRACE_RULES} drafts={traceDrafts} />
				)}
			</div>
			{signal === 'metrics' ? (
				<MetricsPreview
					clusters={targets}
					rules={metricDrafts.rules.map(toMetricRule)}
				/>
			) : (
				<TracesPreview
					clusters={targets}
					rules={traceDrafts.rules.map(toTraceRule)}
				/>
			)}
		</div>
	);
}

export default PipelineEditor;
