import type { PipelineSignal } from 'api/collectors';
import { AppLink } from 'lib/router/AppLink';

import { pipelineLink } from '../../links';
import type { FlowBand } from '../../overview/flow';
import { formatCount } from '../../utils';

import shared from '../../Collectors.module.scss';
import styles from './OverviewTab.module.scss';

interface FlowLabelsProps {
	signal: PipelineSignal;
	bands: FlowBand[];
	height: number;
}

function FlowLabels({ signal, bands, height }: FlowLabelsProps): JSX.Element {
	return (
		// oxlint-disable-next-line react/forbid-dom-props -- as tall as the chart
		<div className={styles.labels} style={{ height }}>
			{bands.map(({ name, count, kind, pipelineId, labelY }) => {
				const text = kind === 'dropped' ? `Dropped by ${name}` : name;
				return (
					// oxlint-disable-next-line react/forbid-dom-props -- beside its band
					<div key={text} className={styles.label} style={{ top: labelY }}>
						<span className={styles.labelName} title={text}>
							{pipelineId ? (
								<AppLink
									to={pipelineLink(signal, pipelineId)}
									className={shared.quietLink}
								>
									{text}
								</AppLink>
							) : (
								text
							)}
						</span>
						<span className={styles.labelCount}>{formatCount(count)}</span>
					</div>
				);
			})}
		</div>
	);
}

export default FlowLabels;
