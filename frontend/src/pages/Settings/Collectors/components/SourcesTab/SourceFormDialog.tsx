import { Button } from '@signozhq/ui/button';
import { Checkbox } from '@signozhq/ui/checkbox';
import { Dialog } from '@signozhq/ui/dialog';
import { InputField } from '@signozhq/ui/input';
import { SelectField } from '@signozhq/ui/select';
import type {
	CollectorCluster,
	CollectorSecret,
	CollectorSource,
} from 'api/collectors';
import CodeBlock from 'components/CodeBlock/CodeBlock';

import { useSourceForm } from '../../hooks/useSourceForm';
import ErrorCallout from '../ErrorCallout';
import FormFooter from '../FormFooter';
import Text from '../Text';
import SourceAuthFields from './SourceAuthFields';

import styles from '../../Collectors.module.scss';

const SCHEME_ITEMS = [
	{ type: 'item' as const, value: 'http', label: 'http' },
	{ type: 'item' as const, value: 'https', label: 'https' },
];

interface SourceFormDialogProps {
	source: CollectorSource | null;
	clusters: CollectorCluster[];
	secrets: CollectorSecret[];
	onClose: () => void;
}

function SourceFormDialog({
	source,
	clusters,
	secrets,
	onClose,
}: SourceFormDialogProps): JSX.Element {
	const form = useSourceForm({ source, clusters, onSaved: onClose });
	const { values, change } = form;

	let missing: string | null = null;
	if (!values.name.trim()) {
		missing = 'Enter a name';
	} else if (!values.targets.trim()) {
		missing = 'Enter at least one target';
	}

	const toggleCluster = (id: string, isChosen: boolean): void =>
		change({
			clusterIds: isChosen
				? [...values.clusterIds, id]
				: values.clusterIds.filter((item) => item !== id),
		});

	return (
		<Dialog
			open
			title={source ? `Edit ${source.name}` : 'Add Prometheus source'}
			width="wide"
			onClose={onClose}
			testId="source-form"
			footerSuffix={
				<FormFooter
					submitText={source ? 'Save' : 'Add source'}
					isSaving={form.isSaving}
					missing={missing}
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
					<InputField
						label="Name"
						description="Becomes the job label."
						required
						value={values.name}
						placeholder="payments"
						onChange={(e): void => change({ name: e.target.value })}
						testId="source-name"
					/>
					<InputField
						label="Read every"
						description="For example 30s or 1m."
						value={values.scrapeInterval}
						onChange={(e): void => change({ scrapeInterval: e.target.value })}
						testId="source-interval"
					/>
				</div>
				<InputField.TextArea
					enterKeyHint="enter"
					label="Targets"
					description="One host:port on each line, as seen from the cluster."
					required
					rows={3}
					value={values.targets}
					placeholder="payments.prod.svc:9090"
					onChange={(e): void => change({ targets: e.target.value })}
					testId="source-targets"
				/>
				<div className={styles.formRow}>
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
				<SourceAuthFields values={values} change={change} secrets={secrets} />
				<InputField.TextArea
					enterKeyHint="enter"
					label="Labels"
					description="Added to every metric of this source. One name=value on each line."
					rows={2}
					value={values.labels}
					placeholder="team=payments"
					onChange={(e): void => change({ labels: e.target.value })}
					testId="source-labels"
				/>
				<div className={styles.section}>
					<Text strong color="main">
						Clusters
					</Text>
					{clusters.length === 0 ? (
						<Text>Add a cluster first, then choose it here.</Text>
					) : (
						<div className={styles.checks}>
							{clusters.map((cluster) => (
								<Checkbox
									key={cluster.id}
									color="primary"
									value={values.clusterIds.includes(cluster.id)}
									onChange={(isChosen): void => toggleCluster(cluster.id, isChosen)}
									testId={`source-in-${cluster.name}`}
								>
									{cluster.name}
								</Checkbox>
							))}
						</div>
					)}
				</div>
				{form.previewYaml && <CodeBlock code={form.previewYaml} language="yaml" />}
			</div>
		</Dialog>
	);
}

export default SourceFormDialog;
