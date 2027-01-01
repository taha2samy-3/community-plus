import { useState } from 'react';
import { Button } from '@signozhq/ui/button';
import { Dialog } from '@signozhq/ui/dialog';
import { CollectorConfigVersion, restoreClusterVersion } from 'api/collectors';
import CodeBlock from 'components/CodeBlock/CodeBlock';

import { useCollectorMutation } from '../../hooks/useCollectors';
import { describeVersionState, formatRelativeTime } from '../../utils';
import ConfirmDialog from '../ConfirmDialog';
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
	const [viewing, setViewing] = useState<CollectorConfigVersion | null>(null);
	const [restoring, setRestoring] = useState<CollectorConfigVersion | null>(
		null,
	);
	const { mutateAsync: restore } = useCollectorMutation((version: number) =>
		restoreClusterVersion(clusterId, version),
	);

	if (versions.length === 0) {
		return (
			<Text>
				Nothing was applied yet. Add a source for this cluster, then apply it.
			</Text>
		);
	}
	return (
		<>
			<div className={styles.tableWrap}>
				<table className={styles.table} data-testid="versions-table">
					<thead>
						<tr>
							<th>Version</th>
							<th>State</th>
							<th>Applied by</th>
							<th>Created</th>
							<th aria-label="Actions" />
						</tr>
					</thead>
					<tbody>
						{versions.map((version, index) => (
							<tr key={version.id}>
								<td className={styles.numeric}>v{version.version}</td>
								<td>
									<StatusBadge status={describeVersionState(version.state)} />
								</td>
								<td>{version.createdBy || '-'}</td>
								<td className={styles.numeric}>
									{formatRelativeTime(version.createdAt)}
								</td>
								<td>
									<div className={styles.actionsEnd}>
										{version.yaml && (
											<Button
												variant="ghost"
												color="secondary"
												size="sm"
												onClick={(): void => setViewing(version)}
												testId={`view-v${version.version}`}
											>
												View YAML
											</Button>
										)}
										{isAdmin && index > 0 && (
											<Button
												variant="ghost"
												color="secondary"
												size="sm"
												onClick={(): void => setRestoring(version)}
												testId={`restore-v${version.version}`}
											>
												Restore
											</Button>
										)}
									</div>
								</td>
							</tr>
						))}
					</tbody>
				</table>
			</div>
			{viewing && (
				<Dialog
					open
					title={`Settings v${viewing.version}`}
					description="This is what the collectors run. It names secret files, never their contents."
					width="wide"
					onClose={(): void => setViewing(null)}
					testId="version-yaml"
				>
					<CodeBlock code={viewing.yaml ?? ''} language="yaml" />
				</Dialog>
			)}
			{restoring && (
				<ConfirmDialog
					title={`Restore version ${restoring.version}`}
					description="The collectors get these settings again as a new version. Your sources stay as they are, so the next Apply replaces them."
					confirmText="Restore"
					onConfirm={(): Promise<unknown> => restore(restoring.version)}
					onClose={(): void => setRestoring(null)}
					testId="restore-version"
				/>
			)}
		</>
	);
}

export default VersionsTable;
