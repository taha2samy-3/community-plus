import { InputField } from '@signozhq/ui/input';
import { SelectField } from '@signozhq/ui/select';
import type { CollectorSecret } from 'api/collectors';

import type { SourceFormChange, SourceFormValues } from '../../types';
import SourceAuthFields from './SourceAuthFields';

import styles from '../../Collectors.module.scss';

const SCHEME_ITEMS = [
	{ type: 'item' as const, value: 'http', label: 'http' },
	{ type: 'item' as const, value: 'https', label: 'https' },
];

const DISCOVERY_ITEMS = [
	{ type: 'item' as const, value: 'static', label: 'Static addresses' },
	{ type: 'item' as const, value: 'kubernetes_pods', label: 'Kubernetes pods' },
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
	return (
		<>
			<div className={styles.formRow}>
				<SelectField
					label="Target discovery"
					placeholder="Choose target discovery"
					items={DISCOVERY_ITEMS}
					value={values.discoveryMode}
					onChange={(mode): void =>
						change({
							discoveryMode: mode === 'kubernetes_pods' ? 'kubernetes_pods' : 'static',
						})
					}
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
				<div className={styles.formRow}>
					<InputField
						label="Pod port"
						description="Port number (e.g. 9090) or Kubernetes container port name."
						required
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
						description="Kubernetes pod label selector."
						value={values.podSelector}
						placeholder="app=payments"
						onChange={(e): void => change({ podSelector: e.target.value })}
						testId="source-pod-selector"
					/>
				</div>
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
			</div>
			<SourceAuthFields values={values} change={change} secrets={secrets} />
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
