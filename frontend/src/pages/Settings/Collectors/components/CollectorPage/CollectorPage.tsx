import { useState } from 'react';
import { Skeleton } from '@signozhq/ui/skeleton';
import { ToggleGroup } from '@signozhq/ui/toggle-group';
import type { CollectorCluster, SourceStatusWindow } from 'api/collectors';

import { STATUS_WINDOWS } from '../../constants';
import {
	collectorName,
	describeCollector,
	formatBytes,
	formatCpu,
} from '../../fleet/roles';
import { useCluster, useTelemetry } from '../../hooks/useCollectors';
import { tabLink } from '../../links';
import { formatCount, formatRelativeTime, getErrorMessage } from '../../utils';
import ErrorCallout from '../ErrorCallout';
import PageHeader from '../PageHeader';
import StatusBadge from '../StatusBadge';
import Text from '../Text';
import SourcesRead from './SourcesRead';
import UsageNumber from './UsageNumber';

import shared from '../../Collectors.module.scss';
import styles from './CollectorPage.module.scss';

const WINDOW_ITEMS = STATUS_WINDOWS.map((value) => ({ value, label: value }));
const ROLE_TEXTS: Record<string, string> = {
	standalone: 'Reads its machine and the addresses of the cluster',
	machine: 'Reads only its machine',
	node: 'Reads its node',
	gateway: 'Takes the data of apps and runs pipelines',
	cluster: 'Reads what the cluster has only once',
};

interface CollectorPageProps {
	cluster: CollectorCluster;
	uid: string;
}

function CollectorPage({ cluster, uid }: CollectorPageProps): JSX.Element {
	const [window, setWindow] = useState<SourceStatusWindow>('1h');
	const { data: details, error } = useCluster(cluster.id);
	const { data: telemetry } = useTelemetry(window, { collector: uid });
	const collector = details?.collectors?.find(
		({ instanceUid }) => instanceUid === uid,
	);

	if (!collector) {
		return (
			<div className={shared.stack}>
				<PageHeader
					backTo={tabLink('clusters')}
					backText="Collectors"
					title={cluster.name}
				/>
				{details || error ? (
					<ErrorCallout
						message={
							error
								? getErrorMessage(error, 'The collector could not be loaded.')
								: 'This collector is not in the cluster any more.'
						}
						testId="collector-error"
					/>
				) : (
					<Skeleton active paragraph={{ rows: 5 }} />
				)}
			</div>
		);
	}

	const usage = telemetry?.collectors.find(
		({ instanceUid }) => instanceUid === uid,
	);
	const { role, os, osDetails, arch, address, distribution, node, pod } =
		collector.details;
	const facts: [string, string | undefined][] = [
		['Cluster', cluster.name],
		['Work', role && ROLE_TEXTS[role]],
		[
			'Settings',
			collector.configVersion > 0
				? `Version ${collector.configVersion}`
				: 'None of the versions',
		],
		['Program', [distribution, collector.version].filter(Boolean).join(' ')],
		['System', [osDetails || os, arch].filter(Boolean).join(', ')],
		['Address', address],
		['Node', node],
		['Pod', pod],
		['First seen', formatRelativeTime(collector.firstSeenAt)],
		['Last contact', formatRelativeTime(collector.lastSeenAt)],
		['ID', collector.instanceUid],
	];

	return (
		<div className={shared.stack} data-testid="collector-page">
			<PageHeader
				backTo={tabLink('clusters')}
				backText="Collectors"
				title={collectorName(collector)}
				actions={
					<>
						<StatusBadge status={describeCollector(collector)} />
						<ToggleGroup
							type="single"
							variant="outlined"
							color="secondary"
							size="sm"
							aria-label="Time range"
							items={WINDOW_ITEMS}
							value={window}
							onChange={(next): void =>
								setWindow(STATUS_WINDOWS.find((item) => item === next) ?? window)
							}
							testId="collector-window"
						/>
					</>
				}
			/>
			<ErrorCallout
				message={
					collector.configError || collector.lastError || telemetry?.error || null
				}
				testId="collector-problem"
			/>
			<div className={styles.numbers}>
				<UsageNumber title="Sent" value={usage ? formatCount(usage.sent) : '-'} />
				<UsageNumber
					title="Could not send"
					value={usage ? formatCount(usage.failed) : '-'}
				/>
				<UsageNumber
					title="Waiting on disk"
					value={
						usage
							? `${formatBytes(usage.queueBytes)} of ${formatBytes(usage.queueCapacity)}`
							: '-'
					}
				/>
				<UsageNumber
					title="CPU"
					value={usage ? formatCpu(usage.cpu) : '-'}
					points={usage?.cpuPoints}
				/>
				<UsageNumber
					title="Memory"
					value={usage ? formatBytes(usage.memoryBytes) : '-'}
					points={usage?.memoryPoints}
				/>
			</div>
			<div className={shared.columns}>
				<section className={shared.section}>
					<h2 className={shared.heading}>What arrives</h2>
					<SourcesRead sources={telemetry?.sources ?? []} />
				</section>
				<section className={shared.section}>
					<h2 className={shared.heading}>About it</h2>
					<dl className={styles.facts}>
						{facts
							.filter(([, value]) => value)
							.map(([name, value]) => (
								<div key={name} className={shared.contents}>
									<dt>{name}</dt>
									<dd>{value}</dd>
								</div>
							))}
					</dl>
					{!role && <Text>It did not tell more about itself yet.</Text>}
				</section>
			</div>
		</div>
	);
}

export default CollectorPage;
