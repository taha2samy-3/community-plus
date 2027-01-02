import { useState } from 'react';
import {
	ChevronDown,
	ChevronRight,
	Copy,
	Pencil,
	Trash2,
} from '@signozhq/icons';
import { Button } from '@signozhq/ui/button';
import { Switch } from '@signozhq/ui/switch';
import { toast } from '@signozhq/ui/toast';
import type { CollectorCluster, CollectorSource } from 'api/collectors';

import { STATUS_WINDOWS } from '../../constants';
import {
	useCollectorMutation,
	useSourceStatus,
	useTelemetry,
} from '../../hooks/useCollectors';
import { changeSource } from '../../sources/change';
import { summarizeCounts, summarizeSpec } from '../../sources/form';
import { sourceKindOf } from '../../sources/kinds';
import type { CheckState } from '../../types';
import { getErrorMessage, summarizeSource } from '../../utils';
import StatusBadge from '../StatusBadge';
import SourceCounts from './SourceCounts';
import SourceDetails from './SourceDetails';

import styles from '../../Collectors.module.scss';

const COLUMN_COUNT = 9;

interface SourceRowProps {
	source: CollectorSource;
	clusters: CollectorCluster[];
	isAdmin: boolean;
	onEdit: (source: CollectorSource) => void;
	onDuplicate: (source: CollectorSource) => void;
	onDelete: (source: CollectorSource) => void;
}

function SourceRow({
	source,
	clusters,
	isAdmin,
	onEdit,
	onDuplicate,
	onDelete,
}: SourceRowProps): JSX.Element {
	const [isOpen, setIsOpen] = useState(false);
	const isPrometheus = source.kind === 'prometheus';
	const { data: status, isError: hasStatusFailed } = useSourceStatus(
		source.id,
		STATUS_WINDOWS[0],
		undefined,
		source.enabled && isPrometheus,
	);
	const { data: telemetry, isError: hasTelemetryFailed } = useTelemetry(
		STATUS_WINDOWS[0],
		{},
		source.enabled && !isPrometheus,
	);
	const counts = telemetry?.sources.find(
		({ sourceId }) => sourceId === source.id,
	);
	let check: CheckState = telemetry ? 'done' : 'running';
	if (hasTelemetryFailed || telemetry?.error) {
		check = 'failed';
	}
	const summary = isPrometheus
		? summarizeSource(source, status, hasStatusFailed)
		: summarizeCounts(source, counts, check);
	const { mutateAsync: update, isLoading: isUpdating } = useCollectorMutation(
		(enabled: boolean) => changeSource(source.id, () => ({ enabled })),
	);
	const sourceClusters = clusters.filter((cluster) =>
		source.clusterIds.includes(cluster.id),
	);

	const handleToggle = async (enabled: boolean): Promise<void> => {
		try {
			await update(enabled);
		} catch (err) {
			toast.danger(getErrorMessage(err, 'The source could not be changed.'), {
				action: { label: 'Dismiss' },
			});
		}
	};

	return (
		<>
			<tr data-testid={`source-${source.name}`}>
				<td>
					<Button
						variant="ghost"
						color="secondary"
						size="sm"
						prefix={isOpen ? <ChevronDown size={14} /> : <ChevronRight size={14} />}
						aria-expanded={isOpen}
						onClick={(): void => setIsOpen((prev) => !prev)}
						testId={`source-toggle-${source.name}`}
					>
						{source.name}
					</Button>
				</td>
				<td>
					{sourceClusters.length > 0 ? (
						<div className={styles.tagRow}>
							<span>{sourceClusters.map((cluster) => cluster.name).join(', ')}</span>
							{(() => {
								const overrides = Object.values(source.clusterOverrides ?? {});
								const pausedCount = overrides.filter((ov) => ov.paused).length;
								const tunedCount = overrides.filter((ov) => !ov.paused).length;
								return (
									<>
										{pausedCount > 0 && (
											<span
												className={styles.tag}
												data-tone="warning"
												data-testid={`source-paused-tag-${source.name}`}
											>
												{`${pausedCount} paused`}
											</span>
										)}
										{tunedCount > 0 && (
											<span
												className={styles.tag}
												data-testid={`source-override-tag-${source.name}`}
											>
												{`${tunedCount} ${tunedCount === 1 ? 'override' : 'overrides'}`}
											</span>
										)}
									</>
								);
							})()}
						</div>
					) : (
						<span className={styles.danger}>No cluster</span>
					)}
				</td>
				<td>{sourceKindOf(source.kind).label}</td>
				<td className={styles.code}>{summarizeSpec(source)}</td>
				<td>
					<StatusBadge status={summary} testId={`source-state-${source.name}`} />
				</td>
				<td className={styles.numeric}>{summary.samples}</td>
				<td className={styles.numeric}>{summary.duration}</td>
				<td className={styles.numeric}>{summary.lastScrape}</td>
				<td>
					{isAdmin && (
						<div className={styles.actionsEnd}>
							<Switch
								color="primary"
								textPlacement="right"
								aria-label={`Collect ${source.name}`}
								value={source.enabled}
								disabled={isUpdating}
								disabledTooltip="Saving"
								onChange={handleToggle}
								testId={`source-enabled-${source.name}`}
							/>
							<Button
								variant="ghost"
								color="secondary"
								size="sm"
								icon
								aria-label={`Duplicate ${source.name}`}
								onClick={(): void => onDuplicate(source)}
								testId={`duplicate-source-${source.name}`}
							>
								<Copy size={14} />
							</Button>
							<Button
								variant="ghost"
								color="secondary"
								size="sm"
								icon
								aria-label={`Edit ${source.name}`}
								onClick={(): void => onEdit(source)}
								testId={`edit-source-${source.name}`}
							>
								<Pencil size={14} />
							</Button>
							<Button
								variant="ghost"
								color="secondary"
								size="sm"
								icon
								aria-label={`Delete ${source.name}`}
								onClick={(): void => onDelete(source)}
								testId={`delete-source-${source.name}`}
							>
								<Trash2 size={14} />
							</Button>
						</div>
					)}
				</td>
			</tr>
			{isOpen && (
				<tr>
					<td colSpan={COLUMN_COUNT} className={styles.detailCell}>
						{isPrometheus ? (
							<SourceDetails source={source} clusters={sourceClusters} />
						) : (
							<SourceCounts
								source={source}
								clusters={sourceClusters}
								counts={counts}
								check={check}
							/>
						)}
					</td>
				</tr>
			)}
		</>
	);
}

export default SourceRow;
