import { ChevronDown } from '@signozhq/icons';
import { Button } from '@signozhq/ui/button';
import { Checkbox } from '@signozhq/ui/checkbox';
import { Popover } from '@signozhq/ui/popover';
import type { CollectorCluster } from 'api/collectors';
import cx from 'classnames';

import Text from '../Text';

import styles from './PipelineEditor.module.scss';

interface ClusterPickerProps {
	clusters: CollectorCluster[];
	allClusters: boolean;
	clusterIds: string[];
	onChange: (patch: { allClusters?: boolean; clusterIds?: string[] }) => void;
}

/** Where a pipeline runs: all clusters (including future ones) or selected clusters. */
function ClusterPicker({
	clusters,
	allClusters,
	clusterIds,
	onChange,
}: ClusterPickerProps): JSX.Element {
	const chosen = clusters.filter(({ id }) => clusterIds.includes(id));
	let title = 'Choose clusters';
	if (allClusters) {
		title =
			clusters.length > 0 ? `All clusters (${clusters.length})` : 'All clusters';
	} else if (chosen.length > 2) {
		title = `${chosen.length} clusters`;
	} else if (chosen.length > 0) {
		title = chosen.map(({ name }) => name).join(', ');
	}

	const summary = allClusters
		? `Targets: ${clusters.length} ${clusters.length === 1 ? 'cluster' : 'clusters'} · auto-includes new`
		: chosen.length === 0
			? 'Select at least 1 cluster before saving'
			: `Targets: ${chosen.length} selected ${chosen.length === 1 ? 'cluster' : 'clusters'}`;

	return (
		<Popover
			align="start"
			side="bottom"
			nativeButton
			trigger={
				<Button
					variant="outlined"
					color="secondary"
					size="sm"
					suffix={<ChevronDown size={14} />}
					testId="pipeline-clusters"
				>
					{title}
				</Button>
			}
		>
			<div className={styles.scopePopover} data-testid="pipeline-scope-popover">
				<div className={styles.scopeModes} role="group" aria-label="Pipeline scope">
					<button
						type="button"
						className={cx(styles.scopeMode, allClusters && styles.scopeModeActive)}
						onClick={(): void => onChange({ allClusters: true })}
						data-testid="scope-mode-all"
					>
						All clusters
					</button>
					<button
						type="button"
						className={cx(styles.scopeMode, !allClusters && styles.scopeModeActive)}
						onClick={(): void => onChange({ allClusters: false })}
						data-testid="scope-mode-selected"
					>
						Selected
					</button>
				</div>

				{allClusters ? (
					<div className={styles.scopeNote}>
						<Checkbox
							color="primary"
							value={allClusters}
							onChange={(isOn): void => onChange({ allClusters: isOn === true })}
							testId="pipeline-all-clusters"
						>
							All clusters, also new ones
						</Checkbox>
						<Text>
							Applies to all current clusters and any cluster registered later.
						</Text>
					</div>
				) : (
					<div className={styles.scopeList}>
						{clusters.length === 0 ? (
							<Text>No clusters registered yet.</Text>
						) : (
							clusters.map(({ id, name, state, connectedCount, collectorCount }) => (
								<div key={id} className={styles.scopeClusterRow}>
									<Checkbox
										color="primary"
										value={clusterIds.includes(id)}
										onChange={(isOn): void =>
											onChange({
												clusterIds: isOn
													? [...clusterIds, id]
													: clusterIds.filter((item) => item !== id),
											})
										}
										testId={`pipeline-in-${name}`}
									>
										{name}
									</Checkbox>
									<span className={styles.scopeClusterMeta} data-state={state}>
										{collectorCount === 0
											? 'No collectors'
											: `${connectedCount}/${collectorCount} online`}
									</span>
								</div>
							))
						)}
					</div>
				)}

				<div className={styles.scopeFooter}>
					<Text>{summary}</Text>
				</div>
			</div>
		</Popover>
	);
}

export default ClusterPicker;
