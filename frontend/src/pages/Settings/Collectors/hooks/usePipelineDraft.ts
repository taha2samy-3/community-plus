import { useRef, useState } from 'react';
import { arrayMove } from '@dnd-kit/sortable';
import {
	CollectorPipeline,
	createPipeline,
	PipelineSignal,
	PipelineStep,
	updatePipeline,
	UpdatePipelineInput,
} from 'api/collectors';

import { cleanStep, missingIn } from '../pipelines/steps';
import type { StepDraft } from '../pipelines/types';
import type { PipelineFormValues } from '../types';
import { getErrorMessage } from '../utils';
import { useCollectorMutation } from './useCollectors';

interface UsePipelineDraftArgs {
	signal: PipelineSignal;
	pipeline: CollectorPipeline | null;
}

export interface UsePipelineDraftReturn {
	values: PipelineFormValues;
	change: (patch: Partial<PipelineFormValues>) => void;
	drafts: StepDraft[];
	/** The step whose form is open. */
	openId: number | null;
	open: (id: number | null) => void;
	/** Adds steps at a place, or at the end, and opens the last one. */
	add: (steps: PipelineStep[], at?: number) => void;
	changeStep: (id: number, patch: Partial<PipelineStep>) => void;
	remove: (id: number) => void;
	move: (from: number, to: number) => void;
	/** Why it cannot be saved yet. */
	missing: string | null;
	isChanged: boolean;
	error: string | null;
	isSaving: boolean;
	/** Tells if it worked. */
	save: () => Promise<boolean>;
}

function toValues(pipeline: CollectorPipeline | null): PipelineFormValues {
	return {
		name: pipeline?.name ?? '',
		description: pipeline?.description ?? '',
		filter: pipeline?.filter ?? '',
		allClusters: pipeline?.allClusters ?? true,
		clusterIds: pipeline?.clusterIds ?? [],
		labelSelector: pipeline?.labelSelector ? { ...pipeline.labelSelector } : {},
	};
}

function cleanLabelSelector(
	raw: Record<string, string>,
): Record<string, string> {
	const out: Record<string, string> = {};
	for (const [k, v] of Object.entries(raw)) {
		const key = k.trim();
		const val = v.trim();
		if (key && val) {
			out[key] = val;
		}
	}
	return out;
}

/** The pipeline that is edited. It starts from the saved one, and then only the user changes it. */
export function usePipelineDraft({
	signal,
	pipeline,
}: UsePipelineDraftArgs): UsePipelineDraftReturn {
	const [values, setValues] = useState(() => toValues(pipeline));
	const lastId = useRef(pipeline?.steps.length ?? 0);
	const [drafts, setDrafts] = useState<StepDraft[]>(
		() => pipeline?.steps.map((step, index) => ({ id: index + 1, step })) ?? [],
	);
	const [openId, setOpenId] = useState<number | null>(null);
	const [isChanged, setIsChanged] = useState(false);
	const [error, setError] = useState<string | null>(null);
	const { mutateAsync: persist, isLoading: isSaving } = useCollectorMutation(
		(input: UpdatePipelineInput) =>
			pipeline
				? updatePipeline(pipeline.id, input)
				: createPipeline({ ...input, signal }),
	);

	const edit = (next: (current: StepDraft[]) => StepDraft[]): void => {
		setDrafts(next);
		setIsChanged(true);
	};

	let missing: string | null = null;
	const unfinished = drafts.findIndex(
		({ step }) => !step.disabled && missingIn(step, values.filter),
	);
	const validLabels = cleanLabelSelector(values.labelSelector);
	const hasLabels = Object.keys(validLabels).length > 0;
	if (!values.name.trim()) {
		missing = 'Enter a name';
	} else if (drafts.length === 0) {
		missing = 'Add a step';
	} else if (unfinished >= 0) {
		missing = `Step ${unfinished + 1}: ${missingIn(drafts[unfinished].step, values.filter) ?? ''}`;
	} else if (
		!values.allClusters &&
		values.clusterIds.length === 0 &&
		!hasLabels
	) {
		missing = 'Choose a cluster or label selector';
	}

	return {
		values,
		change: (patch): void => {
			setValues((current) => ({ ...current, ...patch }));
			setIsChanged(true);
		},
		drafts,
		openId,
		open: setOpenId,
		add: (steps, at): void => {
			const added = steps.map((step) => {
				lastId.current += 1;
				return { id: lastId.current, step };
			});
			edit((current) => {
				const place = at ?? current.length;
				return [...current.slice(0, place), ...added, ...current.slice(place)];
			});
			setOpenId(steps.length === 1 ? lastId.current : null);
		},
		changeStep: (id, patch): void =>
			edit((current) =>
				current.map((draft) =>
					draft.id === id ? { id, step: { ...draft.step, ...patch } } : draft,
				),
			),
		remove: (id): void =>
			edit((current) => current.filter((draft) => draft.id !== id)),
		move: (from, to): void => edit((current) => arrayMove(current, from, to)),
		missing,
		isChanged,
		error,
		isSaving,
		save: async (): Promise<boolean> => {
			setError(null);
			try {
				const selector = cleanLabelSelector(values.labelSelector);
				const useLabels = !values.allClusters && Object.keys(selector).length > 0;
				await persist({
					name: values.name,
					description: values.description,
					filter: values.filter.trim(),
					allClusters: values.allClusters,
					clusterIds: values.allClusters || useLabels ? [] : values.clusterIds,
					labelSelector: useLabels ? selector : undefined,
					enabled: pipeline?.enabled ?? true,
					steps: drafts.map(({ step }) => cleanStep(step)),
				});
				return true;
			} catch (err) {
				setError(getErrorMessage(err, 'The pipeline could not be saved.'));
				return false;
			}
		},
	};
}
