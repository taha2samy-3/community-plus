import { useState } from 'react';
import { Dialog } from '@signozhq/ui/dialog';
import { InputField } from '@signozhq/ui/input';
import {
	CollectorCluster,
	CollectorClusterWithToken,
	createCluster,
	CreateClusterInput,
	updateCluster,
} from 'api/collectors';

import { useCollectorMutation } from '../../hooks/useCollectors';
import {
	getDefaultDataEndpoint,
	isLocalAddress,
	getErrorMessage,
	parseLabelsInput,
	toLabelsInput,
} from '../../utils';
import ErrorCallout from '../ErrorCallout';
import FormFooter from '../FormFooter';

import styles from '../../Collectors.module.scss';

interface ClusterFormDialogProps {
	cluster: CollectorCluster | null;
	onClose: () => void;
	onCreated: (cluster: CollectorClusterWithToken) => void;
}

function ClusterFormDialog({
	cluster,
	onClose,
	onCreated,
}: ClusterFormDialogProps): JSX.Element {
	const [name, setName] = useState(cluster?.name ?? '');
	const [dataEndpoint, setDataEndpoint] = useState(
		cluster ? cluster.dataEndpoint : getDefaultDataEndpoint,
	);
	const [labels, setLabels] = useState(toLabelsInput(cluster?.labels));
	const [labelsError, setLabelsError] = useState<string | null>(null);
	const create = useCollectorMutation(createCluster);
	const update = useCollectorMutation((input: CreateClusterInput) =>
		updateCluster(cluster?.id ?? '', input),
	);
	const error = create.error ?? update.error;

	let missing: string | null = null;
	if (!name.trim()) {
		missing = 'Enter a name';
	} else if (!dataEndpoint.trim()) {
		missing = 'Enter the address for the data';
	}

	const save = (): void => {
		let input: CreateClusterInput;
		try {
			input = { name, dataEndpoint, labels: parseLabelsInput(labels) };
		} catch (err) {
			setLabelsError(getErrorMessage(err, 'Check the labels.'));
			return;
		}
		setLabelsError(null);
		if (cluster) {
			update.mutate(input, { onSuccess: onClose });
		} else {
			create.mutate(input, { onSuccess: onCreated });
		}
	};

	return (
		<Dialog
			open
			title={cluster ? `Edit ${cluster.name}` : 'Add cluster'}
			width="base"
			onClose={onClose}
			testId="cluster-form"
			footerSuffix={
				<FormFooter
					submitText={cluster ? 'Save' : 'Add cluster'}
					isSaving={create.isLoading || update.isLoading}
					missing={missing}
					onCancel={onClose}
					onSubmit={save}
				/>
			}
		>
			<div className={styles.form}>
				<ErrorCallout
					message={
						labelsError ??
						(error ? getErrorMessage(error, 'The cluster could not be saved.') : null)
					}
					testId="cluster-form-error"
				/>
				<InputField
					label="Name"
					description="Added to all data of this cluster as k8s.cluster.name."
					required
					value={name}
					placeholder="production"
					onChange={(e): void => setName(e.target.value)}
					testId="cluster-name"
				/>
				<InputField
					label="Send data to"
					description={
						isLocalAddress(dataEndpoint)
							? 'In the collector container this is the container itself. Use host.docker.internal for this machine.'
							: 'OTLP over HTTP address of SigNoz, as seen from the cluster.'
					}
					required
					value={dataEndpoint}
					placeholder="https://signoz.example.com:4318"
					onChange={(e): void => setDataEndpoint(e.target.value)}
					testId="cluster-endpoint"
				/>
				<InputField.TextArea
					enterKeyHint="enter"
					label="Labels"
					description="Added to all metrics, logs and traces of this cluster. One name=value on each line."
					rows={3}
					value={labels}
					placeholder={'deployment.environment=production\nregion=eu'}
					onChange={(e): void => setLabels(e.target.value)}
					testId="cluster-labels"
				/>
			</div>
		</Dialog>
	);
}

export default ClusterFormDialog;
