import CodeBlock from 'components/CodeBlock/CodeBlock';

import StatusBadge from '../StatusBadge';
import Text from '../Text';

import styles from '../../Collectors.module.scss';

interface PreviewRow {
	before: string;
	after: string;
	dropped: boolean;
	note: string;
}

interface PreviewResultProps {
	summary: string;
	notes?: string[];
	rows: PreviewRow[];
	yaml?: string;
}

function PreviewResult({
	summary,
	notes,
	rows,
	yaml,
}: PreviewResultProps): JSX.Element {
	return (
		<div className={styles.section} data-testid="preview-result">
			<Text strong color="main" testId="preview-summary">
				{summary}
			</Text>
			{notes?.map((note) => (
				<Text key={note}>{note}</Text>
			))}
			{rows.length === 0 ? (
				<Text>No data matches the filters in this time range.</Text>
			) : (
				<div className={styles.tableWrap}>
					<table className={styles.table}>
						<thead>
							<tr>
								<th>Result</th>
								<th>Before</th>
								<th>After</th>
								<th>What changed</th>
							</tr>
						</thead>
						<tbody>
							{rows.map((row, index) => (
								// Two samples can be equal, and the rows never move.
								// oxlint-disable-next-line react/no-array-index-key -- see above
								<tr key={index}>
									<td>
										<StatusBadge
											status={
												row.dropped
													? { label: 'Dropped', color: 'danger' }
													: { label: 'Kept', color: 'success' }
											}
										/>
									</td>
									<td className={styles.code}>{row.before}</td>
									<td className={styles.code}>{row.after}</td>
									<td>{row.note || '-'}</td>
								</tr>
							))}
						</tbody>
					</table>
				</div>
			)}
			{yaml && (
				<>
					<Text strong color="main">
						Collector YAML
					</Text>
					<CodeBlock code={yaml} language="yaml" />
				</>
			)}
		</div>
	);
}

export default PreviewResult;
