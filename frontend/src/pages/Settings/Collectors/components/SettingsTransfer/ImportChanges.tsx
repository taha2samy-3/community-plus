import type { SettingsChange } from 'api/collectors';

import { describeSettingsKind } from '../../utils';
import StatusBadge from '../StatusBadge';
import Text from '../Text';

import styles from '../../Collectors.module.scss';

interface ImportChangesProps {
	changes: SettingsChange[];
}

function ImportChanges({ changes }: ImportChangesProps): JSX.Element {
	const different = changes.filter(({ action }) => action !== 'same');
	const same = changes.length - different.length;

	return (
		<div className={styles.section}>
			{different.length > 0 && (
				<div className={styles.tableWrap}>
					<table className={styles.table} data-testid="import-changes">
						<thead>
							<tr>
								<th>Change</th>
								<th>What</th>
								<th>Name</th>
								<th>Different</th>
							</tr>
						</thead>
						<tbody>
							{different.map((change) => (
								<tr key={`${change.kind}-${change.signal}-${change.name}`}>
									<td className={styles.fit}>
										<StatusBadge
											status={
												change.action === 'add'
													? { label: 'New', color: 'success' }
													: { label: 'Changed', color: 'warning' }
											}
										/>
									</td>
									<td className={styles.nowrap}>{describeSettingsKind(change)}</td>
									<td className={styles.code}>{change.name}</td>
									<td>{change.fields?.join(', ')}</td>
								</tr>
							))}
						</tbody>
					</table>
				</div>
			)}
			{same > 0 && (
				<Text testId="import-same">{`${same} already the same here.`}</Text>
			)}
		</div>
	);
}

export default ImportChanges;
