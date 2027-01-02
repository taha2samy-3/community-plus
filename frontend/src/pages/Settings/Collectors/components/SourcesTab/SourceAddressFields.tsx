import { useMemo, useRef, useState } from 'react';
import { Plus, Trash2 } from '@signozhq/icons';
import { Button } from '@signozhq/ui/button';
import { Checkbox } from '@signozhq/ui/checkbox';
import { InputField } from '@signozhq/ui/input';
import { SelectField } from '@signozhq/ui/select';
import type {
	CollectorSecret,
	SQLMetricQuery,
	SQLQueryDriver,
} from 'api/collectors';

import { parseList } from '../../sources/form';
import type { SourceKindDefinition } from '../../sources/kinds';
import type { SourceFormChange, SourceFormValues } from '../../types';
import Text from '../Text';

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

const SQL_VALUE_TYPE_ITEMS = [
	{ type: 'item' as const, value: 'double', label: 'double' },
	{ type: 'item' as const, value: 'int', label: 'int' },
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
	const nextQueryKeyRef = useRef(0);
	const [queryKeys, setQueryKeys] = useState<string[]>(() =>
		values.sqlQueries.map(() => {
			nextQueryKeyRef.current += 1;
			return `sql-q-${nextQueryKeyRef.current}`;
		}),
	);
	const [sqlAttrTexts, setSqlAttrTexts] = useState<Record<string, string>>(
		() => {
			const init: Record<string, string> = {};
			values.sqlQueries.forEach((q, idx) => {
				init[`sql-q-${idx + 1}`] = (q.attributeColumns ?? []).join(', ');
			});
			return init;
		},
	);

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

	const updateSQLQuery = (idx: number, patch: Partial<SQLMetricQuery>): void => {
		change({
			sqlQueries: values.sqlQueries.map((q, i) =>
				i === idx ? { ...q, ...patch } : q,
			),
		});
	};

	const addSQLQuery = (): void => {
		nextQueryKeyRef.current += 1;
		const key = `sql-q-${nextQueryKeyRef.current}`;
		setQueryKeys((prev) => [...prev, key]);
		change({
			sqlQueries: [
				...values.sqlQueries,
				{ sql: '', metricName: '', valueColumn: '', valueType: 'double' },
			],
		});
	};

	const removeSQLQuery = (idx: number): void => {
		const removedKey = queryKeys[idx];
		setQueryKeys((prev) => prev.filter((_, i) => i !== idx));
		if (removedKey) {
			setSqlAttrTexts((prev) => {
				const copy = { ...prev };
				delete copy[removedKey];
				return copy;
			});
		}
		change({ sqlQueries: values.sqlQueries.filter((_, i) => i !== idx) });
	};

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
				<div className={styles.section} data-testid="source-sql-queries">
					<Text strong color="main">
						SQL metric queries
					</Text>
					{values.sqlQueries.map((q, idx) => {
						const rowKey =
							queryKeys[idx] ?? `sql-init-${q.metricName}-${q.valueColumn}`;
						return (
							<div
								key={rowKey}
								className={styles.overrideCard}
								data-testid={`sql-query-${idx}`}
							>
								<div className={styles.overrideHeader}>
									<Text strong color="main">
										{`Query ${idx + 1}`}
									</Text>
									{values.sqlQueries.length > 1 && (
										<Button
											size="sm"
											variant="ghost"
											color="secondary"
											icon
											aria-label={`Remove query ${idx + 1}`}
											onClick={(): void => removeSQLQuery(idx)}
											testId={`sql-query-remove-${idx}`}
										>
											<Trash2 size={14} />
										</Button>
									)}
								</div>
								<InputField.TextArea
									enterKeyHint="enter"
									label="SQL"
									required
									rows={2}
									value={q.sql}
									placeholder="SELECT status, count(*) AS cnt FROM orders GROUP BY status"
									onChange={(e): void => updateSQLQuery(idx, { sql: e.target.value })}
									testId={`sql-query-sql-${idx}`}
								/>
								<div className={styles.formRow}>
									<InputField
										label="Metric name"
										required
										value={q.metricName}
										placeholder="orders.count"
										onChange={(e): void =>
											updateSQLQuery(idx, { metricName: e.target.value })
										}
										testId={`sql-query-metric-${idx}`}
									/>
									<InputField
										label="Value column"
										required
										value={q.valueColumn}
										placeholder="cnt"
										onChange={(e): void =>
											updateSQLQuery(idx, { valueColumn: e.target.value })
										}
										testId={`sql-query-value-col-${idx}`}
									/>
									<SelectField
										label="Value type"
										placeholder="Choose type"
										items={SQL_VALUE_TYPE_ITEMS}
										value={q.valueType || 'double'}
										onChange={(valueType): void =>
											updateSQLQuery(idx, {
												valueType: valueType === 'int' ? 'int' : 'double',
											})
										}
										testId={`sql-query-value-type-${idx}`}
									/>
								</div>
								<InputField
									label="Attribute columns"
									description="Optional comma-separated columns turned into metric attributes."
									value={sqlAttrTexts[rowKey] ?? (q.attributeColumns ?? []).join(', ')}
									placeholder="status, region"
									onChange={(e): void => {
										const raw = e.target.value;
										setSqlAttrTexts((prev) => ({ ...prev, [rowKey]: raw }));
										updateSQLQuery(idx, { attributeColumns: parseList(raw) });
									}}
									testId={`sql-query-attrs-${idx}`}
								/>
							</div>
						);
					})}
					<div>
						<Button
							size="sm"
							variant="outlined"
							color="secondary"
							prefix={<Plus size={14} />}
							onClick={addSQLQuery}
							testId="sql-query-add"
						>
							Add SQL query
						</Button>
					</div>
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
