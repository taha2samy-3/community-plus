import { useMemo } from 'react';
import { Checkbox } from '@signozhq/ui/checkbox';
import { InputField } from '@signozhq/ui/input';
import { SelectField } from '@signozhq/ui/select';
import type { CollectorSecret } from 'api/collectors';

import type { SourceKindDefinition } from '../../sources/kinds';
import type { SourceFormChange, SourceFormValues } from '../../types';

import styles from '../../Collectors.module.scss';

const SYSTEM_CA = '__system__';

interface SourceAddressFieldsProps {
	definition: SourceKindDefinition;
	values: SourceFormValues;
	change: SourceFormChange;
	passwords: { type: 'item'; value: string; label: string }[];
	secrets: CollectorSecret[];
}

/** Where a source is, how often it is read, and who reads it. */
function SourceAddressFields({
	definition: { kind, address, placeholder, login, hasInterval },
	values,
	change,
	passwords,
	secrets,
}: SourceAddressFieldsProps): JSX.Element {
	const caItems = useMemo(
		() => [
			{ type: 'item' as const, value: SYSTEM_CA, label: 'System certificates' },
			...secrets.map(({ name, filePath }) => ({
				type: 'item' as const,
				value: filePath,
				label: name,
			})),
		],
		[secrets],
	);
	const showStaticAddresses =
		Boolean(address) &&
		!(kind === 'prometheus' && values.discoveryMode === 'kubernetes_pods');
	const supportsDatabaseTLS =
		address === 'host' && kind !== 'prometheus' && kind !== 'memcached';

	return (
		<>
			{showStaticAddresses && (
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
			{supportsDatabaseTLS && (
				<>
					<Checkbox
						color="primary"
						value={values.tls}
						onChange={(isOn): void =>
							change(
								isOn === true
									? { tls: true }
									: { tls: false, caFile: '', insecureSkipVerify: false },
							)
						}
						testId="source-tls"
					>
						Encrypt the connection (TLS)
					</Checkbox>
					{values.tls && (
						<>
							<div className={styles.formRow}>
								<SelectField
									label="CA certificate"
									description="From the Secrets tab."
									placeholder="System certificates"
									items={caItems}
									value={values.caFile || SYSTEM_CA}
									onChange={(caFile): void =>
										change({ caFile: caFile === SYSTEM_CA ? '' : caFile })
									}
									testId="source-db-ca"
								/>
							</div>
							<Checkbox
								color="primary"
								value={values.insecureSkipVerify}
								onChange={(isOn): void => change({ insecureSkipVerify: isOn === true })}
								testId="source-db-insecure-skip-verify"
							>
								Skip TLS certificate verification
							</Checkbox>
						</>
					)}
				</>
			)}
			{address && kind !== 'prometheus' && (
				<>
					<InputField.TextArea
						enterKeyHint="enter"
						label="Labels"
						description="Added to every metric of this source. One name=value on each line (dots allowed, e.g. db.cluster.name=core)."
						rows={2}
						value={values.labels}
						placeholder="db.cluster.name=core"
						onChange={(e): void => change({ labels: e.target.value })}
						testId="source-labels"
					/>
					<InputField.TextArea
						enterKeyHint="enter"
						label="Per-target labels"
						description="Extra labels for a specific address. One `address key=value, key2=value2` per line."
						rows={2}
						value={values.targetLabels}
						placeholder={
							placeholder
								? `${placeholder} db.role=primary`
								: 'db-1:5432 db.role=primary'
						}
						onChange={(e): void => change({ targetLabels: e.target.value })}
						testId="source-target-labels"
					/>
				</>
			)}
		</>
	);
}

export default SourceAddressFields;
