import { useCallback, useMemo } from 'react';
import type { PipelineSignal } from 'api/collectors';
import { useAppNavigate } from 'lib/router/useAppNavigate';
import { useAppSearchParams } from 'lib/router/useAppSearchParams';
import {
	createLoader,
	type inferParserType,
	parseAsInteger,
	parseAsString,
	parseAsStringLiteral,
} from 'nuqs';
import { getUnstableCurrentSearchParams } from 'utils/getUnstableCurrentSearchParams';

import { COLLECTORS_TABS, COLLECTORS_VIEWS } from '../constants';

export const SIGNAL_KEYS: PipelineSignal[] = ['logs', 'traces', 'metrics'];

const PARSERS = {
	tab: parseAsStringLiteral(COLLECTORS_TABS).withDefault('overview'),
	from: parseAsStringLiteral(COLLECTORS_TABS),
	view: parseAsStringLiteral(COLLECTORS_VIEWS),
	cluster: parseAsString,
	collector: parseAsString,
	version: parseAsInteger,
	signal: parseAsStringLiteral(SIGNAL_KEYS).withDefault('logs'),
	pipeline: parseAsString,
};
const load = createLoader(PARSERS);

type PageParams = inferParserType<typeof PARSERS>;
type ChangeParams = (
	patch: Partial<Record<keyof PageParams, string | null>>,
	/** Lets the back button of the browser undo it. */
	options?: { push: boolean },
) => void;

/**
 * Where the user is. The hooks of nuqs write and read the address past the router, so a page
 * with unsaved changes could not hold them.
 */
export function usePageParams(): [PageParams, ChangeParams] {
	const [search] = useAppSearchParams();
	const navigate = useAppNavigate();

	const change = useCallback<ChangeParams>(
		(patch, options) => {
			const next = getUnstableCurrentSearchParams();
			Object.entries(patch).forEach(([name, value]) => {
				if (value === null) {
					next.delete(name);
				} else {
					next.set(name, value);
				}
			});
			navigate({ search: next.toString() }, { replace: !options?.push });
		},
		[navigate],
	);

	return [useMemo(() => load(search), [search]), change];
}
