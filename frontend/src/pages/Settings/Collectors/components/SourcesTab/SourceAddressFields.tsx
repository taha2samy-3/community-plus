import { useMemo } from 'react';
import { Checkbox } from '@signozhq/ui/checkbox';
import { InputField } from '@signozhq/ui/input';
import { SelectField } from '@signozhq/ui/select';
import type { CollectorSecret, SQLQueryDriver } from 'api/collectors';

import type { SourceKindDefinition } from '../../sources/kinds';
import type { SourceFormChange, SourceFormValues } from '../../types';
import Text from '../Text';
import SourceSQLQueriesField from './SourceSQLQueriesField';

import styles from '../../Collectors.module.scss';

const SYSTEM_CA = '__system__';

const SQL_DRIVER_ITEMS: {
	type: 'item';
	value: SQLQueryDriver;
	label: string;
}[] = [
	{ type: 'item', value: 'postgres', label: 'PostgreSQL' },
	{ type: 'item', value: 'mysql', label: 'MySQL' },
	{ type: 'item', value: 'sqlserver', label: 'SQL Server' },
];

const KAFKA_SCRAPERS = ['brokers', 'topics', 'consumers'] as const;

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
		(address === 'host' && kind !== 'prometheus' && kind !== 'memcached') ||
		kind === 'haproxy';
	const supportsCACert = kind !== 'sql_query' || values.sqlDriver === 'postgres';

	const toggleKafkaScraper = (scraper: string, checked: boolean): void => {
		const next = checked
			? [...new Set([...values.scrapers, scraper])]
			: values.scrapers.filter((item) => item !== scraper);
		change({ scrapers: next });
	};

	return (
		<>
			{showStaticAddresses && (
				<InputField.TextArea
					enterKeyHint="enter"
					label={kind === 'kafka_metrics' ? 'Brokers' : 'Addresses'}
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
			{kind === 'sql_query' && (
				<div className={styles.formRow}>
					<SelectField
						label="SQL driver"
						placeholder="Choose driver"
						items={SQL_DRIVER_ITEMS}
						value={values.sqlDriver}
						onChange={(driver): void =>
							change({
								sqlDriver: driver as SQLQueryDriver,
								...(driver !== 'postgres' ? { caFile: '' } : {}),
							})
						}
						testId="source-sql-driver"
					/>
					<InputField
						label="Database"
						required={values.sqlDriver === 'postgres'}
						description={
							values.sqlDriver === 'postgres'
								? 'Required for PostgreSQL.'
								: 'Optional database name.'
						}
						value={values.sqlDatabase}
						placeholder="orders"
						onChange={(e): void => change({ sqlDatabase: e.target.value })}
						testId="source-sql-database"
					/>
				</div>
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
					{kind === 'kafka_metrics' && (
						<InputField
							label="Protocol version"
							description="Optional Kafka version (e.g. 2.0.0)."
							value={values.protocolVersion}
							placeholder="2.0.0"
							onChange={(e): void => change({ protocolVersion: e.target.value })}
							testId="source-kafka-protocol"
						/>
					)}
				</div>
			)}
			{kind === 'kafka_metrics' && (
				<div className={styles.section}>
					<Text strong color="main">
						Scrapers
					</Text>
					<div className={styles.checks}>
						{KAFKA_SCRAPERS.map((scraper) => (
							<Checkbox
								key={scraper}
								color="primary"
								value={values.scrapers.includes(scraper)}
								onChange={(isOn): void => toggleKafkaScraper(scraper, isOn === true)}
								testId={`source-kafka-scraper-${scraper}`}
							>
								{scraper}
							</Checkbox>
						))}
					</div>
				</div>
			)}
			{kind === 'sql_query' && (
				<SourceSQLQueriesField
					queries={values.sqlQueries}
					onChange={(sqlQueries): void => change({ sqlQueries })}
				/>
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
							{supportsCACert && (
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
							)}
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
					{kind !== 'kafka_metrics' && (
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
					)}
				</>
			)}
		</>
	);
}

export default SourceAddressFields;
