import type {
	CollectorPipeline,
	CollectorTelemetry,
	PipelineSignal,
} from 'api/collectors';

const HEIGHT = 112;
const GAP = 8;
/** Enough for a line of text beside a thin band. */
const MIN_SLOT = 22;
const MIN_BAND = 2;
const MAX_BANDS = 5;

export interface FlowPart {
	name: string;
	count: number;
	/** Where a click on the name goes. */
	pipelineId?: string;
	kind: 'source' | 'stored' | 'dropped' | 'failed';
}

/** A band from `y` at the edge to `trunkY` in the middle, where all bands touch. */
export interface FlowBand extends FlowPart {
	y: number;
	height: number;
	trunkY: number;
	trunkHeight: number;
	/** The middle of its text. */
	labelY: number;
}

export interface FlowLayout {
	height: number;
	left: FlowBand[];
	right: FlowBand[];
}

function joinSmall(parts: FlowPart[], what: string): FlowPart[] {
	const sorted = [...parts].sort((a, b) => b.count - a.count);
	if (sorted.length <= MAX_BANDS) {
		return sorted;
	}
	const rest = sorted.slice(MAX_BANDS - 1);
	return [
		...sorted.slice(0, MAX_BANDS - 1),
		{
			name: `${rest.length} more ${what}`,
			count: rest.reduce((sum, { count }) => sum + count, 0),
			kind: rest[0].kind,
		},
	];
}

/** What came in and what became of it, for one signal. */
export function flowParts(
	signal: PipelineSignal,
	telemetry: CollectorTelemetry,
	pipelines: CollectorPipeline[],
): { sources: FlowPart[]; results: FlowPart[] } {
	const sources = telemetry.sources
		.filter((item) => item.signal === signal && item.received > 0)
		.map(({ name, received }): FlowPart => ({
			name,
			count: received,
			kind: 'source',
		}));
	const volume = telemetry.signals.find((item) => item.signal === signal);
	const dropped = pipelines
		.filter((pipeline) => pipeline.signal === signal)
		.map(({ id, name }): FlowPart => ({
			name,
			count: telemetry.pipelines.find((item) => item.id === id)?.dropped ?? 0,
			pipelineId: id,
			kind: 'dropped',
		}))
		.filter(({ count }) => count > 0);
	const results: FlowPart[] = [
		{ name: 'Stored in SigNoz', count: volume?.sent ?? 0, kind: 'stored' },
		...joinSmall(dropped, 'pipelines'),
	];
	if (volume && volume.failed > 0) {
		results.push({
			name: 'Could not be sent',
			count: volume.failed,
			kind: 'failed',
		});
	}
	return { sources: joinSmall(sources, 'sources'), results };
}

function toBands(parts: FlowPart[]): { bands: FlowBand[]; height: number } {
	const total = parts.reduce((sum, { count }) => sum + count, 0);
	let y = 0;
	let trunkY = 0;
	const bands = parts.map((part): FlowBand => {
		const height = Math.max(MIN_BAND, (part.count / total) * HEIGHT);
		const slot = Math.max(MIN_SLOT, height);
		const band = {
			...part,
			y: y + (slot - height) / 2,
			height,
			trunkY,
			trunkHeight: (part.count / total) * HEIGHT,
			labelY: y + slot / 2,
		};
		y += slot + GAP;
		trunkY += band.trunkHeight;
		return band;
	});
	return { bands, height: Math.max(0, y - GAP) };
}

/** Each side fills the same height, so a band is as thick as its share of the records. */
export function layoutFlow(
	sources: FlowPart[],
	results: FlowPart[],
): FlowLayout {
	const left = toBands(sources);
	const right = toBands(results);
	const height = Math.max(HEIGHT, left.height, right.height);
	const trunk = (height - HEIGHT) / 2;
	const center = (side: typeof left): FlowBand[] => {
		const top = (height - side.height) / 2;
		return side.bands.map((band) => ({
			...band,
			y: band.y + top,
			labelY: band.labelY + top,
			trunkY: band.trunkY + trunk,
		}));
	};
	return { height, left: center(left), right: center(right) };
}

/** The shape between two vertical edges. */
export function bandPath(
	fromX: number,
	from: { y: number; height: number },
	toX: number,
	to: { y: number; height: number },
): string {
	const middle = (fromX + toX) / 2;
	return [
		`M${fromX} ${from.y}`,
		`C${middle} ${from.y} ${middle} ${to.y} ${toX} ${to.y}`,
		`V${to.y + to.height}`,
		`C${middle} ${to.y + to.height} ${middle} ${from.y + from.height} ${fromX} ${from.y + from.height}`,
		'Z',
	].join('');
}
