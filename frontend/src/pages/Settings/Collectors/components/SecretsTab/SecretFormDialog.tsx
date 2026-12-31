import { useState } from 'react';
import { Dialog } from '@signozhq/ui/dialog';
import { InputField } from '@signozhq/ui/input';
import { SelectField } from '@signozhq/ui/select';
import {
	CollectorSecret,
	createSecret,
	replaceSecret,
	SecretKind,
} from 'api/collectors';

import { SECRETS_DIR } from '../../constants';
import { useCollectorMutation } from '../../hooks/useCollectors';
import { getErrorMessage } from '../../utils';
import ErrorCallout from '../ErrorCallout';
import FormFooter from '../FormFooter';

import styles from '../../Collectors.module.scss';

const KIND_ITEMS = [
	{ type: 'item' as const, value: 'ui', label: 'SigNoz, encrypted' },
	{ type: 'item' as const, value: 'k8s', label: 'The cluster, as a file' },
];

interface SecretFormDialogProps {
	/** The secret that gets a new value, or null to add one. */
	secret: CollectorSecret | null;
	onClose: () => void;
}

function SecretFormDialog({
	secret,
	onClose,
}: SecretFormDialogProps): JSX.Element {
	const [name, setName] = useState('');
	const [kind, setKind] = useState<SecretKind>('ui');
	const [value, setValue] = useState('');
	const { mutate, error, isLoading } = useCollectorMutation(
		(): Promise<CollectorSecret> =>
			secret
				? replaceSecret(secret.id, value)
				: createSecret({ name, kind, value: kind === 'ui' ? value : undefined }),
	);
	const needsValue = secret !== null || kind === 'ui';

	let missing: string | null = null;
	if (!secret && !name.trim()) {
		missing = 'Enter a name';
	} else if (needsValue && !value) {
		missing = 'Enter the value';
	}

	return (
		<Dialog
			open
			title={secret ? `New value for ${secret.name}` : 'Add secret'}
			width="base"
			onClose={onClose}
			testId="secret-form"
			footerSuffix={
				<FormFooter
					submitText={secret ? 'Replace value' : 'Add secret'}
					isSaving={isLoading}
					missing={missing}
					onCancel={onClose}
					onSubmit={(): void => mutate(undefined, { onSuccess: onClose })}
				/>
			}
		>
			<div className={styles.form}>
				<ErrorCallout
					message={
						error ? getErrorMessage(error, 'The secret could not be saved.') : null
					}
					testId="secret-form-error"
				/>
				{!secret && (
					<>
						<InputField
							label="Name"
							description={`Also the file name under ${SECRETS_DIR}.`}
							required
							value={name}
							placeholder="payments-token"
							onChange={(e): void => setName(e.target.value)}
							testId="secret-name"
						/>
						<SelectField
							label="Keep the value in"
							placeholder="Choose a place"
							description={
								kind === 'ui'
									? 'SigNoz sends it only to clusters whose sources use it.'
									: 'You put the file in the collector yourself, for example from a Kubernetes Secret.'
							}
							items={KIND_ITEMS}
							value={kind}
							onChange={(next): void => setKind(next === 'k8s' ? 'k8s' : 'ui')}
							testId="secret-kind"
						/>
					</>
				)}
				{needsValue && (
					<InputField.Password
						label="Value"
						required
						autoComplete="new-password"
						value={value}
						onChange={(e): void => setValue(e.target.value)}
						testId="secret-value"
					/>
				)}
			</div>
		</Dialog>
	);
}

export default SecretFormDialog;
