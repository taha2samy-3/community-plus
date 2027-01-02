import { useRef, useState } from 'react';
import { Plus, Trash2 } from '@signozhq/icons';
import { Button } from '@signozhq/ui/button';
import { InputField } from '@signozhq/ui/input';
import { SelectField } from '@signozhq/ui/select';
import type { SQLMetricQuery } from 'api/collectors';

import { parseList } from '../../sources/form';
import Text from '../Text';

import styles from '../../Collectors.module.scss';

const SQL_VALUE_TYPE_ITEMS = [
	{ type: 'item' as const, value: 'double', label: 'double' },
	{ type: 'item' as const, value: 'int', label: 'int' },
];

interface SourceSQLQueriesFieldProps {
	queries: SQLMetricQuery[];
	onChange: (queries: SQLMetricQuery[]) => void;
}

/** Mounted only when kind === 'sql_query' so local input state resets cleanly on kind changes. */
function SourceSQLQueriesField({
	queries,
	onChange,
}: SourceSQLQueriesFieldProps): JSX.Element {
	const nextKeyRef = useRef(0);
	const [queryKeys, setQueryKeys] = useState<string[]>(() =>
		queries.map(() => {
			nextKeyRef.current += 1;
			return `sql-q-${nextKeyRef.current}`;
		}),
	);
	const [attrTexts, setAttrTexts] = useState<Record<string, string>>(() => {
		const init: Record<string, string> = {};
		queries.forEach((q, idx) => {
			init[`sql-q-${idx + 1}`] = (q.attributeColumns ?? []).join(', ');
		});
		return init;
	});

	const updateSQLQuery = (idx: number, patch: Partial<SQLMetricQuery>): void => {
		onChange(queries.map((q, i) => (i === idx ? { ...q, ...patch } : q)));
	};

	const addSQLQuery = (): void => {
		nextKeyRef.current += 1;
		const key = `sql-q-${nextKeyRef.current}`;
		setQueryKeys((prev) => [...prev, key]);
		onChange([
			...queries,
			{ sql: '', metricName: '', valueColumn: '', valueType: 'double' },
		]);
	};

	const removeSQLQuery = (idx: number): void => {
		const removedKey = queryKeys[idx];
		setQueryKeys((prev) => prev.filter((_, i) => i !== idx));
		if (removedKey) {
			setAttrTexts((prev) => {
				const copy = { ...prev };
				delete copy[removedKey];
				return copy;
			});
		}
		onChange(queries.filter((_, i) => i !== idx));
	};

	return (
		<div className={styles.section} data-testid="source-sql-queries">
			<Text strong color="main">
				SQL metric queries
			</Text>
			{queries.map((q, idx) => {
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
							{queries.length > 1 && (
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
							value={attrTexts[rowKey] ?? (q.attributeColumns ?? []).join(', ')}
							placeholder="status, region"
							onChange={(e): void => {
								const raw = e.target.value;
								setAttrTexts((prev) => ({ ...prev, [rowKey]: raw }));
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
	);
}

export default SourceSQLQueriesField;
