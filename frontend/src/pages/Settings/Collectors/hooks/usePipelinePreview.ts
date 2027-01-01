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
	error: string | null;
	isRunning: boolean;
	refresh: () => void;
}

/** Runs the pipeline on data that arrived, a moment after the last change. */
export function usePipelinePreview(
	signal: PipelineSignal,
	request: PreviewRequest,
	enabled = true,
): UsePipelinePreviewReturn {
	// A new object each time, so only its text tells if something changed.
	const key = useDebounce(JSON.stringify(request), PREVIEW_DELAY_MS);
	const { data, error, isFetching, refetch } = useQuery(
		['collectors', 'preview', signal, key],
		({ signal: abort }) => {
			const input: PreviewRequest = JSON.parse(key);
			return previewPipeline(signal, input, abort);
		},
		{
			enabled,
			keepPreviousData: true,
			refetchOnWindowFocus: false,
			retry: false,
			cacheTime: 60_000,
		},
	);
	const [last, setLast] = useState<PreviewResponse>();
	useEffect(() => {
		if (data && !data.error) {
			setLast(data);
		}
	}, [data]);

	return {
		result: data && !data.error ? data : last,
		error: error
			? getErrorMessage(error, 'The preview failed.')
			: (data?.error ?? null),
		isRunning: isFetching,
		refresh: (): void => void refetch(),
	};
}
