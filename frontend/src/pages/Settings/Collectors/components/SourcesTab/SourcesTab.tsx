import { useCallback, useMemo, useState } from 'react';
import { Plus } from '@signozhq/icons';
import { Button } from '@signozhq/ui/button';
import { Input } from '@signozhq/ui/input';
import { Skeleton } from '@signozhq/ui/skeleton';
import {
	CollectorCluster,
	CollectorSecret,
	CollectorSource,
	deleteSource,
} from 'api/collectors';

import { useCollectorMutation } from '../../hooks/useCollectors';
import { matchesSourceFilter } from '../../sources/filter';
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
	const [search, setSearch] = useState('');
	const [isAdding, setIsAdding] = useState(false);
	const [editing, setEditing] = useState<CollectorSource | null>(null);
	const [duplicating, setDuplicating] = useState<CollectorSource | null>(null);
	const [deleting, setDeleting] = useState<CollectorSource | null>(null);
	const { mutateAsync: remove } = useCollectorMutation(deleteSource);

	const openAdd = useCallback((): void => setIsAdding(true), []);
	const closeForm = useCallback((): void => {
		setIsAdding(false);
		setEditing(null);
		setDuplicating(null);
	}, []);

	const takenNames = useMemo(
		() => (sources ?? []).map(({ name }) => name),
		[sources],
	);
	const filteredSources = useMemo(() => {
		if (!sources || !clusters) {
			return [];
		}
		if (!search.trim()) {
			return sources;
		}
		return sources.filter((source) =>
			matchesSourceFilter(source, clusters, search),
		);
	}, [clusters, search, sources]);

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
					title="No sources yet"
					description="Choose what the collectors read: a Prometheus endpoint, log files, pods, machines or databases. Apps can send their data to the collectors without a source."
					action={addButton}
				/>
			) : (
				<>
					<div className={styles.toolbar}>
						<Text>Open a source to see what arrives from it.</Text>
						<div className={styles.actions}>
							<Input
								aria-label="Filter sources"
								placeholder="Name, cluster:prod, kind:postgresql, state:on"
								value={search}
								onChange={(event): void => setSearch(event.target.value)}
								testId="search-sources"
							/>
							{addButton}
						</div>
					</div>
					{filteredSources.length === 0 ? (
						<Text testId="sources-filter-empty">No sources match that filter.</Text>
					) : (
						<div className={styles.tableWrap}>
							<table className={styles.table} data-testid="sources-table">
								<thead>
									<tr>
										<th>Source</th>
										<th>Clusters</th>
										<th>Kind</th>
										<th>Reads</th>
										<th>State</th>
										<th>Records</th>
										<th>Read time</th>
										<th>Last data</th>
										<th aria-label="Actions" />
									</tr>
								</thead>
								<tbody>
									{filteredSources.map((source) => (
										<SourceRow
											key={source.id}
											source={source}
											clusters={clusters}
											isAdmin={isAdmin}
											onEdit={setEditing}
											onDuplicate={setDuplicating}
											onDelete={setDeleting}
										/>
									))}
								</tbody>
							</table>
						</div>
					)}
				</>
			)}

			{(isAdding || editing || duplicating) && (
				<SourceFormDialog
					source={editing}
					duplicateFrom={duplicating}
					takenNames={takenNames}
					clusters={clusters}
					secrets={secrets ?? []}
					onClose={closeForm}
				/>
			)}
			{deleting && (
				<ConfirmDialog
					title={`Delete ${deleting.name}`}
					description="The collectors stop reading it after you apply the change to their clusters. Stored data stays."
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
