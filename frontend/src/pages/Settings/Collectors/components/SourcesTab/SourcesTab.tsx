import { useCallback, useState } from 'react';
import { Plus } from '@signozhq/icons';
import { Button } from '@signozhq/ui/button';
import { Skeleton } from '@signozhq/ui/skeleton';
import {
	CollectorCluster,
	CollectorSecret,
	CollectorSource,
	deleteSource,
} from 'api/collectors';

import { useCollectorMutation } from '../../hooks/useCollectors';
import ConfirmDialog from '../ConfirmDialog';
import EmptyState from '../EmptyState';
import Text from '../Text';
import SourceFormDialog from './SourceFormDialog';
import SourceRow from './SourceRow';

import styles from '../../Collectors.module.scss';

interface SourcesTabProps {
	sources?: CollectorSource[];
	clusters?: CollectorCluster[];
	secrets?: CollectorSecret[];
	isAdmin: boolean;
}

function SourcesTab({
	sources,
	clusters,
	secrets,
	isAdmin,
}: SourcesTabProps): JSX.Element {
	const [isAdding, setIsAdding] = useState(false);
	const [editing, setEditing] = useState<CollectorSource | null>(null);
	const [deleting, setDeleting] = useState<CollectorSource | null>(null);
	const { mutateAsync: remove } = useCollectorMutation(deleteSource);

	const openAdd = useCallback((): void => setIsAdding(true), []);
	const closeForm = useCallback((): void => {
		setIsAdding(false);
		setEditing(null);
	}, []);

	if (!sources || !clusters) {
		return (
			<div className={styles.tab}>
				<Skeleton active paragraph={{ rows: 4 }} />
			</div>
		);
	}

	const addButton = isAdmin ? (
		<Button
			variant="solid"
			color="primary"
			size="sm"
			prefix={<Plus size={14} />}
			onClick={openAdd}
			testId="add-source"
		>
			Add source
		</Button>
	) : undefined;

	return (
		<section className={styles.tab}>
			{sources.length === 0 ? (
				<EmptyState
					title="No Prometheus sources yet"
					description="A source is a set of addresses whose metrics the collectors of the chosen clusters read."
					action={addButton}
				/>
			) : (
				<>
					<div className={styles.toolbar}>
						<Text>
							Open a source to check its targets and see the values that arrive.
						</Text>
						{addButton}
					</div>
					<div className={styles.tableWrap}>
						<table className={styles.table} data-testid="sources-table">
							<thead>
								<tr>
									<th>Source</th>
									<th>Clusters</th>
									<th>Targets</th>
									<th>State</th>
									<th>Samples</th>
									<th>Scrape time</th>
									<th>Last data</th>
									<th aria-label="Actions" />
								</tr>
							</thead>
							<tbody>
								{sources.map((source) => (
									<SourceRow
										key={source.id}
										source={source}
										clusters={clusters}
										isAdmin={isAdmin}
										onEdit={setEditing}
										onDelete={setDeleting}
									/>
								))}
							</tbody>
						</table>
					</div>
				</>
			)}

			{(isAdding || editing) && (
				<SourceFormDialog
					source={editing}
					clusters={clusters}
					secrets={secrets ?? []}
					onClose={closeForm}
				/>
			)}
			{deleting && (
				<ConfirmDialog
					title={`Delete ${deleting.name}`}
					description="The collectors stop reading these metrics after you apply the change to their clusters. Stored metrics stay."
					confirmText="Delete source"
					onConfirm={(): Promise<void> => remove(deleting.id)}
					onClose={(): void => setDeleting(null)}
					testId="delete-source"
				/>
			)}
		</section>
	);
}

export default SourcesTab;
