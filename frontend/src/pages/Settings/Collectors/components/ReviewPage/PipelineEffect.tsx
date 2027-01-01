import type {
	PipelineSignal,
	PipelineSpec,
	PreviewRequest,
	PreviewResponse,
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
	const old = usePipelinePreview(signal, request(before ?? NOTHING), {
		enabled: pipelines !== undefined && before !== undefined,
	});
	const next = usePipelinePreview(signal, request(after ?? NOTHING), {
		enabled: pipelines !== undefined && after !== undefined,
	});

	const error = next.error ?? old.error;
	if (error) {
		return <Text testId="no-pipeline-effect">{`No estimate: ${error}`}</Text>;
	}
	if ((before && !old.result) || (after && !next.result)) {
		return <Text>Checking the last hour…</Text>;
	}
	// With another filter, each side gets other data, so both count what is left of everything.
	const hasOtherFilter =
		before && after && (before.filter ?? '') !== (after.filter ?? '');
	const arrived = hasOtherFilter
		? Math.max(old.result?.total ?? 0, next.result?.total ?? 0)
		: (next.result ?? old.result)?.arrived;
	if (!arrived) {
		return (
			<Text>{`No ${UNITS[signal]} of the last hour match the filter, so there is no estimate.`}</Text>
		);
	}
	const leftOf = (result: PreviewResponse | undefined): number => {
		const last = result?.steps[result.steps.length - 1];
		return result && last ? arrived - (result.arrived - last.left) : arrived;
	};
	const stored = leftOf(before && old.result);
	const storedNext = leftOf(after && next.result);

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
