import type { ClusterRollout } from 'api/collectors';

/** The server tells how many are done, and not which, so they fill up from the left. */
export function stateOfSquare(
	place: number,
	rollout: ClusterRollout | undefined,
): 'applied' | 'failed' | 'waiting' | 'idle' {
	if (!rollout) {
		return 'idle';
	}
	if (place < rollout.applied) {
		return 'applied';
	}
	if (place < rollout.applied + rollout.failed) {
		return 'failed';
	}
	return rollout.stopped ? 'idle' : 'waiting';
}

export function describeRollout({
	total,
	applied,
	failed,
	stopped,
}: ClusterRollout): string {
	const done = `${applied} of ${total} collectors run them`;
	if (stopped) {
		return `${done}. ${failed} could not start with them and went back to the last good ones, so the others did not get them.`;
	}
	return failed > 0 ? `${done}, ${failed} failed.` : `${done}.`;
}
