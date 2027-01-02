import { useMemo, useState } from 'react';
import { ChevronDown, Plus, Trash2 } from '@signozhq/icons';
import { Button } from '@signozhq/ui/button';
import { Checkbox } from '@signozhq/ui/checkbox';
import { Input } from '@signozhq/ui/input';
import { Popover } from '@signozhq/ui/popover';
import type { CollectorCluster } from 'api/collectors';
import cx from 'classnames';

import { extractLabelSuggestions } from '../../fleet/querySyntax';
import Text from '../Text';

import styles from './PipelineEditor.module.scss';

type ScopeMode = 'all' | 'selected' | 'label';

interface LabelPair {
	key: string;
	value: string;
}

interface ClusterPickerProps {
	clusters: CollectorCluster[];
	allClusters: boolean;
	clusterIds: string[];
	/** When provided, enables the "By label" dynamic cluster-matching mode. */
	labelSelector?: Record<string, string>;
	onChange: (patch: {
		allClusters?: boolean;
		clusterIds?: string[];
		labelSelector?: Record<string, string>;
	}) => void;
}

export function matchClustersByLabels(
	clusters: CollectorCluster[],
	selector: Record<string, string>,
): CollectorCluster[] {
	const entries = Object.entries(selector)
		.map(([k, v]) => [k.trim(), v.trim()] as const)
		.filter(([k, v]) => Boolean(k && v));
	if (entries.length === 0) {
		return [];
	}
	return clusters.filter((cluster) =>
		entries.every(([k, v]) => cluster.labels?.[k] === v),
	);
}

function pairsToRecord(pairs: LabelPair[]): Record<string, string> {
	const out: Record<string, string> = {};
	for (const pair of pairs) {
		const k = pair.key.trim();
		const v = pair.value.trim();
		if (k && v) {
			out[k] = v;
		}
	}
	return out;
}

function initialMode(
	allClusters: boolean,
	labelSelector: Record<string, string>,
): ScopeMode {
	if (allClusters) {
		return 'all';
	}
	if (Object.keys(labelSelector).length > 0) {
		return 'label';
	}
	return 'selected';
}

/** Where a pipeline runs: all clusters, selected clusters, or dynamically matched by cluster labels. */
function ClusterPicker({
	clusters,
	allClusters,
	clusterIds,
	labelSelector,
	onChange,
}: ClusterPickerProps): JSX.Element {
	const supportsLabels = labelSelector !== undefined;
	const resolvedSelector = useMemo(() => labelSelector ?? {}, [labelSelector]);
	const [mode, setMode] = useState<ScopeMode>(() =>
		initialMode(allClusters, resolvedSelector),
	);
	const [pairs, setPairs] = useState<LabelPair[]>(() => {
		const entries = Object.entries(resolvedSelector);
		return entries.length > 0
			? entries.map(([key, value]) => ({ key, value }))
			: [{ key: '', value: '' }];
	});

	const suggestions = useMemo(
		() => extractLabelSuggestions(clusters),
		[clusters],
	);

	const activeSelector = useMemo(
		() => (mode === 'label' ? pairsToRecord(pairs) : resolvedSelector),
		[mode, pairs, resolvedSelector],
	);
	const labelEntries = Object.entries(activeSelector);
	const labelMatches = useMemo(
		() => matchClustersByLabels(clusters, activeSelector),
		[clusters, activeSelector],
	);
	const chosen = clusters.filter(({ id }) => clusterIds.includes(id));

	const switchMode = (next: ScopeMode): void => {
		setMode(next);
		if (next === 'all') {
			onChange({ allClusters: true, clusterIds: [], labelSelector: {} });
		} else if (next === 'selected') {
			onChange({ allClusters: false, labelSelector: {} });
		} else {
			onChange({
				allClusters: false,
				clusterIds: [],
				labelSelector: pairsToRecord(pairs),
			});
		}
	};

	const updatePairs = (next: LabelPair[]): void => {
		setPairs(next);
		onChange({
			allClusters: false,
			clusterIds: [],
			labelSelector: pairsToRecord(next),
		});
	};

	let title = 'Choose clusters';
	if (mode === 'all') {
		title =
			clusters.length > 0 ? `All clusters (${clusters.length})` : 'All clusters';
	} else if (mode === 'label' || labelEntries.length > 0) {
		if (labelEntries.length === 1) {
			title = `${labelEntries[0][0]}=${labelEntries[0][1]}`;
		} else if (labelEntries.length > 1) {
			title = `${labelEntries.length} labels (${labelMatches.length})`;
		} else {
			title = 'By label';
		}
	} else if (chosen.length > 2) {
		title = `${chosen.length} clusters`;
	} else if (chosen.length > 0) {
		title = chosen.map(({ name }) => name).join(', ');
	}

	let summary: string;
	if (mode === 'all') {
		summary = `Targets: ${clusters.length} ${clusters.length === 1 ? 'cluster' : 'clusters'} · auto-includes new`;
	} else if (mode === 'label') {
		if (labelEntries.length === 0) {
			summary = 'Add at least 1 key=value label pair before saving';
		} else if (labelMatches.length === 0) {
			summary =
				'Matches 0 clusters right now · auto-includes future matching clusters';
		} else {
			summary = `Matches ${labelMatches.length}: ${labelMatches.map((c) => c.name).join(', ')}`;
		}
	} else {
		summary =
			chosen.length === 0
				? 'Select at least 1 cluster before saving'
				: `Targets: ${chosen.length} selected ${chosen.length === 1 ? 'cluster' : 'clusters'}`;
	}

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
						className={cx(styles.scopeMode, mode === 'all' && styles.scopeModeActive)}
						onClick={(): void => switchMode('all')}
						data-testid="scope-mode-all"
					>
						All clusters
					</button>
					<button
						type="button"
						className={cx(
							styles.scopeMode,
							mode === 'selected' && styles.scopeModeActive,
						)}
						onClick={(): void => switchMode('selected')}
						data-testid="scope-mode-selected"
					>
						Selected
					</button>
					{supportsLabels && (
						<button
							type="button"
							className={cx(
								styles.scopeMode,
								mode === 'label' && styles.scopeModeActive,
							)}
							onClick={(): void => switchMode('label')}
							data-testid="scope-mode-label"
						>
							By label
						</button>
					)}
				</div>

				{mode === 'all' && (
					<div className={styles.scopeNote}>
						<Checkbox
							color="primary"
							value={allClusters}
							onChange={(isOn): void => switchMode(isOn === true ? 'all' : 'selected')}
							testId="pipeline-all-clusters"
						>
							All clusters, also new ones
						</Checkbox>
						<Text>
							Applies to all current clusters and any cluster registered later.
						</Text>
					</div>
				)}

				{mode === 'selected' && (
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
												allClusters: false,
												labelSelector: {},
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

				{supportsLabels && mode === 'label' && (
					<div className={styles.scopeLabels} data-testid="scope-label-editor">
						<Text>
							Dynamically targets every cluster whose labels match all pairs below.
						</Text>
						<datalist id="pipeline-scope-label-keys">
							{suggestions.keys.map((k) => (
								<option key={k} value={k} />
							))}
						</datalist>
						{pairs.map((pair, idx) => {
							const valListId = `pipeline-scope-label-vals-${idx}`;
							const values = suggestions.valuesByKey[pair.key.trim()] ?? [];
							return (
								<div
									// oxlint-disable-next-line react/no-array-index-key -- fixed local editor rows
									key={idx}
									className={styles.scopeLabelRow}
								>
									<Input
										aria-label={`Label key ${idx + 1}`}
										placeholder="env"
										list="pipeline-scope-label-keys"
										value={pair.key}
										onChange={(e): void =>
											updatePairs(
												pairs.map((p, i) =>
													i === idx ? { ...p, key: e.target.value } : p,
												),
											)
										}
										testId={`scope-label-key-${idx}`}
									/>
									<Input
										aria-label={`Label value ${idx + 1}`}
										placeholder="prod"
										list={valListId}
										value={pair.value}
										onChange={(e): void =>
											updatePairs(
												pairs.map((p, i) =>
													i === idx ? { ...p, value: e.target.value } : p,
												),
											)
										}
										testId={`scope-label-value-${idx}`}
									/>
									<datalist id={valListId}>
										{values.map((v) => (
											<option key={v} value={v} />
										))}
									</datalist>
									<Button
										variant="ghost"
										color="secondary"
										size="sm"
										icon
										aria-label={`Remove label ${idx + 1}`}
										disabled={pairs.length === 1 && !pair.key && !pair.value}
										disabledTooltip="Nothing to remove"
										onClick={(): void => {
											if (pairs.length === 1) {
												updatePairs([{ key: '', value: '' }]);
											} else {
												updatePairs(pairs.filter((_, i) => i !== idx));
											}
										}}
										testId={`scope-label-remove-${idx}`}
									>
										<Trash2 size={14} />
									</Button>
								</div>
							);
						})}
						<Button
							variant="ghost"
							color="secondary"
							size="sm"
							prefix={<Plus size={14} />}
							onClick={(): void => updatePairs([...pairs, { key: '', value: '' }])}
							testId="scope-label-add"
						>
							Add label pair
						</Button>
					</div>
				)}

				<div className={styles.scopeFooter} data-testid="scope-summary">
					<Text>{summary}</Text>
				</div>
			</div>
		</Popover>
	);
}

export default ClusterPicker;
