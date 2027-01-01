import { useMemo } from 'react';
import { InputField } from '@signozhq/ui/input';
import { SelectField } from '@signozhq/ui/select';
import type { CollectorSecret } from 'api/collectors';

import { AUTH_OPTIONS } from '../../constants';
import type { SourceFormChange, SourceFormValues } from '../../types';

import styles from '../../Collectors.module.scss';

const AUTH_ITEMS = AUTH_OPTIONS.map((option) => ({
	type: 'item' as const,
	...option,
}));

interface SourceAuthFieldsProps {
	values: SourceFormValues;
	change: SourceFormChange;
	secrets: CollectorSecret[];
}

function SourceAuthFields({
	values,
	change,
	secrets,
}: SourceAuthFieldsProps): JSX.Element {
	const { authKind } = values;
	const byName = useMemo(
		() =>
			secrets.map(({ name }) => ({
				type: 'item' as const,
				value: name,
				label: name,
			})),
		[secrets],
	);
	const byPath = useMemo(
		() =>
			secrets.map(({ name, filePath }) => ({
				type: 'item' as const,
				value: filePath,
				label: name,
			})),
		[secrets],
	);

	return (
		<div className={styles.formRow}>
			<SelectField
				label="Authentication"
				placeholder="Choose a method"
				items={AUTH_ITEMS}
				value={authKind}
				onChange={(next): void =>
					change({
						authKind:
							AUTH_OPTIONS.find((option) => option.value === next)?.value ?? 'none',
					})
				}
				testId="source-auth"
			/>
			{authKind === 'basic' && (
				<InputField
					label="Username"
					value={values.username}
					onChange={(e): void => change({ username: e.target.value })}
					testId="source-username"
				/>
			)}
			{authKind === 'oauth2' && (
				<>
					<InputField
						label="Client ID"
						value={values.clientId}
						onChange={(e): void => change({ clientId: e.target.value })}
						testId="source-client-id"
					/>
					<InputField
						label="Token URL"
						value={values.tokenUrl}
						placeholder="https://auth.example.com/oauth/token"
						onChange={(e): void => change({ tokenUrl: e.target.value })}
						testId="source-token-url"
					/>
				</>
			)}
			{(authKind === 'bearer' ||
				authKind === 'basic' ||
				authKind === 'oauth2') && (
				<SelectField
					label={authKind === 'basic' ? 'Password secret' : 'Secret'}
					description="From the Secrets tab."
					placeholder="Choose a secret"
					items={byName}
					value={values.secretName}
					onChange={(secretName): void => change({ secretName })}
					testId="source-secret"
				/>
			)}
			{authKind === 'mtls' && (
				<>
					<SelectField
						label="CA certificate"
						placeholder="System certificates"
						items={byPath}
						value={values.caFile}
						onChange={(caFile): void => change({ caFile })}
						testId="source-ca"
					/>
					<SelectField
						label="Client certificate"
						placeholder="Choose a secret"
						items={byPath}
						value={values.certFile}
						onChange={(certFile): void => change({ certFile })}
						testId="source-cert"
					/>
					<SelectField
						label="Client key"
						placeholder="Choose a secret"
						items={byPath}
						value={values.keyFile}
						onChange={(keyFile): void => change({ keyFile })}
						testId="source-key"
					/>
				</>
			)}
		</div>
	);
}

export default SourceAuthFields;
