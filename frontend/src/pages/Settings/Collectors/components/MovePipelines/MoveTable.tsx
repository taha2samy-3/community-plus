import { Checkbox } from '@signozhq/ui/checkbox';
import type { CollectorPipeline, MovablePipeline } from 'api/collectors';

import StatusBadge from '../StatusBadge';
import Text from '../Text';

import styles from '../../Collectors.module.scss';

interface MoveTableProps {
	pipelines: MovablePipeline[];
	/** Places in `pipelines`, because two can have the same name. */
	chosen: number[];
	here: CollectorPipeline[];
	onToggle: (index: number) => void;
}

function MoveTable({
	pipelines,
	chosen,
	here,
	onToggle,
}: MoveTableProps): JSX.Element {
	return (
		<div className={styles.tableWrap}>
			<table className={styles.table} data-testid="move-table">
				<thead>
					<tr>
						<th>Pipeline</th>
						<th>Steps</th>
						<th>What is different</th>
					</tr>
				</thead>
				<tbody>
					{pipelines.map(({ name, enabled, steps, problems, notes }, index) => (
						// eslint-disable-next-line react/no-array-index-key
						<tr key={index} data-testid={`move-${index}`}>
							<td>
								<Checkbox
									color="primary"
									value={chosen.includes(index)}
									disabled={steps.length === 0}
									disabledTooltip="None of its steps can move"
									onChange={(): void => onToggle(index)}
									testId={`move-${index}-choose`}
								>
									{enabled ? name : `${name} (off)`}
								</Checkbox>
							</td>
							<td className={styles.fit}>{steps.length}</td>
							<td>
								<div className={styles.lines}>
									{problems.length > 0 && (
										<div>
											<StatusBadge
												status={{
													label: steps.length > 0 ? 'Not complete' : 'Cannot move',
													color: 'warning',
												}}
											/>
										</div>
									)}
									{[
										...problems,
										...notes,
										...(here.some((pipeline) => pipeline.name === name)
											? ['Replaces the pipeline with this name here.']
											: []),
									].map((text) => (
										<Text key={text}>{text}</Text>
									))}
								</div>
							</td>
						</tr>
					))}
				</tbody>
			</table>
		</div>
	);
}

export default MoveTable;
