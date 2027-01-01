import type { CollectorPipeline, CollectorTelemetry } from 'api/collectors';
import { AppLink } from 'lib/router/AppLink';

import { pipelineLink } from '../../links';
import { SIGNAL_TITLES } from '../../pipelines/constants';
import { formatCount } from '../../utils';
import PipelineClusters from '../PipelinesTab/PipelineClusters';
import Text from '../Text';

import styles from '../../Collectors.module.scss';

interface OverviewPipelinesProps {
	pipelines: CollectorPipeline[];
	telemetry: CollectorTelemetry | undefined;
}

function OverviewPipelines({
	pipelines,
	telemetry,
}: OverviewPipelinesProps): JSX.Element {
	return (
		<div className={styles.tableWrap}>
			<table className={styles.table} data-testid="overview-pipelines">
				<thead>
					<tr>
						<th>Pipeline</th>
						<th>Data</th>
						<th>Filter</th>
						<th className={styles.end}>Steps</th>
						<th className={styles.end}>Dropped</th>
						<th>Clusters</th>
					</tr>
				</thead>
				<tbody>
					{pipelines.map((pipeline) => {
						const { id, name, signal, filter, steps } = pipeline;
						const dropped = telemetry?.pipelines.find(
							(item) => item.id === id,
						)?.dropped;
						return (
							<tr key={id}>
								<td>
									<AppLink
										to={pipelineLink(signal, id)}
										className={styles.quietLink}
										data-testid={`overview-open-${name}`}
									>
										{name}
									</AppLink>
								</td>
								<td>{SIGNAL_TITLES[signal]}</td>
								<td className={styles.code}>{filter || <Text>Everything</Text>}</td>
								<td className={styles.numericEnd}>{steps.length}</td>
								<td className={styles.numericEnd}>
									{dropped === undefined ? '-' : formatCount(dropped)}
								</td>
								<td>
									<PipelineClusters pipeline={pipeline} />
								</td>
							</tr>
						);
					})}
				</tbody>
			</table>
		</div>
	);
}

export default OverviewPipelines;
