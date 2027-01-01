import { useMutation } from 'react-query';

import type { UsePreviewReturn } from '../types';
import { getErrorMessage } from '../utils';

/** Runs a preview. A result is only returned while it belongs to the current input. */
export function usePreview<TInput, TResult extends { error?: string }>(
	preview: (input: TInput) => Promise<TResult>,
	input: TInput,
): UsePreviewReturn<TResult> {
	const { mutate, data, error, isLoading, variables } = useMutation(preview);
	const isOutdated = JSON.stringify(variables) !== JSON.stringify(input);

	let message: string | undefined;
	if (!isOutdated) {
		message = error ? getErrorMessage(error, 'The preview failed.') : data?.error;
	}

	return {
		result: !isOutdated && !data?.error ? data : undefined,
		error: message,
		isRunning: isLoading,
		run: (): void => mutate(input),
	};
}
