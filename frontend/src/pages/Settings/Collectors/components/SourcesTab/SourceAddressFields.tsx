import { Checkbox } from '@signozhq/ui/checkbox';
import { InputField } from '@signozhq/ui/input';
import { SelectField } from '@signozhq/ui/select';

import type { SourceKindDefinition } from '../../sources/kinds';
import type { SourceFormChange, SourceFormValues } from '../../types';

import styles from '../../Collectors.module.scss';

interface SourceAddressFieldsProps {
	definition: SourceKindDefinition;
	values: SourceFormValues;
	change: SourceFormChange;
	passwords: { type: 'item'; value: string; label: string }[];
}

/** Where a source is, how often it is read, and who reads it. */
function SourceAddressFields({
	definition: { kind, address, placeholder, login, hasInterval },
	values,
	change,
	passwords,
}: SourceAddressFieldsProps): JSX.Element {
	return (
		<>
			{address && (
				<InputField.TextArea
					enterKeyHint="enter"
					label="Addresses"
					description={
						address === 'host'
							? 'One host:port on each line, as seen from the cluster.'
							: 'One full address on each line, as seen from the cluster.'
					}
					required
					rows={3}
					value={values.targets}
					placeholder={placeholder}
					onChange={(e): void => change({ targets: e.target.value })}
					testId="source-targets"
				/>
			)}
			{login && (
				<div className={styles.formRow}>
					<InputField
						label="User"
						required={login === 'required'}
						value={values.username}
						onChange={(e): void => change({ username: e.target.value })}
						testId="source-username"
					/>
					<SelectField
						label="Password"
						description="From the Secrets tab."
						placeholder={login === 'required' ? 'Choose a secret' : 'None'}
						items={passwords}
						value={values.secretName}
						onChange={(secretName): void => change({ secretName })}
						testId="source-secret"
					/>
				</div>
			)}
			{hasInterval && (
				<div className={styles.formRow}>
					<InputField
						label="Read every"
						description="For example 30s or 1m."
						value={values.scrapeInterval}
						onChange={(e): void => change({ scrapeInterval: e.target.value })}
						testId="source-interval"
					/>
				</div>
			)}
			{kind === 'postgresql' && (
				<div className={styles.formRow}>
					<InputField
						label="Databases"
						description="Comma-separated names or * wildcards. Leave empty for all."
						value={values.databases}
						placeholder="app_db, orders_*"
						onChange={(e): void => change({ databases: e.target.value })}
						testId="source-databases"
					/>
					<InputField
						label="Exclude databases"
						description="Databases to skip, such as system or managed DBs."
						value={values.excludeDatabases}
						placeholder="_dodb, postgres"
						onChange={(e): void => change({ excludeDatabases: e.target.value })}
						testId="source-exclude-databases"
					/>
				</div>
			)}
			{address === 'host' && kind !== 'prometheus' && kind !== 'memcached' && (
				<Checkbox
					color="primary"
					value={values.tls}
					onChange={(isOn): void => change({ tls: isOn === true })}
					testId="source-tls"
				>
					Encrypt the connection (TLS)
				</Checkbox>
			)}
		</>
	);
}

export default SourceAddressFields;
