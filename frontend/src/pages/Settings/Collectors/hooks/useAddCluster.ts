import {
	applyClusterConfig,
	CollectorClusterWithToken,
	CollectorSource,
	createCluster,
	CreateClusterInput,
	createSource,
	SourceKind,
	updateSource,
} from 'api/collectors';

import { freeName } from '../sources/form';
import { sourceKindOf } from '../sources/kinds';
import { useCollectorMutation } from './useCollectors';

interface AddClusterArgs {
	input: CreateClusterInput;
	kinds: SourceKind[];
	/** The saved ones. One without an address can serve several clusters. */
	sources: CollectorSource[];
}

interface AddedCluster {
	cluster: CollectorClusterWithToken;
	/** What could not be added. The cluster stays, because its token is shown only once. */
	failed: string[];
}

async function addSource(
	kind: SourceKind,
	clusterId: string,
	sources: CollectorSource[],
): Promise<unknown> {
	const saved = sources.find((source) => source.kind === kind && source.enabled);
	if (saved) {
		return updateSource(saved.id, {
			name: saved.name,
			enabled: true,
			spec: saved.spec,
			clusterIds: [...saved.clusterIds, clusterId],
		});
	}
	return createSource({
		kind,
		name: freeName(
			kind,
			sources.map(({ name }) => name),
		),
		enabled: true,
		spec: {},
		clusterIds: [clusterId],
	});
}

async function addCluster({
	input,
	kinds,
	sources,
}: AddClusterArgs): Promise<AddedCluster> {
	const cluster = await createCluster(input);
	const added = await Promise.allSettled(
		kinds.map((kind) => addSource(kind, cluster.id, sources)),
	);
	const failed = kinds
		.filter((_, index) => added[index].status === 'rejected')
		.map((kind) => sourceKindOf(kind).label);
	try {
		await applyClusterConfig(cluster.id);
	} catch {
		failed.push('the first version of the settings');
	}
	return { cluster, failed };
}

/** Adds a cluster with what it reads, ready for its first collector. */
export function useAddCluster(): ReturnType<
	typeof useCollectorMutation<AddClusterArgs, AddedCluster>
> {
	return useCollectorMutation(addCluster);
}
