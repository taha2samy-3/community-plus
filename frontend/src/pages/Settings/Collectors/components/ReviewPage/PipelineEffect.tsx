import type {
	PipelineSignal,
	PipelineSpec,
	PreviewRequest,
	VersionChange,
} from 'api/collectors';

import { usePipelines } from '../../hooks/useCollectors';
import { usePipelinePreview } from '../../hooks/usePipelinePreview';
import { UNITS } from '../../pipelines/constants';
import { formatCount } from '../../utils';
import Text from '../Text';

const NOTHING: PipelineSpec = { steps: [] };

interface PipelineEffectProps {
	change: VersionChange;
	signal: PipelineSignal;
	clusterId: string;
}

/** How much of the last hour is stored with the old steps, and how much with the new. */
function PipelineEffect({
	change: { name, before, after },
	signal,
	clusterId,
}: PipelineEffectProps): JSX.Element {
	const { data: pipelines } = usePipelines(signal);
	const request = (spec: PipelineSpec): PreviewRequest => ({
		...spec,
		pipeline: {
			id: pipelines?.find((pipeline) => pipeline.name === name)?.id,
			name,
		},
		window: '1h',
		limit: 1,
		clusterIds: [clusterId],
	});
	const old = usePipelinePreview(
		signal,
		request(before ?? NOTHING),
		pipelines !== undefined && before !== undefined,
	);
	const next = usePipelinePreview(
		signal,
		request(after ?? NOTHING),
		pipelines !== undefined && after !== undefined,
	);

	const arrived = next.result?.arrived ?? old.result?.arrived;
	if (arrived === undefined) {
		const error = next.error ?? old.error;
		return (
			<Text>{error ? `No estimate: ${error}` : 'Checking the last hour…'}</Text>
		);
	}
	if (arrived === 0) {
		return (
			<Text>{`No ${UNITS[signal]} of the last hour match the filter, so there is no estimate.`}</Text>
		);
	}
	const leftOf = (result: typeof next.result): number =>
		result?.steps[result.steps.length - 1]?.left ?? arrived;
	const stored = before ? leftOf(old.result) : arrived;
	const storedNext = after ? leftOf(next.result) : arrived;

	const kept = formatCount(storedNext);
	const result =
		stored === storedNext
			? `${kept} are stored, as before.`
			: `${kept} would be stored. Before, it was ${formatCount(stored)}.`;

	return (
		<Text testId="pipeline-effect">
			{`Of ${formatCount(arrived)} ${UNITS[signal]} in the last hour, ${result}`}
		</Text>
	);
}

export default PipelineEffect;
