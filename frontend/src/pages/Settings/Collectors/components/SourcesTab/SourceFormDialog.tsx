import { useMemo } from 'react';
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
import { missingInSource } from '../../sources/form';
import { SOURCE_KINDS, sourceKindOf } from '../../sources/kinds';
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
	const passwords = useMemo(
		() =>
			secrets.map(({ name }) => ({
				type: 'item' as const,
				value: name,
				label: name,
			})),
		[secrets],
	);

	const toggleCluster = (id: string, isChosen: boolean): void =>
		change({
			clusterIds: isChosen
				? [...values.clusterIds, id]
				: values.clusterIds.filter((item) => item !== id),
		});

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
					missing={missingInSource(values)}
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
				<SourceLocalFields values={values} change={change} />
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
				{form.previewYaml && <CodeBlock code={form.previewYaml} language="yaml" />}
			</div>
		</Dialog>
	);
}

export default SourceFormDialog;
