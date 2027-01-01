import { useState } from 'react';
import { ChevronDown, ChevronRight } from '@signozhq/icons';
import { Button } from '@signozhq/ui/button';
import type { CollectorUsage } from 'api/collectors';

import type { CollectorGroup } from '../../fleet/roles';
import { formatBytes, formatCpu } from '../../fleet/roles';
import { formatCount } from '../../utils';
import StatusBadge from '../StatusBadge';
import CollectorRow from './CollectorRow';

import styles from '../../Collectors.module.scss';

interface CollectorGroupRowsProps {
	group: CollectorGroup;
	usages: CollectorUsage[];
	/** Opens it, so that what was searched for is seen. */
	isSearching: boolean;
}

/** One row for all collectors with the same work, which opens to show each. */
function CollectorGroupRows({
	group: { role, title, help, collectors },
	usages,
	isSearching,
}: CollectorGroupRowsProps): JSX.Element {
	const [isOpened, setIsOpened] = useState(false);
	const isOpen = isOpened || isSearching;
	const usageOf = (uid: string): CollectorUsage | undefined =>
		usages.find(({ instanceUid }) => instanceUid === uid);
	const connected = collectors.filter(
		({ state }) => state !== 'disconnected',
	).length;
	const known = collectors
		.map(({ instanceUid }) => usageOf(instanceUid))
		.filter((usage): usage is CollectorUsage => usage !== undefined);
	const sum = (read: (usage: CollectorUsage) => number): number =>
		known.reduce((total, usage) => total + read(usage), 0);

	const rows = collectors.map((collector) => (
		<CollectorRow
			key={collector.id}
			collector={collector}
			usage={usageOf(collector.instanceUid)}
			isInGroup={role !== ''}
		/>
	));
	if (!role) {
		return <>{rows}</>;
	}

	return (
		<>
			<tr data-testid={`group-${role}`}>
				<td>
					<Button
						variant="ghost"
						color="secondary"
						size="sm"
						prefix={isOpen ? <ChevronDown size={14} /> : <ChevronRight size={14} />}
						aria-expanded={isOpen}
						onClick={(): void => setIsOpened(!isOpen)}
						testId={`group-toggle-${role}`}
					>
						{title}
					</Button>
				</td>
				<td>
					<StatusBadge
						status={{
							label: `${connected} of ${collectors.length} connected`,
							color: connected < collectors.length ? 'danger' : 'success',
						}}
					/>
				</td>
				<td className={styles.soft}>{help}</td>
				<td />
				<td className={styles.numericEnd}>
					{known.length > 0 ? formatCount(sum(({ sent }) => sent)) : '-'}
				</td>
				<td className={styles.numericEnd}>
					{known.length > 0 ? formatCpu(sum(({ cpu }) => cpu)) : '-'}
				</td>
				<td className={styles.numericEnd}>
					{known.length > 0
						? formatBytes(sum(({ memoryBytes }) => memoryBytes))
						: '-'}
				</td>
				<td />
			</tr>
			{isOpen && rows}
		</>
	);
}

export default CollectorGroupRows;
