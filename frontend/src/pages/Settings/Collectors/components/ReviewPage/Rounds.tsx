import type { ClusterRollout } from 'api/collectors';

import { stateOfSquare } from '../../review/rounds';
import Text from '../Text';

import styles from './ReviewPage.module.scss';

const MAX_SQUARES = 60;

interface RoundsProps {
	rounds: number[];
	/** Undefined before the settings are applied. */
	rollout?: ClusterRollout;
}

/** Which collectors get the settings first, and how far they are. */
function Rounds({ rounds, rollout }: RoundsProps): JSX.Element {
	let before = 0;
	return (
		<div className={styles.rounds} data-testid="rounds">
			{rounds.map((count, index) => {
				const start = before;
				before += count;
				const collectors = count === 1 ? '1 collector' : `${count} collectors`;
				return (
					<div key={start} className={styles.round}>
						<Text color="main">
							{index === 0 ? `First ${collectors}` : `Then ${count} more`}
						</Text>
						<span className={styles.squares} aria-hidden>
							{Array.from({ length: Math.min(count, MAX_SQUARES) }, (_, place) => (
								<span
									key={start + place}
									className={styles.square}
									data-state={stateOfSquare(start + place, rollout)}
								/>
							))}
						</span>
					</div>
				);
			})}
		</div>
	);
}

export default Rounds;
