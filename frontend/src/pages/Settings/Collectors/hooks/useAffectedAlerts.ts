import { useMemo } from 'react';
import { useQueries } from 'react-query';
import {
	getGetRuleByIDQueryKey,
	getRuleByID,
	useListRulesV3,
} from 'api/generated/services/rules';
import type { PipelineSignal, VersionChange } from 'api/collectors';

import { affectedFieldInCondition, changedFields } from '../review/diff';

const MAX_RULES = 50;
const STALE_MS = 300_000;

const ALERT_TYPES: Record<PipelineSignal, string> = {
	logs: 'LOGS_BASED_ALERT',
	traces: 'TRACES_BASED_ALERT',
	metrics: 'METRIC_BASED_ALERT',
};

export interface AffectedAlert {
	id: string;
	name: string;
	field: string;
}

interface UseAffectedAlertsReturn {
	alerts: AffectedAlert[];
	/** False when no pipeline changes. */
	isNeeded: boolean;
	isChecking: boolean;
	/** There are more rules than were read. */
	isPartial: boolean;
	/** A step changes fields that it does not name, so an alert can read one of them. */
	hasMore: boolean;
	hasFailed: boolean;
}

/** The alerts whose query names a field that the changed pipelines touch. */
export function useAffectedAlerts(
	changes: VersionChange[],
): UseAffectedAlertsReturn {
	const fields = useMemo(() => changedFields(changes), [changes]);
	const list = useListRulesV3(
		{ limit: MAX_RULES },
		{ query: { enabled: fields.length > 0, staleTime: STALE_MS } },
	);
	const rules = (list.data?.data.rules ?? []).filter(({ alertType }) =>
		fields.some(({ signal }) => ALERT_TYPES[signal] === alertType),
	);
	const details = useQueries(
		rules.map(({ id }) => ({
			queryKey: getGetRuleByIDQueryKey({ id }),
			queryFn: (): ReturnType<typeof getRuleByID> => getRuleByID({ id }),
			staleTime: STALE_MS,
		})),
	);

	const alerts = rules.flatMap(({ id, alert, alertType }, index) => {
		const touched = fields.find(
			({ signal }) => ALERT_TYPES[signal] === alertType,
		);
		const field =
			touched &&
			affectedFieldInCondition(
				touched.signal,
				changes,
				details[index]?.data?.data.condition,
			);
		return field ? [{ id, name: alert, field }] : [];
	});

	return {
		alerts,
		isNeeded: fields.length > 0,
		isChecking: list.isLoading || details.some(({ isLoading }) => isLoading),
		isPartial: (list.data?.data.total ?? 0) > MAX_RULES,
		hasMore: rules.some(({ alertType }) =>
			fields.some(
				({ signal, hasMore }) => hasMore && ALERT_TYPES[signal] === alertType,
			),
		),
		hasFailed: list.isError || details.some(({ isError }) => isError),
	};
}
