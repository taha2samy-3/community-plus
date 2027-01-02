import { useState } from 'react';
import {
	createSource,
	previewSource,
	SourceClusterOverride,
} from 'api/collectors';

import type {
	SourceFormValues,
	UseSourceFormArgs,
	UseSourceFormReturn,
} from '../types';
import { changeSource } from '../sources/change';
import {
	freeName,
	resetSourceValuesForKind,
	toSourceFormValues,
	toSourceSpec,
} from '../sources/form';
import { getErrorMessage } from '../utils';
import { useCollectorMutation } from './useCollectors';

export function useSourceForm({
	source,
	duplicateFrom,
	takenNames = [],
	clusters,
	onSaved,
}: UseSourceFormArgs): UseSourceFormReturn {
	const [values, setValues] = useState(() => {
		const defaultClusters = clusters.length === 1 ? [clusters[0].id] : [];
		if (source) {
			return toSourceFormValues(source, defaultClusters);
		}
		if (duplicateFrom) {
			const cloned = toSourceFormValues(duplicateFrom, defaultClusters);
			return {
				...cloned,
				name: freeName(duplicateFrom.kind, takenNames),
			};
		}
		return toSourceFormValues(null, defaultClusters);
	});
	const [error, setError] = useState<string | null>(null);
	const [previewYaml, setPreviewYaml] = useState('');
	const [isPreviewing, setIsPreviewing] = useState(false);
	const { mutateAsync: persist, isLoading: isSaving } = useCollectorMutation(
		(form: SourceFormValues) => {
			const cleanOverrides: Record<string, SourceClusterOverride> = {};
			for (const cid of form.clusterIds) {
				const ov = form.clusterOverrides[cid];
				if (!ov) {
					continue;
				}
				const hasFields =
					Boolean(ov.paused) ||
					Boolean(ov.scrapeInterval?.trim()) ||
					Boolean(ov.scrapeTimeout?.trim()) ||
					(ov.targets && ov.targets.length > 0) ||
					(ov.labels && Object.keys(ov.labels).length > 0);
				if (hasFields) {
					cleanOverrides[cid] = ov;
				}
			}
			const hadOverrides =
				Boolean(source?.clusterOverrides) &&
				Object.keys(source?.clusterOverrides ?? {}).length > 0;
			const hasOverrides = Object.keys(cleanOverrides).length > 0;
			const input = {
				name: form.name,
				spec: toSourceSpec(form, source?.spec),
				clusterIds: form.clusterIds,
				...(hasOverrides || hadOverrides
					? { clusterOverrides: cleanOverrides }
					: {}),
			};
			return source
				? changeSource(source.id, () => input)
				: createSource({ ...input, kind: form.kind });
		},
	);

	const change = (patch: Partial<SourceFormValues>): void => {
		setValues((prev) => {
			if (!source && patch.kind && patch.kind !== prev.kind) {
				return {
					...resetSourceValuesForKind(prev, patch.kind),
					...patch,
					scrapeInterval:
						patch.scrapeInterval ??
						resetSourceValuesForKind(prev, patch.kind).scrapeInterval,
				};
			}
			return { ...prev, ...patch };
		});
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
