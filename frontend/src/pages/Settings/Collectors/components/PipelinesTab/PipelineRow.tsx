import { ArrowDown, ArrowUp, Pencil, Trash2 } from '@signozhq/icons';
import { Button } from '@signozhq/ui/button';
import { Switch } from '@signozhq/ui/switch';
import { toast } from '@signozhq/ui/toast';
import { CollectorPipeline, updatePipeline } from 'api/collectors';

import { METRIC_RULES, TRACE_RULES } from '../../constants';
import { useCollectorMutation } from '../../hooks/useCollectors';
import { getErrorMessage, summarizeRules } from '../../utils';
import Text from '../Text';
import PipelineClusters from './PipelineClusters';

import styles from '../../Collectors.module.scss';

interface PipelineRowProps {
	pipeline: CollectorPipeline;
	position: number;
	isLast: boolean;
	isAdmin: boolean;
	isMoving: boolean;
	onMove: (by: number) => void;
	onOpen: () => void;
	onDelete: () => void;
}

function PipelineRow({
	pipeline,
	position,
	isLast,
	isAdmin,
	isMoving,
	onMove,
	onOpen,
	onDelete,
}: PipelineRowProps): JSX.Element {
	const { name, description, enabled } = pipeline;
	const { mutate: setEnabled, isLoading } = useCollectorMutation(
		(next: boolean) =>
			updatePipeline(pipeline.id, {
				name,
				description,
				enabled: next,
				metricRules: pipeline.metricRules,
				traceRules: pipeline.traceRules,
				allClusters: pipeline.allClusters,
				clusterIds: pipeline.clusterIds,
			}),
	);
	const rules =
		pipeline.signal === 'metrics'
			? summarizeRules(pipeline.metricRules ?? [], METRIC_RULES)
			: summarizeRules(pipeline.traceRules ?? [], TRACE_RULES);

	return (
		<tr data-testid={`pipeline-${name}`}>
			<td className={styles.numeric}>{position}</td>
			<td>
				<div className={styles.lines}>
					<Text strong color="main">
						{name}
					</Text>
					{description && <Text>{description}</Text>}
				</div>
			</td>
			<td>
				<ol className={styles.ruleLines}>
					{rules.map((rule, index) => (
						// Two rules can be equal, and the list is never changed in place.
						// oxlint-disable-next-line react/no-array-index-key -- see above
						<li key={index}>{rule}</li>
					))}
				</ol>
			</td>
			<td>
				<PipelineClusters pipeline={pipeline} />
			</td>
			<td>
				<Switch
					color="primary"
					textPlacement="right"
					value={enabled}
					disabled={!isAdmin || isLoading}
					disabledTooltip={isAdmin ? 'Saving' : 'Only admins can change pipelines'}
					aria-label={`Run ${name}`}
					onChange={(next): void =>
						setEnabled(next, {
							onError: (err): void => {
								toast.danger(getErrorMessage(err, 'The change failed.'), {
									action: { label: 'Dismiss' },
								});
							},
						})
					}
					testId={`pipeline-enabled-${name}`}
				/>
			</td>
			<td className={styles.fit}>
				<div className={styles.actionsEnd}>
					{isAdmin && (
						<>
							<Button
								variant="ghost"
								color="secondary"
								size="sm"
								icon
								aria-label={`Move ${name} up`}
								disabled={position === 1 || isMoving}
								disabledTooltip={isMoving ? 'Saving the order' : 'Already the first'}
								onClick={(): void => onMove(-1)}
								testId={`pipeline-up-${name}`}
							>
								<ArrowUp size={14} />
							</Button>
							<Button
								variant="ghost"
								color="secondary"
								size="sm"
								icon
								aria-label={`Move ${name} down`}
								disabled={isLast || isMoving}
								disabledTooltip={isMoving ? 'Saving the order' : 'Already the last'}
								onClick={(): void => onMove(1)}
								testId={`pipeline-down-${name}`}
							>
								<ArrowDown size={14} />
							</Button>
						</>
					)}
					<Button
						variant="ghost"
						color="secondary"
						size="sm"
						prefix={isAdmin ? <Pencil size={14} /> : undefined}
						onClick={onOpen}
						testId={`pipeline-open-${name}`}
					>
						{isAdmin ? 'Edit' : 'View'}
					</Button>
					{isAdmin && (
						<Button
							variant="ghost"
							color="secondary"
							size="sm"
							icon
							aria-label={`Delete ${name}`}
							onClick={onDelete}
							testId={`pipeline-delete-${name}`}
						>
							<Trash2 size={14} />
						</Button>
					)}
				</div>
			</td>
		</tr>
	);
}

export default PipelineRow;
