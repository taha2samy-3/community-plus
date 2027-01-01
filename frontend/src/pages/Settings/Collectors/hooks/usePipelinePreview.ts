import { useEffect, useState } from 'react';
import { useQuery } from 'react-query';
import {
	PipelineSignal,
	previewPipeline,
	PreviewRequest,
	PreviewResponse,
} from 'api/collectors';
import useDebounce from 'hooks/useDebounce';

import { PREVIEW_DELAY_MS } from '../pipelines/constants';
import { getErrorMessage } from '../utils';

export interface UsePipelinePreviewReturn {
	/** Stays while a newer one is on its way, or failed. */
	result: PreviewResponse | undefined;
	/** The steps of the result, in its order. They can be moved or gone by now. */
	stepIds: number[];
	/** The result is not the one of the request. */
	isOutdated: boolean;
	error: string | null;
	isRunning: boolean;
	refresh: () => void;
}

interface PreviewOptions {
	enabled?: boolean;
	stepIds?: number[];
}

interface PreviewRun {
	request: PreviewRequest;
	stepIds: number[];
}

/** Runs the pipeline on data that arrived, a moment after the last change. */
export function usePipelinePreview(
	signal: PipelineSignal,
	request: PreviewRequest,
	{ enabled = true, stepIds = [] }: PreviewOptions = {},
): UsePipelinePreviewReturn {
	// A new object each time, so only its text tells if something changed.
	const run: PreviewRun = { request, stepIds };
	const latest = JSON.stringify(run);
	const key = useDebounce(latest, PREVIEW_DELAY_MS);
	const { data, error, isFetching, isPreviousData, refetch } = useQuery(
		['collectors', 'preview', signal, key],
		async ({ signal: abort }) => {
			const asked: PreviewRun = JSON.parse(key);
			const response = await previewPipeline(signal, asked.request, abort);
			return { response, stepIds: asked.stepIds };
		},
		{
			enabled,
			keepPreviousData: true,
			refetchOnWindowFocus: false,
			retry: false,
			cacheTime: 60_000,
		},
	);
	const [last, setLast] = useState<typeof data>();
	useEffect(() => {
		if (data && !data.response.error) {
			setLast(data);
		}
	}, [data]);
	const shown = data && !data.response.error ? data : last;

	return {
		result: shown?.response,
		stepIds: shown?.stepIds ?? [],
		isOutdated:
			shown !== undefined &&
			(latest !== key || isPreviousData || shown !== data || Boolean(error)),
		error: error
			? getErrorMessage(error, 'The preview failed.')
			: (data?.response.error ?? null),
		isRunning: isFetching,
		refresh: (): void => void refetch(),
	};
}
