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
import { getDefaultDataEndpoint, getErrorMessage } from '../../utils';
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
		const input = { name, dataEndpoint };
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
						error ? getErrorMessage(error, 'The cluster could not be saved.') : null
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
					description="OTLP over HTTP address of SigNoz, as seen from the cluster."
					required
					value={dataEndpoint}
					placeholder="https://signoz.example.com:4318"
					onChange={(e): void => setDataEndpoint(e.target.value)}
					testId="cluster-endpoint"
				/>
			</div>
		</Dialog>
	);
}

export default ClusterFormDialog;
