import { useState } from 'react';
import { useQuery } from 'react-query';
import {
	CollectorCluster,
	convertLogPipelines,
	importSettings,
	ImportSettingsInput,
	MovablePipeline,
} from 'api/collectors';
import getPipelines from 'api/pipeline/get';

import { getErrorMessage } from '../utils';
import { useCollectorMutation } from './useCollectors';

interface ClusterChoice {
	allClusters: boolean;
	clusterIds: string[];
}

export interface UseMovePipelinesReturn extends ClusterChoice {
	pipelines: MovablePipeline[] | undefined;
	/** Places in `pipelines`. */
	chosen: number[];
	toggle: (index: number) => void;
	changeClusters: (patch: Partial<ClusterChoice>) => void;
	isLoading: boolean;
	isSaving: boolean;
	missing: string | null;
	error: string | null;
	save: () => void;
}

async function loadMovable(): Promise<MovablePipeline[]> {
	const response = await getPipelines({ version: 'latest' });
	if (!response.payload) {
		throw new Error(response.error ?? 'The pipelines could not be loaded.');
	}
	const { pipelines } = response.payload;
	return pipelines?.length ? convertLogPipelines(pipelines) : [];
}

/** Copies the log pipelines of SigNoz to the collectors. All are saved, or none. */
export function useMovePipelines(
	clusters: CollectorCluster[],
	onSaved: () => void,
): UseMovePipelinesReturn {
	const [changed, setChanged] = useState<number[]>([]);
	const [where, setWhere] = useState<ClusterChoice>({
		allClusters: true,
		clusterIds: [],
	});
	const { data, error, isLoading } = useQuery(
		['collectors', 'movable-pipelines'],
		loadMovable,
		{ cacheTime: 0, retry: false },
	);
	const saving = useCollectorMutation((input: ImportSettingsInput) =>
		importSettings(input),
	);

	// Complete ones are chosen until the user changes that.
	const chosen = (data ?? []).flatMap(({ steps, problems }, index) => {
		const isSuggested = steps.length > 0 && problems.length === 0;
		return isSuggested !== changed.includes(index) ? [index] : [];
	});

	let missing: string | null = null;
	if (!data) {
		missing = 'Wait for the pipelines';
	} else if (chosen.length === 0) {
		missing = 'Choose a pipeline';
	} else if (!where.allClusters && where.clusterIds.length === 0) {
		missing = 'Choose a cluster';
	}

	const failure = saving.error ?? error;

	return {
		...where,
		pipelines: data,
		chosen,
		toggle: (index): void =>
			setChanged((current) =>
				current.includes(index)
					? current.filter((item) => item !== index)
					: [...current, index],
			),
		changeClusters: (patch): void =>
			setWhere((current) => ({ ...current, ...patch })),
		isLoading,
		isSaving: saving.isLoading,
		missing,
		error: failure
			? getErrorMessage(failure, 'The pipelines could not be moved.')
			: null,
		save: (): void => {
			const pipelines = (data ?? [])
				.filter((_, index) => chosen.includes(index))
				.map(({ name, description, enabled, filter, steps }) => ({
					signal: 'logs',
					name,
					description,
					enabled,
					filter,
					steps,
					allClusters: where.allClusters,
					clusters: where.allClusters
						? undefined
						: clusters
								.filter(({ id }) => where.clusterIds.includes(id))
								.map(({ name: cluster }) => cluster),
				}));
			// JSON is YAML too.
			saving.mutate(
				{ yaml: JSON.stringify({ version: 1, pipelines }), dryRun: false },
				{ onSuccess: onSaved },
			);
		},
	};
}
