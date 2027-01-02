import { useRef, useState } from 'react';
import { ChevronDown, ChevronRight, Plus, Trash2 } from '@signozhq/icons';
import { Button } from '@signozhq/ui/button';
import { Checkbox } from '@signozhq/ui/checkbox';
import { InputField } from '@signozhq/ui/input';
import { SelectField } from '@signozhq/ui/select';
import type {
	CollectorSecret,
	KubernetesSDRole,
	MetricRelabelAction,
	MetricRelabelRule,
} from 'api/collectors';

import { parseList } from '../../sources/form';
import type { SourceFormChange, SourceFormValues } from '../../types';
import Text from '../Text';
import SourceAuthFields from './SourceAuthFields';

import styles from '../../Collectors.module.scss';

const SCHEME_ITEMS = [
	{ type: 'item' as const, value: 'http', label: 'http' },
	{ type: 'item' as const, value: 'https', label: 'https' },
];

const DISCOVERY_ITEMS = [
	{ type: 'item' as const, value: 'static', label: 'Static addresses' },
	{ type: 'item' as const, value: 'k8s:pod', label: 'Kubernetes pods' },
	{ type: 'item' as const, value: 'k8s:service', label: 'Kubernetes services' },
	{
		type: 'item' as const,
		value: 'k8s:endpoints',
		label: 'Kubernetes endpoints',
	},
];

const RELABEL_ACTION_ITEMS: {
	type: 'item';
	value: MetricRelabelAction;
	label: string;
}[] = [
	{ type: 'item', value: 'drop', label: 'drop (drop matching metrics)' },
	{ type: 'item', value: 'keep', label: 'keep (only keep matching metrics)' },
	{ type: 'item', value: 'replace', label: 'replace (set/rewrite label)' },
	{
		type: 'item',
		value: 'labeldrop',
		label: 'labeldrop (drop matching labels)',
	},
	{
		type: 'item',
		value: 'labelkeep',
		label: 'labelkeep (keep matching labels)',
	},
];

interface SourcePrometheusFieldsProps {
	values: SourceFormValues;
	change: SourceFormChange;
	secrets: CollectorSecret[];
}

function SourcePrometheusFields({
	values,
	change,
	secrets,
}: SourcePrometheusFieldsProps): JSX.Element {
	const [showRelabel, setShowRelabel] = useState(
		() => values.metricRelabelConfigs.length > 0,
	);
	const nextKeyRef = useRef(0);
	const [ruleKeys, setRuleKeys] = useState<string[]>(() =>
		values.metricRelabelConfigs.map(() => {
			nextKeyRef.current += 1;
			return `relabel-${nextKeyRef.current}`;
		}),
	);
	const [labelTexts, setLabelTexts] = useState<Record<string, string>>(() => {
		const init: Record<string, string> = {};
		values.metricRelabelConfigs.forEach((rule, idx) => {
			init[`relabel-${idx + 1}`] = (rule.sourceLabels ?? []).join(', ');
		});
		return init;
	});

	const discoveryValue =
		values.discoveryMode === 'kubernetes_pods'
			? `k8s:${values.k8sRole || 'pod'}`
			: 'static';

	const handleDiscoveryChange = (next: string): void => {
		if (next.startsWith('k8s:')) {
			const role = next.slice(4) as KubernetesSDRole;
			change({ discoveryMode: 'kubernetes_pods', k8sRole: role });
		} else {
			change({ discoveryMode: 'static' });
		}
	};

	const updateRule = (idx: number, patch: Partial<MetricRelabelRule>): void => {
		const next = values.metricRelabelConfigs.map((rule, i) =>
			i === idx ? { ...rule, ...patch } : rule,
		);
		change({ metricRelabelConfigs: next });
	};

	const addRule = (): void => {
		nextKeyRef.current += 1;
		const key = `relabel-${nextKeyRef.current}`;
		setRuleKeys((prev) => [...prev, key]);
		setLabelTexts((prev) => ({ ...prev, [key]: '' }));
		change({
			metricRelabelConfigs: [
				...values.metricRelabelConfigs,
				{ action: 'drop', sourceLabels: [], regex: '' },
			],
		});
		setShowRelabel(true);
	};

	const removeRule = (idx: number): void => {
		const removedKey = ruleKeys[idx];
		setRuleKeys((prev) => prev.filter((_, i) => i !== idx));
		if (removedKey) {
			setLabelTexts((prev) => {
				const copy = { ...prev };
				delete copy[removedKey];
				return copy;
			});
		}
		change({
			metricRelabelConfigs: values.metricRelabelConfigs.filter(
				(_, i) => i !== idx,
			),
		});
	};

	return (
		<>
			<div className={styles.formRow}>
				<SelectField
					label="Target discovery"
					placeholder="Choose target discovery"
					items={DISCOVERY_ITEMS}
					value={discoveryValue}
					onChange={handleDiscoveryChange}
					testId="source-discovery-mode"
				/>
				<SelectField
					label="Scheme"
					placeholder="Choose a scheme"
					items={SCHEME_ITEMS}
					value={values.scheme}
					onChange={(scheme): void =>
						change({ scheme: scheme === 'https' ? 'https' : 'http' })
					}
					testId="source-scheme"
				/>
				<InputField
					label="Path"
					value={values.metricsPath}
					onChange={(e): void => change({ metricsPath: e.target.value })}
					testId="source-path"
				/>
			</div>
			{values.discoveryMode === 'kubernetes_pods' && (
				<>
					<Checkbox
						color="primary"
						value={values.k8sAnnotationScrape}
						onChange={(isOn): void => change({ k8sAnnotationScrape: isOn === true })}
						testId="source-k8s-annotation-scrape"
					>
						Use prometheus.io/scrape, port, path, and scheme annotations
					</Checkbox>
					<div className={styles.formRow}>
						<InputField
							label={values.k8sRole === 'service' ? 'Service port' : 'Port'}
							description={
								values.k8sAnnotationScrape
									? 'Optional when prometheus.io/port annotation is set.'
									: values.k8sRole === 'service'
										? 'Numeric port (e.g. 9090).'
										: 'Port number (e.g. 9090) or Kubernetes port name.'
							}
							required={!values.k8sAnnotationScrape}
							value={values.podPort}
							placeholder="9090"
							onChange={(e): void => change({ podPort: e.target.value })}
							testId="source-pod-port"
						/>
						<InputField
							label="Namespaces"
							description="Comma-separated. Leave empty for all namespaces."
							value={values.podNamespaces}
							placeholder="prod, staging"
							onChange={(e): void => change({ podNamespaces: e.target.value })}
							testId="source-pod-namespaces"
						/>
						<InputField
							label="Label selector"
							description="Kubernetes label selector."
							value={values.podSelector}
							placeholder="app=payments"
							onChange={(e): void => change({ podSelector: e.target.value })}
							testId="source-pod-selector"
						/>
					</div>
				</>
			)}
			<div className={styles.formRow}>
				<InputField
					label="Scrape timeout"
					description="Optional. Must be shorter than the interval (e.g. 10s)."
					value={values.scrapeTimeout}
					placeholder="10s"
					onChange={(e): void => change({ scrapeTimeout: e.target.value })}
					testId="source-timeout"
				/>
				<InputField
					label="Sample limit"
					description="Optional cap per scrape to guard against cardinality spikes."
					value={values.sampleLimit}
					placeholder="50000"
					onChange={(e): void => change({ sampleLimit: e.target.value })}
					testId="source-sample-limit"
				/>
			</div>
			<SourceAuthFields values={values} change={change} secrets={secrets} />
			<div className={styles.section}>
				<Button
					variant="ghost"
					color="secondary"
					size="sm"
					prefix={
						showRelabel ? <ChevronDown size={14} /> : <ChevronRight size={14} />
					}
					onClick={(): void => setShowRelabel((prev) => !prev)}
					testId="source-metric-relabel-toggle"
				>
					{values.metricRelabelConfigs.length > 0
						? `Metric relabeling (${values.metricRelabelConfigs.length})`
						: 'Metric relabeling'}
				</Button>
				{showRelabel && (
					<div className={styles.section} data-testid="metric-relabel-panel">
						<Text>
							Filter or rewrite metrics immediately after scraping
							(metric_relabel_configs).
						</Text>
						{values.metricRelabelConfigs.map((rule, idx) => {
							const rowKey =
								ruleKeys[idx] ?? `relabel-init-${rule.action}-${rule.regex ?? ''}`;
							const needsSourceLabels =
								rule.action === 'drop' ||
								rule.action === 'keep' ||
								rule.action === 'replace';
							const isReplace = rule.action === 'replace';
							return (
								<div
									key={rowKey}
									className={styles.overrideCard}
									data-testid={`metric-relabel-rule-${idx}`}
								>
									<div className={styles.overrideHeader}>
										<SelectField
											label="Action"
											placeholder="Choose action"
											items={RELABEL_ACTION_ITEMS}
											value={rule.action}
											onChange={(action): void => {
												const nextAction = action as MetricRelabelAction;
												const stripsSource =
													nextAction === 'labeldrop' || nextAction === 'labelkeep';
												if (stripsSource) {
													setLabelTexts((prev) => ({ ...prev, [rowKey]: '' }));
												}
												updateRule(idx, {
													action: nextAction,
													...(stripsSource ? { sourceLabels: [] } : {}),
													...(nextAction !== 'replace'
														? { targetLabel: '', replacement: '' }
														: {}),
												});
											}}
											testId={`metric-relabel-action-${idx}`}
										/>
										<Button
											size="sm"
											variant="ghost"
											color="secondary"
											icon
											aria-label={`Remove relabel rule ${idx + 1}`}
											onClick={(): void => removeRule(idx)}
											testId={`metric-relabel-remove-${idx}`}
										>
											<Trash2 size={14} />
										</Button>
									</div>
									<div className={styles.formRow}>
										{needsSourceLabels && (
											<InputField
												label="Source labels"
												placeholder="__name__"
												value={labelTexts[rowKey] ?? (rule.sourceLabels ?? []).join(', ')}
												onChange={(e): void => {
													const raw = e.target.value;
													setLabelTexts((prev) => ({ ...prev, [rowKey]: raw }));
													updateRule(idx, { sourceLabels: parseList(raw) });
												}}
												testId={`metric-relabel-source-labels-${idx}`}
											/>
										)}
										<InputField
											label="Regex"
											placeholder="go_gc_.*"
											value={rule.regex ?? ''}
											onChange={(e): void => updateRule(idx, { regex: e.target.value })}
											testId={`metric-relabel-regex-${idx}`}
										/>
									</div>
									{isReplace && (
										<div className={styles.formRow}>
											<InputField
												label="Target label"
												placeholder="deployment.env"
												value={rule.targetLabel ?? ''}
												onChange={(e): void =>
													updateRule(idx, { targetLabel: e.target.value })
												}
												testId={`metric-relabel-target-${idx}`}
											/>
											<InputField
												label="Replacement"
												placeholder="$1"
												value={rule.replacement ?? ''}
												onChange={(e): void =>
													updateRule(idx, { replacement: e.target.value })
												}
												testId={`metric-relabel-replacement-${idx}`}
											/>
										</div>
									)}
								</div>
							);
						})}
						<div>
							<Button
								size="sm"
								variant="outlined"
								color="secondary"
								prefix={<Plus size={14} />}
								onClick={addRule}
								testId="metric-relabel-add"
							>
								Add relabel rule
							</Button>
						</div>
					</div>
				)}
			</div>
			<InputField.TextArea
				enterKeyHint="enter"
				label="Labels"
				description="Added to every metric of this source. One name=value on each line (dots allowed, e.g. db.cluster.name=core)."
				rows={2}
				value={values.labels}
				placeholder="team=payments"
				onChange={(e): void => change({ labels: e.target.value })}
				testId="source-labels"
			/>
			{values.discoveryMode === 'static' && (
				<InputField.TextArea
					enterKeyHint="enter"
					label="Per-target labels"
					description="Extra labels for a specific address. One `address key=value, key2=value2` per line."
					rows={2}
					value={values.targetLabels}
					placeholder="payments.prod.svc:9090 node.role=primary"
					onChange={(e): void => change({ targetLabels: e.target.value })}
					testId="source-target-labels"
				/>
			)}
		</>
	);
}

export default SourcePrometheusFields;
