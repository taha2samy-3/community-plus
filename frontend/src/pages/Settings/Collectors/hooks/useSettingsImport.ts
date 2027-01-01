import { useState } from 'react';
import { useQuery } from 'react-query';
import {
	importSettings,
	ImportSettingsInput,
	ImportSettingsResult,
} from 'api/collectors';

import type { UseSettingsImportReturn } from '../types';
import { getErrorMessage } from '../utils';
import { useCollectorMutation } from './useCollectors';

/** Shows what a file would change, and again after each choice, before it is saved. */
export function useSettingsImport(
	onSaved: (result: ImportSettingsResult) => void,
): UseSettingsImportReturn {
	const [text, setText] = useState('');
	const [yaml, setYaml] = useState('');
	const [clusters, setClusters] = useState<Record<string, string>>({});
	const [secretValues, setSecretValues] = useState<Record<string, string>>({});
	const preview = useQuery(
		['collector-settings-import', yaml, clusters],
		() => importSettings({ yaml, clusters, dryRun: true }),
		{ enabled: yaml !== '', retry: false, cacheTime: 0, keepPreviousData: true },
	);
	const { mutate, error, isLoading, reset } = useCollectorMutation(
		(input: ImportSettingsInput) => importSettings(input),
	);

	const result = yaml === '' || preview.isError ? undefined : preview.data;
	const cluster = result?.missingClusters.find(
		({ name, canCreate }) => !canCreate && !clusters[name],
	);
	const secret = result?.missingSecrets.find((name) => !secretValues[name]);

	let missing: string | null = null;
	if (!result || preview.isFetching) {
		missing = 'Wait for the preview';
	} else if (cluster) {
		missing = `Choose a cluster instead of ${cluster.name}`;
	} else if (secret) {
		missing = `Enter the value of ${secret}`;
	} else if (result.changes.every(({ action }) => action === 'same')) {
		missing = 'Everything in the file is already here';
	}

	const failure = error ?? (yaml === '' ? null : preview.error);

	return {
		result,
		clusters,
		secretValues,
		text,
		setText,
		isPreviewing: preview.isFetching,
		isOutdated: preview.isPreviousData,
		isSaving: isLoading,
		missing,
		error: failure
			? getErrorMessage(failure, 'The file could not be imported.')
			: null,
		load: (next): void => {
			reset();
			setClusters({});
			setSecretValues({});
			setText(next);
			setYaml(next);
			if (next !== '' && next === yaml) {
				void preview.refetch();
			}
		},
		chooseCluster: (name, instead): void => {
			reset();
			setClusters((prev) => ({ ...prev, [name]: instead }));
		},
		setSecretValue: (name, value): void =>
			setSecretValues((prev) => ({ ...prev, [name]: value })),
		save: (): void =>
			mutate(
				{
					yaml,
					clusters,
					secretValues,
					revision: result?.revision,
					dryRun: false,
				},
				{
					onSuccess: onSaved,
					onError: (): void => void preview.refetch(),
				},
			),
	};
}
