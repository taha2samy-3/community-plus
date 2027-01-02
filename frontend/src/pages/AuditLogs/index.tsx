import styles from './AuditLogs.module.scss';
import { FilterExpandButton } from './components/FilterExpandButton';
import { OptionsMenu } from './components/OptionsMenu';
import { OrderBy } from './components/OrderBy';
import { QueryBar } from './components/QueryBar';
import * as Sentry from '@sentry/react';
import QueryCancelledPlaceholder from 'components/QueryCancelledPlaceholder';
import WarningPopover from 'components/WarningPopover/WarningPopover';
import { isEmpty } from 'lodash-es';
import ErrorBoundaryFallback from 'pages/ErrorBoundaryFallback/ErrorBoundaryFallback';
import { useCallback, useMemo, useState } from 'react';
import RunQueryBtn from '@/container/QueryBuilder/components/RunQueryBtn/RunQueryBtn';
import { QueryKey, useQueryClient } from 'react-query';
import { useQueryBuilder } from '@/hooks/queryBuilder/useQueryBuilder';
import DateTimeSelectionV2 from '@/container/TopNav/DateTimeSelectionV2';
import DownloadOptionsMenu from '@/components/DownloadOptionsMenu/DownloadOptionsMenu';
import { DataSource } from '@/types/common/queryBuilder';
import useOptionsMenu from '@/container/OptionsMenu/useOptionsMenu';
import { PANEL_TYPES } from '@/constants/queryBuilder';
import ExplorerActions from '@/container/ExplorerActions/ExplorerActions';
import { ExplorerActionsSource } from '@/container/ExplorerActions/utils';
import { getExportQueryData } from '@/container/LogsExplorerViews/explorerUtils';
import { QueryResults } from './components/QueryResults';
import { useAuditLogsQuery } from './hooks/useAuditLogsQuery';
import { useAuditLogsOptionsStore } from './store/useAuditLogsOptionsStore';
import QuickFiltersLayout from '@/components/QuickFilters/QuickFiltersLayout/QuickFiltersLayout';
import { Download } from '@signozhq/icons';
import { Button } from '@signozhq/ui/button';
import { QuickFiltersSource } from '@/components/QuickFilters/types';
import { SavedviewtypesSourceDTO } from '@/api/generated/services/sigNoz.schemas';
import { useSignalFieldApis } from '@/components/QuickFilters/hooks/useSignalFieldApis';
import { downloadAuditLogsCsv } from './csvExport';

function AuditLogs(): JSX.Element {
	const [cancelledKey, setCancelledKey] = useState<QueryKey>();

	const showQuickFilters = useAuditLogsOptionsStore(
		(state) => state.showQuickFilters,
	);
	const setShowQuickFilters = useAuditLogsOptionsStore(
		(state) => state.setShowQuickFilters,
	);

	const { options } = useOptionsMenu({
		sourcePage: SavedviewtypesSourceDTO.audit,
	});

	const { handleRunQuery, stagedQuery } = useQueryBuilder();

	const exportQuery = useMemo(
		() => getExportQueryData(stagedQuery, PANEL_TYPES.LIST),
		[stagedQuery],
	);

	const {
		logs,
		isLoading,
		isFetching,
		isPreviousData,
		isError,
		error,
		warning,
		queryKey,
		onEndReached,
	} = useAuditLogsQuery();

	const isCancelled = cancelledKey === queryKey;

	const queryClient = useQueryClient();
	const handleCancelQuery = useCallback(() => {
		void queryClient.cancelQueries(queryKey);
		setCancelledKey(queryKey);
	}, [queryClient, queryKey]);

	const onStageRunQuery = useCallback(() => {
		setCancelledKey(undefined);
		handleRunQuery();
	}, [handleRunQuery]);

	const handleToggleQuickFilters = useCallback(
		() => setShowQuickFilters(!showQuickFilters),
		[setShowQuickFilters, showQuickFilters],
	);

	const quickFilterFieldApis = useSignalFieldApis();

	return (
		<Sentry.ErrorBoundary fallback={<ErrorBoundaryFallback />}>
			<div className={styles.auditLogsRoot} data-testid="audit-logs">
				<QuickFiltersLayout
					showFilters={showQuickFilters}
					onToggleFilters={handleToggleQuickFilters}
					savedViewProps={{ source: SavedviewtypesSourceDTO.audit }}
					quickFilterProps={{
						quickFilterSource: QuickFiltersSource.AUDIT_LOGS,
						useFieldApis: quickFilterFieldApis,
					}}
				>
					<div className={styles.auditLogsRightPane}>
						<div className={styles.queryToolbar}>
							<div className={styles.queryToolbarLeft}>
								{!showQuickFilters && (
									<FilterExpandButton onClick={handleToggleQuickFilters} />
								)}
							</div>
							<div className={styles.queryToolbarRight}>
								{!isEmpty(warning) && <WarningPopover warningData={warning} />}
								<DateTimeSelectionV2 showAutoRefresh />
								<RunQueryBtn
									isLoadingQueries={isFetching}
									handleCancelQuery={handleCancelQuery}
									onStageRunQuery={onStageRunQuery}
									testId="audit-logs-run-query-btn"
								/>
							</div>
						</div>
						<QueryBar />
						<div className={styles.actionsRow}>
							<ExplorerActions
								query={exportQuery}
								sourcePage={ExplorerActionsSource.AUDIT_LOGS_EXPLORER}
							/>
							<OrderBy />
							<Button
								variant="outlined"
								color="secondary"
								size="sm"
								prefix={<Download size={14} />}
								disabled={logs.length === 0}
								disabledTooltip="No loaded audit log rows to export"
								onClick={(): void => downloadAuditLogsCsv(logs)}
								testId="audit-logs-export-csv"
							>
								Export CSV
							</Button>
							<DownloadOptionsMenu
								dataSource={DataSource.LOGS}
								selectedColumns={options.selectColumns}
							/>
							<OptionsMenu />
						</div>
						{isCancelled ? (
							<QueryCancelledPlaceholder subText='Click "Run Query" to load audit logs.' />
						) : (
							<QueryResults
								logs={logs}
								isLoading={isLoading}
								isFetching={isFetching}
								isPreviousData={isPreviousData}
								isError={isError}
								error={error}
								onEndReached={onEndReached}
							/>
						)}
					</div>
				</QuickFiltersLayout>
			</div>
		</Sentry.ErrorBoundary>
	);
}

export default AuditLogs;
