import { useState } from 'react';
import { Button } from '@signozhq/ui/button';
import { Checkbox } from '@signozhq/ui/checkbox';
import { InputField } from '@signozhq/ui/input';
import type {
	CollectorClusterWithToken,
	CollectorSource,
	CreateClusterInput,
	SourceKind,
} from 'api/collectors';
import { AppLink } from 'lib/router/AppLink';

import { useAddCluster } from '../../hooks/useAddCluster';
import type { Platform } from '../../install/command';
import { LOCAL_KINDS } from '../../install/command';
import { tabLink } from '../../links';
import { sourceKindOf } from '../../sources/kinds';
import {
	getDefaultDataEndpoint,
	getErrorMessage,
	isLocalAddress,
	parseLabelsInput,
} from '../../utils';
import ErrorCallout from '../ErrorCallout';
import Text from '../Text';

import shared from '../../Collectors.module.scss';
import styles from './AddCollectors.module.scss';

interface NewClusterFormProps {
	platform: Platform;
	sources: CollectorSource[];
	onAdded: (cluster: CollectorClusterWithToken, failed: string[]) => void;
}

function NewClusterForm({
	platform,
	sources,
	onAdded,
}: NewClusterFormProps): JSX.Element {
	const [name, setName] = useState('');
	const [dataEndpoint, setDataEndpoint] = useState(getDefaultDataEndpoint);
	const [labels, setLabels] = useState('');
	const [labelsError, setLabelsError] = useState<string>();
	const [skipped, setSkipped] = useState<SourceKind[]>([]);
	const { mutate, isLoading, error } = useAddCluster();
	const kinds = LOCAL_KINDS[platform];

	let missing: string | null = null;
	if (!name.trim()) {
		missing = 'Enter a name';
	} else if (!dataEndpoint.trim()) {
		missing = 'Enter the address for the data';
	}

	const handleAdd = (): void => {
		let input: CreateClusterInput;
		try {
			input = { name, dataEndpoint, labels: parseLabelsInput(labels) };
		} catch (err) {
			setLabelsError(getErrorMessage(err, 'Check the labels.'));
			return;
		}
		setLabelsError(undefined);
		mutate(
			{
				input,
				kinds: kinds.filter((kind) => !skipped.includes(kind)),
				sources,
			},
			{ onSuccess: ({ cluster, failed }) => onAdded(cluster, failed) },
		);
	};

	return (
		<>
			<ErrorCallout
				message={
					error ? getErrorMessage(error, 'The cluster could not be added.') : null
				}
				testId="cluster-form-error"
			/>
			<div className={shared.formRow}>
				<InputField
					label={platform === 'kubernetes' ? 'Cluster name' : 'Name of the group'}
					description="Added to all its data as k8s.cluster.name."
					required
					value={name}
					placeholder={platform === 'kubernetes' ? 'prod-eu' : 'office'}
					onChange={(e): void => setName(e.target.value)}
					testId="cluster-name"
				/>
				<InputField
					label="Send data to"
					description={
						isLocalAddress(dataEndpoint)
							? 'Collectors on other machines cannot reach this address.'
							: 'OTLP over HTTP address of SigNoz, as seen from the collectors.'
					}
					required
					value={dataEndpoint}
					placeholder="https://signoz.example.com:4318"
					onChange={(e): void => setDataEndpoint(e.target.value)}
					testId="cluster-endpoint"
				/>
			</div>
			<InputField.TextArea
				enterKeyHint="enter"
				label="Labels"
				description="Added to all metrics, logs and traces. One name=value on each line."
				error={labelsError}
				rows={2}
				value={labels}
				placeholder={'deployment.environment=production\nregion=eu'}
				onChange={(e): void => setLabels(e.target.value)}
				testId="cluster-labels"
			/>
			<section className={shared.section}>
				<h2 className={shared.heading}>What they collect</h2>
				<div>
					<div className={styles.choice}>
						<Text strong color="main">
							Data of apps
						</Text>
						<Text>
							Traces, metrics and logs over OTLP, on ports 4317 and 4318. Always on.
						</Text>
					</div>
					{kinds.map((kind) => {
						const { label, help } = sourceKindOf(kind);
						return (
							<div key={kind} className={styles.choice}>
								<Checkbox
									color="primary"
									value={!skipped.includes(kind)}
									onChange={(isOn): void =>
										setSkipped(
											isOn ? skipped.filter((item) => item !== kind) : [...skipped, kind],
										)
									}
									testId={`collect-${kind}`}
								>
									{label}
								</Checkbox>
								<Text>{help}</Text>
							</div>
						);
					})}
				</div>
				<Text>
					Prometheus endpoints, log files and databases need an address or a path, so
					add them later in{' '}
					<AppLink to={tabLink('sources')} className={shared.link}>
						Sources
					</AppLink>
					.
				</Text>
			</section>
			<div className={shared.actions}>
				<Button
					variant="solid"
					color="primary"
					size="sm"
					loading={isLoading}
					disabled={missing !== null}
					disabledTooltip={missing}
					onClick={handleAdd}
					testId="create-cluster"
				>
					Create and get the command
				</Button>
			</div>
		</>
	);
}

export default NewClusterForm;
