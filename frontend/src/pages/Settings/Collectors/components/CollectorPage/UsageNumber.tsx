import type { UsagePoint } from 'api/collectors';

import { linePath } from '../../fleet/chart';
import Text from '../Text';

import styles from './CollectorPage.module.scss';

const WIDTH = 320;
const HEIGHT = 56;

interface UsageNumberProps {
	title: string;
	value: string;
	points?: UsagePoint[];
}

function UsageNumber({ title, value, points }: UsageNumberProps): JSX.Element {
	const line = linePath(points ?? [], WIDTH, HEIGHT);
	return (
		<div className={styles.number}>
			<span className={styles.numberHead}>
				<Text>{title}</Text>
				<Text strong color="main">
					{value}
				</Text>
			</span>
			{line && (
				<svg
					className={styles.chart}
					viewBox={`0 0 ${WIDTH} ${HEIGHT}`}
					preserveAspectRatio="none"
					aria-hidden
				>
					<path className={styles.line} d={line} />
				</svg>
			)}
		</div>
	);
}

export default UsageNumber;
