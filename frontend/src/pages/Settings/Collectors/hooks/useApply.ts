import { toast } from '@signozhq/ui/toast';
import { applyClusterConfig, CollectorCluster } from 'api/collectors';

import { getErrorMessage } from '../utils';
import { useCollectorMutation } from './useCollectors';

interface ApplyArgs {
	clusters: CollectorCluster[];
	revision?: string;
}

interface UseApplyReturn {
	/** The revision is the one of the review. */
	apply: (clusters: CollectorCluster[], revision?: string) => Promise<void>;
	isApplying: boolean;
}

/** Sends the saved settings to clusters, and tells what became of each. */
export function useApply(): UseApplyReturn {
	const { mutateAsync, isLoading } = useCollectorMutation(
		({ clusters, revision }: ApplyArgs) =>
			Promise.allSettled(
				clusters.map(({ id }) =>
					revision ? applyClusterConfig(id, revision) : applyClusterConfig(id),
				),
			),
	);

	return {
		isApplying: isLoading,
		apply: async (clusters, revision): Promise<void> => {
			const results = await mutateAsync({ clusters, revision });
			results.forEach((result, index) => {
				const { name } = clusters[index];
				if (result.status === 'rejected') {
					toast.danger(
						`${name}: ${getErrorMessage(result.reason, 'the changes could not be applied.')}`,
						{ action: { label: 'Dismiss' } },
					);
					return;
				}
				const { version, state } = result.value;
				toast.success(
					state === 'pending'
						? `Version ${version} is saved and waits for a collector of ${name}`
						: `Version ${version} is on its way to ${name}`,
				);
			});
		},
	};
}
