import {
	type CollectorSource,
	listSources,
	updateSource,
	type UpdateSourceInput,
} from 'api/collectors';

/** An update replaces the whole source, so it starts from the saved one and not from a loaded copy. */
export async function changeSource(
	id: string,
	patch: (saved: CollectorSource) => Partial<UpdateSourceInput>,
): Promise<CollectorSource> {
	const saved = (await listSources()).find((source) => source.id === id);
	if (!saved) {
		throw new Error('This source was deleted.');
	}
	const { name, enabled, spec, clusterIds, clusterOverrides } = saved;
	return updateSource(id, {
		name,
		enabled,
		spec,
		clusterIds,
		clusterOverrides,
		...patch(saved),
	});
}
