import { useMemo, useState } from 'react';
import { Plus, Trash2 } from '@signozhq/icons';
import { Button } from '@signozhq/ui/button';
import { Dialog } from '@signozhq/ui/dialog';
import { Input, InputField } from '@signozhq/ui/input';
import {
	ClusterOptionsPayload,
	CollectorCluster,
	CollectorInstance,
	RolloutStage,
	updateClusterOptions,
} from 'api/collectors';

import { extractLabelSuggestions } from '../../fleet/querySyntax';
import { useCollectorMutation } from '../../hooks/useCollectors';
import { getErrorMessage } from '../../utils';
import ErrorCallout from '../ErrorCallout';
import FormFooter from '../FormFooter';
import Text from '../Text';

import styles from '../../Collectors.module.scss';

interface LabelPairDraft {
	key: string;
	value: string;
}

interface StageDraft {
	name: string;
	labels: LabelPairDraft[];
}

interface RolloutOptionsDialogProps {
	cluster: CollectorCluster;
	clusters: CollectorCluster[];
	collectors?: CollectorInstance[];
	onClose: () => void;
}

function toDrafts(stages?: RolloutStage[]): StageDraft[] {
	return (stages ?? []).map((stage) => {
		const pairs = Object.entries(stage.labels).map(([key, value]) => ({
			key,
			value,
		}));
		return {
			name: stage.name,
			labels: pairs.length > 0 ? pairs : [{ key: '', value: '' }],
		};
	});
}

function RolloutOptionsDialog({
	cluster,
	clusters,
	collectors = [],
	onClose,
}: RolloutOptionsDialogProps): JSX.Element {
	const [maxErrors, setMaxErrors] = useState(
		String(cluster.rolloutOptions?.maxErrors ?? 0),
	);
	const [stages, setStages] = useState<StageDraft[]>(() =>
		toDrafts(cluster.rolloutOptions?.stages),
	);
	const [localError, setLocalError] = useState<string | null>(null);
	const save = useCollectorMutation((payload: ClusterOptionsPayload) =>
		updateClusterOptions(cluster.id, payload),
	);

	// Real label keys & values reported by clusters and connected collectors only.
	const labelSuggestions = useMemo(
		() => extractLabelSuggestions(clusters, collectors),
		[clusters, collectors],
	);

	const updateStageName = (index: number, name: string): void => {
		setStages((prev) =>
			prev.map((row, i) => (i === index ? { ...row, name } : row)),
		);
	};

	const updateStageLabel = (
		stageIdx: number,
		labelIdx: number,
		patch: Partial<LabelPairDraft>,
	): void => {
		setStages((prev) =>
			prev.map((row, i) =>
				i === stageIdx
					? {
							...row,
							labels: row.labels.map((pair, j) =>
								j === labelIdx ? { ...pair, ...patch } : pair,
							),
						}
					: row,
			),
		);
	};

	const addStageLabel = (stageIdx: number): void => {
		setStages((prev) =>
			prev.map((row, i) =>
				i === stageIdx
					? { ...row, labels: [...row.labels, { key: '', value: '' }] }
					: row,
			),
		);
	};

	const removeStageLabel = (stageIdx: number, labelIdx: number): void => {
		setStages((prev) =>
			prev.map((row, i) =>
				i === stageIdx
					? { ...row, labels: row.labels.filter((_, j) => j !== labelIdx) }
					: row,
			),
		);
	};

	const handleSave = (): void => {
		const trimmed = maxErrors.trim();
		const parsedErrors = trimmed === '' ? 0 : Number(trimmed);
		if (!Number.isInteger(parsedErrors) || parsedErrors < 0) {
			setLocalError('Max errors must be a non-negative whole number.');
			return;
		}
		const builtStages: RolloutStage[] = [];
		for (const row of stages) {
			const name = row.name.trim();
			if (!name) {
				setLocalError('Every stage needs a name.');
				return;
			}
			const labels: Record<string, string> = {};
			for (const pair of row.labels) {
				const key = pair.key.trim();
				const value = pair.value.trim();
				if (!key || !value) {
					setLocalError('Every stage label needs both a key and a value.');
					return;
				}
				if (Object.prototype.hasOwnProperty.call(labels, key)) {
					setLocalError(
						`Stage "${name}" has duplicate label key "${key}". Remove or rename the duplicate.`,
					);
					return;
				}
				labels[key] = value;
			}
			if (Object.keys(labels).length === 0) {
				setLocalError(`Stage "${name}" needs at least one label.`);
				return;
			}
			builtStages.push({ name, labels });
		}
		setLocalError(null);
		save.mutate(
			{
				healthOptions: cluster.healthOptions ?? {},
				rolloutOptions: {
					maxErrors: parsedErrors,
					...(builtStages.length > 0 ? { stages: builtStages } : {}),
				},
			},
			{ onSuccess: onClose },
		);
	};

	const keyListId = `rollout-label-keys-${cluster.id}`;

	return (
		<Dialog
			open
			title={`Rollout options — ${cluster.name}`}
			width="wide"
			onClose={onClose}
			testId="rollout-options-dialog"
			footerSuffix={
				<FormFooter
					submitText="Save"
					isSaving={save.isLoading}
					missing={null}
					onCancel={onClose}
					onSubmit={handleSave}
				/>
			}
		>
			<div className={styles.form}>
				<ErrorCallout
					message={
						localError ??
						(save.error
							? getErrorMessage(save.error, 'Rollout options could not be saved.')
							: null)
					}
					testId="rollout-options-error"
				/>
				<InputField
					label="Max failed collectors before halting"
					description="0 stops rollout on the first collector error. Increase this only when isolated failures should not halt remaining collectors."
					value={maxErrors}
					placeholder="0"
					onChange={(e): void => setMaxErrors(e.target.value)}
					testId="rollout-max-errors"
				/>
				<div className={styles.section}>
					<div className={styles.toolbar}>
						<div>
							<h3 className={styles.heading}>Progressive stages (optional)</h3>
							<Text>
								Deliver updates to matching label groups one stage at a time. Unmatched
								collectors run in the implicit Remaining stage.
							</Text>
						</div>
						<Button
							size="sm"
							variant="ghost"
							color="secondary"
							prefix={<Plus size={14} />}
							disabled={stages.length >= 10}
							disabledTooltip="At most 10 progressive rollout stages are allowed"
							onClick={(): void =>
								setStages((prev) => [
									...prev,
									{ name: '', labels: [{ key: '', value: '' }] },
								])
							}
							testId="rollout-add-stage"
						>
							Add stage
						</Button>
					</div>
					{stages.length > 0 && (
						<>
							<datalist id={keyListId}>
								{labelSuggestions.keys.map((key) => (
									<option key={key} value={key} />
								))}
							</datalist>
							<div className={styles.lines}>
								{stages.map((stage, stageIdx) => (
									<div
										key={stageIdx}
										className={styles.section}
										data-testid={`rollout-stage-row-${stageIdx}`}
									>
										<div className={styles.toolbar}>
											<Input
												aria-label="Stage name"
												placeholder="Stage name (e.g. canary)"
												value={stage.name}
												onChange={(e): void => updateStageName(stageIdx, e.target.value)}
												testId={`rollout-stage-name-${stageIdx}`}
											/>
											<div className={styles.actions}>
												<Button
													size="sm"
													variant="ghost"
													color="secondary"
													prefix={<Plus size={14} />}
													onClick={(): void => addStageLabel(stageIdx)}
													testId={`rollout-stage-add-label-${stageIdx}`}
												>
													Add label
												</Button>
												<Button
													size="sm"
													variant="ghost"
													color="secondary"
													icon
													aria-label="Remove stage"
													onClick={(): void =>
														setStages((prev) => prev.filter((_, i) => i !== stageIdx))
													}
													testId={`rollout-stage-remove-${stageIdx}`}
												>
													<Trash2 size={14} />
												</Button>
											</div>
										</div>
										{stage.labels.map((pair, labelIdx) => {
											const valueListId = `rollout-label-vals-${cluster.id}-${stageIdx}-${labelIdx}`;
											const values = labelSuggestions.valuesByKey[pair.key.trim()] ?? [];
											const suffix =
												labelIdx === 0 ? `${stageIdx}` : `${stageIdx}-${labelIdx}`;
											return (
												<div key={labelIdx} className={styles.stageDraftRow}>
													<Input
														aria-label="Label key"
														placeholder={
															labelSuggestions.keys.length > 0
																? `Label key (${labelSuggestions.keys[0]})`
																: 'Label key'
														}
														list={keyListId}
														value={pair.key}
														onChange={(e): void =>
															updateStageLabel(stageIdx, labelIdx, {
																key: e.target.value,
															})
														}
														testId={`rollout-stage-key-${suffix}`}
													/>
													<Input
														aria-label="Label value"
														placeholder="Label value"
														list={values.length > 0 ? valueListId : undefined}
														value={pair.value}
														onChange={(e): void =>
															updateStageLabel(stageIdx, labelIdx, {
																value: e.target.value,
															})
														}
														testId={`rollout-stage-value-${suffix}`}
													/>
													{values.length > 0 && (
														<datalist id={valueListId}>
															{values.map((val) => (
																<option key={val} value={val} />
															))}
														</datalist>
													)}
													{stage.labels.length > 1 && (
														<Button
															size="sm"
															variant="ghost"
															color="secondary"
															icon
															aria-label="Remove label"
															onClick={(): void => removeStageLabel(stageIdx, labelIdx)}
															testId={`rollout-stage-remove-label-${suffix}`}
														>
															<Trash2 size={14} />
														</Button>
													)}
												</div>
											);
										})}
									</div>
								))}
							</div>
							{labelSuggestions.keys.length === 0 && (
								<Text>
									No cluster or collector labels reported yet; autocomplete populates
									automatically once labels exist.
								</Text>
							)}
						</>
					)}
				</div>
			</div>
		</Dialog>
	);
}

export default RolloutOptionsDialog;
