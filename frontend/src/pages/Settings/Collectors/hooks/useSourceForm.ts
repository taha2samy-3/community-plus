import { useState } from 'react';
import { createSource, previewSource } from 'api/collectors';

import type {
	SourceFormValues,
	UseSourceFormArgs,
	UseSourceFormReturn,
} from '../types';
import { changeSource } from '../sources/change';
import { toSourceFormValues, toSourceSpec } from '../sources/form';
import { getErrorMessage } from '../utils';
import { useCollectorMutation } from './useCollectors';

export function useSourceForm({
	source,
	clusters,
	onSaved,
}: UseSourceFormArgs): UseSourceFormReturn {
	const [values, setValues] = useState(() =>
		toSourceFormValues(source, clusters.length === 1 ? [clusters[0].id] : []),
	);
	const [error, setError] = useState<string | null>(null);
	const [previewYaml, setPreviewYaml] = useState('');
	const [isPreviewing, setIsPreviewing] = useState(false);
	const { mutateAsync: persist, isLoading: isSaving } = useCollectorMutation(
		(form: SourceFormValues) => {
			const input = {
				name: form.name,
				spec: toSourceSpec(form, source?.spec),
				clusterIds: form.clusterIds,
			};
			return source
				? changeSource(source.id, () => input)
				: createSource({ ...input, kind: form.kind });
		},
	);

	const change = (patch: Partial<SourceFormValues>): void => {
		setValues((prev) => ({ ...prev, ...patch }));
		setPreviewYaml('');
	};

	const preview = async (): Promise<void> => {
		setError(null);
		setIsPreviewing(true);
		try {
			const result = await previewSource({
				kind: values.kind,
				name: values.name,
				spec: toSourceSpec(values, source?.spec),
			});
			setPreviewYaml(result.yaml);
			if (!result.valid) {
				setError(result.errors?.join(' ') ?? 'The source is not valid.');
			}
		} catch (err) {
			setError(getErrorMessage(err, 'The preview failed.'));
		} finally {
			setIsPreviewing(false);
		}
	};

	const save = async (): Promise<void> => {
		setError(null);
		try {
			await persist(values);
			onSaved();
		} catch (err) {
			setError(getErrorMessage(err, 'The source could not be saved.'));
		}
	};

	return {
		values,
		change,
		error,
		previewYaml,
		isSaving,
		isPreviewing,
		preview,
		save,
	};
}
