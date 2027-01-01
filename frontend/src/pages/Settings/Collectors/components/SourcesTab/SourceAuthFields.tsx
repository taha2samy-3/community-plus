import { useMemo } from 'react';
import { Checkbox } from '@signozhq/ui/checkbox';
import { InputField } from '@signozhq/ui/input';
import { SelectField } from '@signozhq/ui/select';
import type { CollectorSecret } from 'api/collectors';

import { AUTH_OPTIONS } from '../../constants';
import type { SourceFormChange, SourceFormValues } from '../../types';

import styles from '../../Collectors.module.scss';

const SYSTEM_CA = '__system__';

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
	const caItems = useMemo(
		() => [
			{ type: 'item' as const, value: SYSTEM_CA, label: 'System certificates' },
			...byPath,
		],
		[byPath],
	);
	const showTLS =
		values.scheme === 'https' ||
		authKind === 'mtls' ||
		Boolean(values.caFile) ||
		values.insecureSkipVerify;

	return (
		<>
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
				{showTLS && (
					<SelectField
						label="CA certificate"
						placeholder="System certificates"
						items={caItems}
						value={values.caFile || SYSTEM_CA}
						onChange={(caFile): void =>
							change({ caFile: caFile === SYSTEM_CA ? '' : caFile })
						}
						testId="source-ca"
					/>
				)}
				{authKind === 'mtls' && (
					<>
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
			{showTLS && (
				<Checkbox
					color="primary"
					value={values.insecureSkipVerify}
					onChange={(isOn): void => change({ insecureSkipVerify: isOn === true })}
					testId="source-insecure-skip-verify"
				>
					Skip TLS certificate verification
				</Checkbox>
			)}
		</>
	);
}

export default SourceAuthFields;
