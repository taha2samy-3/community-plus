import { useState } from 'react';
import { Checkbox } from '@signozhq/ui/checkbox';
import { Dialog } from '@signozhq/ui/dialog';
import { InputField } from '@signozhq/ui/input';
import {
	ClusterOptionsPayload,
	CollectorCluster,
	updateClusterOptions,
} from 'api/collectors';

import { useCollectorMutation } from '../../hooks/useCollectors';
import { getErrorMessage } from '../../utils';
import ErrorCallout from '../ErrorCallout';
import FormFooter from '../FormFooter';
import Text from '../Text';

import styles from '../../Collectors.module.scss';

interface HealthOptionsDialogProps {
	cluster: CollectorCluster;
	onClose: () => void;
}

function HealthOptionsDialog({
	cluster,
	onClose,
}: HealthOptionsDialogProps): JSX.Element {
	const [warnPct, setWarnPct] = useState(
		String(cluster.healthOptions?.warnDisconnectedPercent ?? 0),
	);
	const [warnPending, setWarnPending] = useState(
		Boolean(cluster.healthOptions?.warnRolloutPending),
	);
	const [localError, setLocalError] = useState<string | null>(null);
	const save = useCollectorMutation((payload: ClusterOptionsPayload) =>
		updateClusterOptions(cluster.id, payload),
	);

	const handleSave = (): void => {
		const trimmed = warnPct.trim();
		const parsed = trimmed === '' ? 0 : Number(trimmed);
		if (!Number.isInteger(parsed) || parsed < 0 || parsed > 100) {
			setLocalError(
				'Disconnected threshold must be a whole number from 0 to 100.',
			);
			return;
		}
		setLocalError(null);
		save.mutate(
			{
				healthOptions: {
					warnDisconnectedPercent: parsed,
					warnRolloutPending: warnPending,
				},
				rolloutOptions: cluster.rolloutOptions ?? {},
			},
			{ onSuccess: onClose },
		);
	};

	return (
		<Dialog
			open
			title={`Health options — ${cluster.name}`}
			width="base"
			onClose={onClose}
			testId="health-options-dialog"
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
							? getErrorMessage(save.error, 'Health options could not be saved.')
							: null)
					}
					testId="health-options-error"
				/>
				<Text>
					By default, cluster health reflects exporter drops, queue pressure, failed
					rollouts, and missing components. Enable optional warnings below.
				</Text>
				<InputField
					label="Warn when disconnected collectors reach (%)"
					description="0 disables this check. For example, 25 warns once a quarter of collectors disconnect."
					value={warnPct}
					placeholder="0"
					onChange={(e): void => setWarnPct(e.target.value)}
					testId="health-warn-disconnected"
				/>
				<Checkbox
					color="primary"
					value={warnPending}
					onChange={(isOn): void => setWarnPending(isOn === true)}
					testId="health-warn-pending"
				>
					Warn when saved configuration changes have not been rolled out yet
				</Checkbox>
			</div>
		</Dialog>
	);
}

export default HealthOptionsDialog;
