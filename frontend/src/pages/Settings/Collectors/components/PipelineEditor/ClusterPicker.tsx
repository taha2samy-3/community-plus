import { ChevronDown } from '@signozhq/icons';
import { Button } from '@signozhq/ui/button';
import { Checkbox } from '@signozhq/ui/checkbox';
import { Popover } from '@signozhq/ui/popover';
import type { CollectorCluster } from 'api/collectors';

import styles from '../../Collectors.module.scss';

interface ClusterPickerProps {
	clusters: CollectorCluster[];
	allClusters: boolean;
	clusterIds: string[];
	onChange: (patch: { allClusters?: boolean; clusterIds?: string[] }) => void;
}

/** Where a pipeline runs. */
function ClusterPicker({
	clusters,
	allClusters,
	clusterIds,
	onChange,
}: ClusterPickerProps): JSX.Element {
	const chosen = clusters.filter(({ id }) => clusterIds.includes(id));
	let title = 'Choose clusters';
	if (allClusters) {
		title = 'All clusters';
	} else if (chosen.length > 2) {
		title = `${chosen.length} clusters`;
	} else if (chosen.length > 0) {
		title = chosen.map(({ name }) => name).join(', ');
	}

	return (
		<Popover
			align="start"
			side="bottom"
			nativeButton
			trigger={
				<Button
					variant="ghost"
					color="secondary"
					size="sm"
					suffix={<ChevronDown size={14} />}
					testId="pipeline-clusters"
				>
					{title}
				</Button>
			}
		>
			<div className={styles.stack}>
				<Checkbox
					color="primary"
					value={allClusters}
					onChange={(isOn): void => onChange({ allClusters: isOn === true })}
					testId="pipeline-all-clusters"
				>
					All clusters, also new ones
				</Checkbox>
				{!allClusters &&
					clusters.map(({ id, name }) => (
						<Checkbox
							key={id}
							color="primary"
							value={clusterIds.includes(id)}
							onChange={(isOn): void =>
								onChange({
									clusterIds: isOn
										? [...clusterIds, id]
										: clusterIds.filter((item) => item !== id),
								})
							}
							testId={`pipeline-in-${name}`}
						>
							{name}
						</Checkbox>
					))}
			</div>
		</Popover>
	);
}

export default ClusterPicker;
