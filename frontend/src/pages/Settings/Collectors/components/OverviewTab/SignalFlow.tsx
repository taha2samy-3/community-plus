import type {
	CollectorPipeline,
	CollectorTelemetry,
	PipelineSignal,
} from 'api/collectors';

import { bandPath, flowParts, layoutFlow } from '../../overview/flow';
import { SIGNAL_TITLES, UNITS } from '../../pipelines/constants';
import Text from '../Text';
import FlowLabels from './FlowLabels';

import styles from './OverviewTab.module.scss';

/** The chart stretches to its column, so these are shares and not pixels. */
const WIDTH = 100;
const TRUNK_START = 42;
const TRUNK_END = 58;

interface SignalFlowProps {
	signal: PipelineSignal;
	telemetry: CollectorTelemetry;
	pipelines: CollectorPipeline[];
}

/** From the sources to what is stored and what each pipeline drops. */
function SignalFlow({
	signal,
	telemetry,
	pipelines,
}: SignalFlowProps): JSX.Element {
	const { sources, results } = flowParts(signal, telemetry, pipelines);
	const title = (
		<span className={styles.title}>
			<Text strong color="main">
				{SIGNAL_TITLES[signal]}
			</Text>
		</span>
	);
	const isEmpty =
		sources.length === 0 || results.every(({ count }) => count === 0);
	if (isEmpty) {
		return (
			<div className={styles.signal} data-testid={`flow-${signal}`}>
				{title}
				<span className={styles.nothing}>
					<Text>{`No ${UNITS[signal]} went through the collectors in this time.`}</Text>
				</span>
			</div>
		);
	}

	const { height, left, right } = layoutFlow(sources, results);
	return (
		<div className={styles.signal} data-testid={`flow-${signal}`}>
			{title}
			<FlowLabels signal={signal} bands={left} height={height} />
			<svg
				className={styles.chart}
				height={height}
				viewBox={`0 0 ${WIDTH} ${height}`}
				preserveAspectRatio="none"
				aria-hidden
			>
				{left.map((band) => (
					<path
						key={band.name}
						className={styles.source}
						d={bandPath(0, band, TRUNK_START, {
							y: band.trunkY,
							height: band.trunkHeight,
						})}
					/>
				))}
				<path
					className={styles.source}
					d={bandPath(
						TRUNK_START,
						{
							y: left[0].trunkY,
							height: left.reduce((sum, band) => sum + band.trunkHeight, 0),
						},
						TRUNK_END,
						{
							y: right[0].trunkY,
							height: right.reduce((sum, band) => sum + band.trunkHeight, 0),
						},
					)}
				/>
				{right.map((band) => (
					<path
						key={`${band.kind} ${band.name}`}
						className={styles.result}
						data-kind={band.kind}
						d={bandPath(
							TRUNK_END,
							{ y: band.trunkY, height: band.trunkHeight },
							WIDTH,
							band,
						)}
					/>
				))}
			</svg>
			<FlowLabels signal={signal} bands={right} height={height} />
		</div>
	);
}

export default SignalFlow;
