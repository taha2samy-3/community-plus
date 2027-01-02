import {
	useMutation,
	UseMutationResult,
	useQuery,
	useQueryClient,
	UseQueryResult,
} from 'react-query';
import {
	CollectorBundle,
	CollectorCluster,
	CollectorConfigVersion,
	CollectorPipeline,
	CollectorSecret,
	CollectorSource,
	ClusterChanges,
	CollectorTelemetry,
	getCluster,
	getClusterChanges,
	checkRestorePreflight,
	getSourceStatus,
	getTelemetry,
	listBundles,
	listClusters,
	listClusterVersions,
	listPipelines,
	listSecrets,
	listSources,
	PipelineSignal,
	RestorePreflightResponse,
	SourceStatusResponse,
	SourceStatusWindow,
} from 'api/collectors';

import { CLUSTERS_REFRESH_MS, SOURCE_STATUS_REFRESH_MS } from '../constants';

const ROOT_KEY = 'collectors';

export function useClusters(): UseQueryResult<CollectorCluster[]> {
	return useQuery([ROOT_KEY, 'clusters'], listClusters, {
		refetchInterval: CLUSTERS_REFRESH_MS,
	});
}

export function useCluster(id: string): UseQueryResult<CollectorCluster> {
	return useQuery([ROOT_KEY, 'clusters', id], () => getCluster(id), {
		refetchInterval: CLUSTERS_REFRESH_MS,
	});
}

export function useClusterVersions(
	id: string,
): UseQueryResult<CollectorConfigVersion[]> {
	return useQuery(
		[ROOT_KEY, 'clusters', id, 'versions'],
		() => listClusterVersions(id),
		{ refetchInterval: CLUSTERS_REFRESH_MS },
	);
}

export function usePipelines(
	signal: PipelineSignal,
): UseQueryResult<CollectorPipeline[]> {
	return useQuery([ROOT_KEY, 'pipelines', signal], () => listPipelines(signal), {
		refetchInterval: CLUSTERS_REFRESH_MS,
	});
}

export function useBundles(
	signal?: PipelineSignal,
): UseQueryResult<CollectorBundle[]> {
	return useQuery([ROOT_KEY, 'bundles', signal ?? 'all'], () =>
		listBundles(signal),
	);
}

export function useSources(): UseQueryResult<CollectorSource[]> {
	return useQuery([ROOT_KEY, 'sources'], listSources);
}

export function useSecrets(
	enabled: boolean,
): UseQueryResult<CollectorSecret[]> {
	return useQuery([ROOT_KEY, 'secrets'], listSecrets, { enabled });
}

export function useSourceStatus(
	id: string,
	window: SourceStatusWindow,
	cluster: string | undefined,
	enabled: boolean,
): UseQueryResult<SourceStatusResponse> {
	return useQuery(
		[ROOT_KEY, 'status', id, window, cluster],
		() => getSourceStatus(id, window, cluster),
		{ enabled, refetchInterval: SOURCE_STATUS_REFRESH_MS },
	);
}

export function useTelemetry(
	window: SourceStatusWindow,
	scope: { cluster?: string; collector?: string } = {},
	enabled = true,
): UseQueryResult<CollectorTelemetry> {
	return useQuery(
		[ROOT_KEY, 'telemetry', window, scope.cluster, scope.collector],
		() => getTelemetry(window, scope),
		{
			enabled,
			keepPreviousData: true,
			refetchInterval: SOURCE_STATUS_REFRESH_MS,
		},
	);
}

export function useClusterChanges(
	id: string,
	version?: number,
): UseQueryResult<ClusterChanges> {
	return useQuery([ROOT_KEY, 'clusters', id, 'changes', version], () =>
		getClusterChanges(id, version),
	);
}

export function useRestorePreflight(
	clusterId: string,
	version: number | undefined,
): UseQueryResult<RestorePreflightResponse> {
	return useQuery(
		[ROOT_KEY, 'clusters', clusterId, 'versions', version, 'preflight'],
		() => checkRestorePreflight(clusterId, version as number),
		{ enabled: Boolean(version && version > 0) },
	);
}

/** Runs a change, then reloads everything it can affect. */
export function useCollectorMutation<TArgs, TResult>(
	mutation: (args: TArgs) => Promise<TResult>,
): UseMutationResult<TResult, unknown, TArgs> {
	const queryClient = useQueryClient();
	return useMutation(mutation, {
		onSettled: () => queryClient.invalidateQueries([ROOT_KEY]),
	});
}
