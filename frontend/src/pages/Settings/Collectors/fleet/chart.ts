import type { UsagePoint } from 'api/collectors';

/** The line of a small chart, from 0 at the bottom to a bit above the largest value. */
export function linePath(
	points: UsagePoint[],
	width: number,
	height: number,
): string {
	if (points.length < 2) {
		return '';
	}
	const largest = Math.max(...points.map(({ value }) => value)) * 1.1 || 1;
	const start = Date.parse(points[0].at);
	const length = Date.parse(points[points.length - 1].at) - start || 1;
	return points
		.map(({ at, value }, index) => {
			const x = ((Date.parse(at) - start) / length) * width;
			const y = height - (value / largest) * height;
			return `${index === 0 ? 'M' : 'L'}${x.toFixed(1)} ${y.toFixed(1)}`;
		})
		.join('');
}
