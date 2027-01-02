import { useMemo, useState } from 'react';
import { ChevronDown, ChevronRight } from '@signozhq/icons';
import { Button } from '@signozhq/ui/button';
import { Checkbox } from '@signozhq/ui/checkbox';
import { Dialog } from '@signozhq/ui/dialog';
import { Input, InputField } from '@signozhq/ui/input';
import { SelectField } from '@signozhq/ui/select';
import type {
	CollectorCluster,
	CollectorSecret,
	CollectorSource,
	SourceClusterOverride,
} from 'api/collectors';
import CodeBlock from 'components/CodeBlock/CodeBlock';

import { useSourceForm } from '../../hooks/useSourceForm';
import { missingInSource, parseList } from '../../sources/form';
import { SOURCE_KINDS, sourceKindOf } from '../../sources/kinds';
import { parseKeyValueList, toKeyValueList } from '../../utils';
import ErrorCallout from '../ErrorCallout';
import FormFooter from '../FormFooter';
import Text from '../Text';
import SourceAddressFields from './SourceAddressFields';
import SourceLocalFields from './SourceLocalFields';
import SourcePrometheusFields from './SourcePrometheusFields';

import styles from '../../Collectors.module.scss';

const KIND_ITEMS = SOURCE_KINDS.map(({ kind, label }) => ({
	type: 'item' as const,
	value: kind,
	label,
}));

interface SourceFormDialogProps {
	source: CollectorSource | null;
	duplicateFrom?: CollectorSource | null;
	takenNames?: string[];
	clusters: CollectorCluster[];
	secrets: CollectorSecret[];
	onClose: () => void;
}

function SourceFormDialog({
	source,
	duplicateFrom,
	takenNames,
	clusters,
	secrets,
	onClose,
}: SourceFormDialogProps): JSX.Element {
	const form = useSourceForm({
		source,
		duplicateFrom,
		takenNames,
		clusters,
		onSaved: onClose,
	});
	const { values, change } = form;
	const definition = sourceKindOf(values.kind);
	const [showOverrides, setShowOverrides] = useState(
		() => Object.keys(values.clusterOverrides).length > 0,
	);
	const [overrideTexts, setOverrideTexts] = useState<
		Record<string, { targets?: string; labels?: string }>
	>(() => {
		const init: Record<string, { targets?: string; labels?: string }> = {};
		for (const [cid, ov] of Object.entries(values.clusterOverrides)) {
			init[cid] = {
				targets: (ov.targets ?? []).join(', '),
				labels: toKeyValueList(ov.labels),
			};
		}
		return init;
	});
	const passwords = useMemo(
		() =>
			secrets.map(({ name }) => ({
				type: 'item' as const,
				value: name,
				label: name,
			})),
		[secrets],
	);

	const toggleCluster = (id: string, isChosen: boolean): void => {
		const nextOverrides = { ...values.clusterOverrides };
		if (!isChosen) {
			delete nextOverrides[id];
			setOverrideTexts((prev) => {
				const copy = { ...prev };
				delete copy[id];
				return copy;
			});
			setOverrideLabelErrors((prev) => {
				const copy = { ...prev };
				delete copy[id];
				return copy;
			});
		}
		change({
			clusterIds: isChosen
				? [...values.clusterIds, id]
				: values.clusterIds.filter((item) => item !== id),
			clusterOverrides: nextOverrides,
		});
	};

	const updateOverride = (
		clusterId: string,
		patch: Partial<SourceClusterOverride>,
	): void => {
		const cur = values.clusterOverrides[clusterId] ?? {};
		const next: SourceClusterOverride = { ...cur, ...patch };
		const nextMap = { ...values.clusterOverrides, [clusterId]: next };
		if (
			!next.paused &&
			!next.scrapeInterval?.trim() &&
			!next.scrapeTimeout?.trim() &&
			(!next.targets || next.targets.length === 0) &&
			(!next.labels || Object.keys(next.labels).length === 0)
		) {
			delete nextMap[clusterId];
		}
		change({ clusterOverrides: nextMap });
	};

	const assignedClusters = clusters.filter((c) =>
		values.clusterIds.includes(c.id),
	);
	const activeOverrideCount = Object.keys(values.clusterOverrides).length;
	const [overrideLabelErrors, setOverrideLabelErrors] = useState<
		Record<string, string>
	>({});
	const hasOverrideLabelError = Object.keys(overrideLabelErrors).length > 0;

	let dialogTitle = 'Add source';
	if (source) {
		dialogTitle = `Edit ${source.name}`;
	} else if (duplicateFrom) {
		dialogTitle = `Duplicate ${duplicateFrom.name}`;
	}

	return (
		<Dialog
			open
			title={dialogTitle}
			width="wide"
			onClose={onClose}
			testId="source-form"
			footerSuffix={
				<FormFooter
					submitText={source ? 'Save' : 'Add source'}
					isSaving={form.isSaving}
					missing={
						missingInSource(values) ??
						(hasOverrideLabelError
							? 'Fix invalid per-cluster extra labels (use key=value, ...)'
							: null)
					}
					onCancel={onClose}
					onSubmit={form.save}
					extra={
						<Button
							size="sm"
							variant="ghost"
							color="secondary"
							loading={form.isPreviewing}
							onClick={form.preview}
							testId="source-preview"
						>
							Preview YAML
						</Button>
					}
				/>
			}
		>
			<div className={styles.form}>
				<ErrorCallout message={form.error} testId="source-form-error" />
				<div className={styles.formRow}>
					{source ? (
						<InputField
							label="What to read"
							description={`${definition.help}.`}
							value={definition.label}
							readOnly
							readOnlyTooltip="Add another source to read something else"
							testId="source-kind"
						/>
					) : (
						<SelectField
							label="What to read"
							description={`${definition.help}.`}
							placeholder="Choose"
							items={KIND_ITEMS}
							value={values.kind}
							onChange={(kind): void =>
								change({
									kind:
										SOURCE_KINDS.find((item) => item.kind === kind)?.kind ?? values.kind,
								})
							}
							testId="source-kind"
						/>
					)}
					<InputField
						label="Name"
						description={
							values.kind === 'prometheus' ? 'Becomes the job label.' : undefined
						}
						required
						value={values.name}
						placeholder="payments"
						onChange={(e): void => change({ name: e.target.value })}
						testId="source-name"
					/>
				</div>
				<SourceAddressFields
					definition={definition}
					values={values}
					change={change}
					passwords={passwords}
					secrets={secrets}
				/>
				{values.kind === 'prometheus' && (
					<SourcePrometheusFields
						values={values}
						change={change}
						secrets={secrets}
					/>
				)}
				<SourceLocalFields values={values} change={change} secrets={secrets} />
				<div className={styles.section}>
					<Text strong color="main">
						Clusters
					</Text>
					{definition.platform && (
						<Text>
							{definition.platform === 'windows'
								? 'Only collectors on Windows read it.'
								: 'Only collectors that run in Kubernetes read it.'}
						</Text>
					)}
					{clusters.length === 0 ? (
						<Text>Add a cluster first, then choose it here.</Text>
					) : (
						<div className={styles.checks}>
							{clusters.map((cluster) => (
								<Checkbox
									key={cluster.id}
									color="primary"
									value={values.clusterIds.includes(cluster.id)}
									onChange={(isChosen): void =>
										toggleCluster(cluster.id, isChosen === true)
									}
									testId={`source-in-${cluster.name}`}
								>
									{cluster.name}
								</Checkbox>
							))}
						</div>
					)}
				</div>
				{assignedClusters.length > 0 && (
					<div className={styles.section}>
						<Button
							variant="ghost"
							color="secondary"
							size="sm"
							prefix={
								showOverrides ? <ChevronDown size={14} /> : <ChevronRight size={14} />
							}
							onClick={(): void => setShowOverrides((prev) => !prev)}
							testId="source-overrides-toggle"
						>
							{activeOverrideCount > 0
								? `Per-cluster overrides (${activeOverrideCount})`
								: 'Per-cluster overrides'}
						</Button>
						{showOverrides && (
							<div className={styles.lines} data-testid="source-overrides-panel">
								<Text>
									Pause this source on one cluster, or override its scrape interval,
									targets, or extra labels without duplicating it.
								</Text>
								{assignedClusters.map((cluster) => {
									const ov = values.clusterOverrides[cluster.id] ?? {};
									const canOverrideTargets =
										Boolean(definition.address) &&
										values.discoveryMode !== 'kubernetes_pods';
									return (
										<div
											key={cluster.id}
											className={styles.overrideCard}
											data-testid={`source-override-${cluster.name}`}
										>
											<div className={styles.healthCardHead}>
												<Text strong color="main">
													{cluster.name}
												</Text>
												<Checkbox
													color="primary"
													value={Boolean(ov.paused)}
													onChange={(paused): void =>
														updateOverride(cluster.id, { paused: paused === true })
													}
													testId={`source-override-pause-${cluster.name}`}
												>
													Pause on this cluster
												</Checkbox>
											</div>
											{!ov.paused && (
												<div className={styles.overrideGrid}>
													{definition.hasInterval && (
														<Input
															aria-label={`${cluster.name} scrape interval`}
															placeholder={`Interval (default ${values.scrapeInterval || '30s'})`}
															value={ov.scrapeInterval ?? ''}
															onChange={(e): void =>
																updateOverride(cluster.id, {
																	scrapeInterval: e.target.value,
																})
															}
															testId={`source-override-interval-${cluster.name}`}
														/>
													)}
													{canOverrideTargets && (
														<Input
															aria-label={`${cluster.name} targets`}
															placeholder="Targets override (comma-separated)"
															value={
																overrideTexts[cluster.id]?.targets ??
																(ov.targets ?? []).join(', ')
															}
															onChange={(e): void => {
																const raw = e.target.value;
																setOverrideTexts((prev) => ({
																	...prev,
																	[cluster.id]: { ...prev[cluster.id], targets: raw },
																}));
																updateOverride(cluster.id, {
																	targets: parseList(raw),
																});
															}}
															testId={`source-override-targets-${cluster.name}`}
														/>
													)}
													<Input
														aria-label={`${cluster.name} extra labels`}
														placeholder="Extra labels (key=value, ...)"
														value={
															overrideTexts[cluster.id]?.labels ?? toKeyValueList(ov.labels)
														}
														onChange={(e): void => {
															const raw = e.target.value;
															setOverrideTexts((prev) => ({
																...prev,
																[cluster.id]: { ...prev[cluster.id], labels: raw },
															}));
															try {
																const parsed = parseKeyValueList(raw);
																setOverrideLabelErrors((prev) => {
																	if (!(cluster.id in prev)) {
																		return prev;
																	}
																	const copy = { ...prev };
																	delete copy[cluster.id];
																	return copy;
																});
																updateOverride(cluster.id, { labels: parsed });
															} catch (err) {
																setOverrideLabelErrors((prev) => ({
																	...prev,
																	[cluster.id]:
																		err instanceof Error
																			? err.message
																			: 'Use key=value pairs separated by commas.',
																}));
															}
														}}
														testId={`source-override-labels-${cluster.name}`}
													/>
												</div>
											)}
											{!ov.paused && overrideLabelErrors[cluster.id] && (
												<span className={styles.failure}>
													{overrideLabelErrors[cluster.id]}
												</span>
											)}
										</div>
									);
								})}
							</div>
						)}
					</div>
				)}
				{form.previewYaml && <CodeBlock code={form.previewYaml} language="yaml" />}
			</div>
		</Dialog>
	);
}

export default SourceFormDialog;
