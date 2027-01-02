import { useState } from 'react';
import { Trash2 } from '@signozhq/icons';
import { Button } from '@signozhq/ui/button';
import { Dialog } from '@signozhq/ui/dialog';
import { Skeleton } from '@signozhq/ui/skeleton';
import { toast } from '@signozhq/ui/toast';
import { ToggleGroup } from '@signozhq/ui/toggle-group';
import {
	CollectorCluster,
	deleteCollectorInstance,
	restartCollector,
	SourceStatusWindow,
} from 'api/collectors';
import CodeBlock from 'components/CodeBlock/CodeBlock';
import { useSafeNavigate } from 'hooks/useSafeNavigate';

import { STATUS_WINDOWS } from '../../constants';
import {
	collectorName,
	describeCollector,
	formatBytes,
	formatCpu,
} from '../../fleet/roles';
import {
	useCluster,
	useCollectorMutation,
	useTelemetry,
} from '../../hooks/useCollectors';
import { tabLink } from '../../links';
import {
	formatCount,
	formatLabels,
	formatRelativeTime,
	getErrorMessage,
} from '../../utils';
import ConfirmDialog from '../ConfirmDialog';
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
	isAdmin?: boolean;
}

function CollectorPage({
	cluster,
	uid,
	isAdmin = false,
}: CollectorPageProps): JSX.Element {
	const { safeNavigate } = useSafeNavigate();
	const [window, setWindow] = useState<SourceStatusWindow>('1h');
	const [isYamlOpen, setIsYamlOpen] = useState(false);
	const [isRemoving, setIsRemoving] = useState(false);
	const { data: details, error } = useCluster(cluster.id);
	const { data: telemetry } = useTelemetry(window, { collector: uid });
	const { mutateAsync: removeInstance } = useCollectorMutation(() =>
		deleteCollectorInstance(cluster.id, uid),
	);
	const restart = useCollectorMutation(() => restartCollector(cluster.id, uid));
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
	const labelText =
		collector.labels && Object.keys(collector.labels).length > 0
			? formatLabels(collector.labels)
			: undefined;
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
		['Labels', labelText],
		[
			'Missing components',
			collector.missingComponents?.length
				? collector.missingComponents.join(', ')
				: undefined,
		],
		['First seen', formatRelativeTime(collector.firstSeenAt)],
		['Last contact', formatRelativeTime(collector.lastSeenAt)],
		['ID', collector.instanceUid],
	];

	const handleRestart = (): void => {
		restart.mutate(undefined, {
			onSuccess: () => {
				toast.success(`Restart requested for ${collectorName(collector)}`);
			},
			onError: (err) => {
				toast.danger(getErrorMessage(err, 'Could not send restart command.'), {
					action: { label: 'Dismiss' },
				});
			},
		});
	};

	return (
		<div className={shared.stack} data-testid="collector-page">
			<PageHeader
				backTo={tabLink('clusters')}
				backText="Collectors"
				title={collectorName(collector)}
				actions={
					<>
						<div className={shared.tagRow}>
							<StatusBadge status={describeCollector(collector)} />
							{collector.ephemeral && <span className={shared.tag}>Ephemeral</span>}
							{collector.drifted && (
								<span className={shared.tag} data-tone="warning">
									Drifted
								</span>
							)}
							{collector.incompatible && (
								<span className={shared.tag} data-tone="warning">
									Incompatible
								</span>
							)}
						</div>
						{collector.effectiveYaml && (
							<Button
								variant="ghost"
								color="secondary"
								size="sm"
								onClick={(): void => setIsYamlOpen(true)}
								testId="collector-effective-yaml"
							>
								View YAML
							</Button>
						)}
						{isAdmin && collector.state === 'connected' && (
							<Button
								variant="outlined"
								color="secondary"
								size="sm"
								loading={restart.isLoading}
								onClick={handleRestart}
								testId="collector-restart"
							>
								Restart
							</Button>
						)}
						{isAdmin && collector.state === 'disconnected' && (
							<Button
								variant="link"
								color="danger"
								size="sm"
								prefix={<Trash2 size={14} />}
								onClick={(): void => setIsRemoving(true)}
								testId="collector-remove"
							>
								Remove
							</Button>
						)}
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
			{isYamlOpen && collector.effectiveYaml && (
				<Dialog
					open
					title={`Effective YAML — ${collectorName(collector)}`}
					description="The configuration this collector is currently running. Secret values are never included."
					width="wide"
					onClose={(): void => setIsYamlOpen(false)}
					testId="collector-yaml-dialog"
				>
					<CodeBlock code={collector.effectiveYaml} language="yaml" />
				</Dialog>
			)}
			{isRemoving && (
				<ConfirmDialog
					title={`Remove ${collectorName(collector)}`}
					description={`Removes this disconnected collector from the cluster list now instead of waiting ${collector.ephemeral ? '15 minutes' : '7 days'}. If it reconnects later, it will appear again.`}
					confirmText="Remove collector"
					onConfirm={async (): Promise<void> => {
						await removeInstance(undefined);
						safeNavigate(tabLink('clusters'));
					}}
					onClose={(): void => setIsRemoving(false)}
					testId="remove-collector"
				/>
			)}
		</div>
	);
}

export default CollectorPage;
