import type { CollectorConfigVersion } from 'api/collectors';
import { AppLink } from 'lib/router/AppLink';

import { reviewLink } from '../../links';
import { describeVersionState, formatRelativeTime } from '../../utils';
import StatusBadge from '../StatusBadge';
import Text from '../Text';

import styles from '../../Collectors.module.scss';

interface VersionsTableProps {
	clusterId: string;
	versions: CollectorConfigVersion[];
	isAdmin: boolean;
}

function VersionsTable({
	clusterId,
	versions,
	isAdmin,
}: VersionsTableProps): JSX.Element {
	if (versions.length === 0) {
		return <Text>Nothing was applied yet.</Text>;
	}
	return (
		<div className={styles.tableWrap}>
			<table className={styles.table} data-testid="versions-table">
				<thead>
					<tr>
						<th>Version</th>
						<th>State</th>
						<th>Applied</th>
						<th aria-label="Actions" />
					</tr>
				</thead>
				<tbody>
					{versions.map(({ id, version, state, createdBy, createdAt }, index) => (
						<tr key={id}>
							<td className={styles.numeric}>{version}</td>
							<td>
								<StatusBadge status={describeVersionState(state)} />
							</td>
							<td>
								{formatRelativeTime(createdAt)}
								{createdBy && <div className={styles.soft}>{createdBy}</div>}
							</td>
							<td className={styles.fit}>
								{index > 0 && (
									<AppLink
										to={reviewLink(clusterId, version)}
										className={styles.link}
										data-testid={`compare-v${version}`}
									>
										{isAdmin ? 'Go back' : 'Compare'}
									</AppLink>
								)}
							</td>
						</tr>
					))}
				</tbody>
			</table>
		</div>
	);
}

export default VersionsTable;
