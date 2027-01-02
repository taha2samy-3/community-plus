import { Button } from '@signozhq/ui/button';
import { Dialog } from '@signozhq/ui/dialog';
import type { PipelineSignal, PipelineStep } from 'api/collectors';

import { definitionOf, summarizeStep } from '../../pipelines/steps';
import type { PipelineTemplate } from '../../pipelines/types';
import Text from '../Text';

import styles from './PipelineEditor.module.scss';

const OTEL_COMPONENT: Record<PipelineStep['type'], string> = {
	parse: 'transform',
	severity: 'transform',
	severity_filter: 'filter',
	time: 'transform',
	trace: 'transform',
	set: 'transform',
	map: 'transform',
	rename: 'transform',
	remove: 'transform',
	delete_empty: 'transform',
	mask: 'transform',
	dedup: 'log_dedup',
	drop: 'filter',
	keep: 'filter',
	sample: 'tail_sampling',
	rename_metric: 'metricstransform',
	cumulative_to_delta: 'cumulative_to_delta',
	logs_to_metrics: 'count',
};

interface BlueprintPreviewDialogProps {
	signal: PipelineSignal;
	template: PipelineTemplate;
	onUse: () => void;
	onClose: () => void;
}

function BlueprintPreviewDialog({
	signal,
	template,
	onUse,
	onClose,
}: BlueprintPreviewDialogProps): JSX.Element {
	return (
		<Dialog
			open
			title={template.name}
			width="base"
			onClose={onClose}
			testId="blueprint-preview-dialog"
			footerSuffix={
				<>
					<Button variant="outlined" color="secondary" size="sm" onClick={onClose}>
						Cancel
					</Button>
					<Button
						variant="solid"
						color="primary"
						size="sm"
						onClick={(): void => {
							onUse();
							onClose();
						}}
						testId="blueprint-preview-use"
					>
						Use blueprint
					</Button>
				</>
			}
		>
			<div className={styles.bpPreviewBody}>
				<Text>{template.description}</Text>
				<ol className={styles.bpPreviewList}>
					{template.steps.map((step, index) => (
						// Steps in a static blueprint have no stable IDs and never reorder.
						// oxlint-disable-next-line react/no-array-index-key -- static list
						<li key={index} className={styles.bpPreviewStep}>
							<span className={styles.bpStepNum}>{index + 1}</span>
							<span className={styles.bpStepMain}>
								<Text strong color="main">
									{definitionOf(signal, step)?.label ?? step.type}
								</Text>
								<Text>{summarizeStep(step)}</Text>
							</span>
							<code className={styles.bpOtel}>{OTEL_COMPONENT[step.type]}</code>
						</li>
					))}
				</ol>
			</div>
		</Dialog>
	);
}

export default BlueprintPreviewDialog;
