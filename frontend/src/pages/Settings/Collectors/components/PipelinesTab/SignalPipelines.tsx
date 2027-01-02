import { useState } from 'react';
import { Plus } from '@signozhq/icons';
import { Button } from '@signozhq/ui/button';
import { Skeleton } from '@signozhq/ui/skeleton';
import {
	CollectorPipeline,
	deletePipeline,
	PipelineSignal,
	reorderPipelines,
} from 'api/collectors';
import { AppLink } from 'lib/router/AppLink';
import { useAppContext } from 'providers/App/App';
import { USER_ROLES } from 'types/roles';

import { PIPELINE_ORDER } from '../../constants';
import {
	useClusters,
	useCollectorMutation,
	usePipelines,
	useTelemetry,
} from '../../hooks/useCollectors';
import { usePageParams } from '../../hooks/usePageParams';
import { tabLink } from '../../links';
import { getErrorMessage } from '../../utils';
import ConfirmDialog from '../ConfirmDialog';
import EmptyState from '../EmptyState';
import ErrorCallout from '../ErrorCallout';
import MovePipelines from '../MovePipelines/MovePipelines';
import PipelineEditor from '../PipelineEditor/PipelineEditor';
import SettingsTransfer from '../SettingsTransfer/SettingsTransfer';
import Text from '../Text';
import ApplyBar from './ApplyBar';
import PipelineRow from './PipelineRow';

import styles from '../../Collectors.module.scss';

interface SignalPipelinesProps {
	signal: PipelineSignal;
	hideApplyBar?: boolean;
}

/** The saved pipelines of one signal, and what became of them in each cluster. */
function SignalPipelines({
	signal,
	hideApplyBar = false,
}: SignalPipelinesProps): JSX.Element {
	const { user } = useAppContext();
	const isAdmin = user.role === USER_ROLES.ADMIN;
	const [{ pipeline: openId }, setParams] = usePageParams();
	const [deleting, setDeleting] = useState<CollectorPipeline | null>(null);
	const { data: clusters, error: clustersError } = useClusters();
	const { data: pipelines, error: pipelinesError } = usePipelines(signal);
	const { data: telemetry } = useTelemetry('1h');
	const { mutateAsync: remove } = useCollectorMutation(deletePipeline);
	const {
		mutate: reorder,
		isLoading: isMoving,
		error: moveError,
	} = useCollectorMutation((ids: string[]) => reorderPipelines(signal, ids));

	const error = pipelinesError ?? clustersError ?? moveError;
	const errorCallout = (
		<ErrorCallout
			message={
				error ? getErrorMessage(error, 'The pipelines could not be loaded.') : null
			}
			testId="pipelines-error"
		/>
	);

	if (!pipelines || !clusters) {
		return error ? errorCallout : <Skeleton active paragraph={{ rows: 4 }} />;
	}

	const open = pipelines.find(({ id }) => id === openId) ?? null;
	if (open || openId === 'new') {
		return (
			<PipelineEditor
				key={openId}
				signal={signal}
				pipeline={open}
				clusters={clusters}
				isAdmin={isAdmin}
				onClose={(): void => setParams({ pipeline: null })}
			/>
		);
	}

	const move = (index: number, by: number): void => {
		const ids = pipelines.map(({ id }) => id);
		[ids[index], ids[index + by]] = [ids[index + by], ids[index]];
		reorder(ids);
	};

	const addButton = (
		<Button
			variant="solid"
			color="primary"
			size="sm"
			prefix={isAdmin ? <Plus size={14} /> : undefined}
			onClick={(): void => setParams({ pipeline: 'new' }, { push: true })}
			testId="add-pipeline"
		>
			{isAdmin ? 'Add pipeline' : 'Try one'}
		</Button>
	);

	return (
		<div className={styles.stack} data-testid={`${signal}-pipelines`}>
			{errorCallout}
			<ApplyBar
				clusters={clusters}
				isAdmin={isAdmin}
				fromTab="pipelines"
				showPendingChanges={!hideApplyBar}
			/>
			{signal === 'metrics' && (
				<Text>
					Pipelines change metrics that collectors already receive. To read metrics
					from an endpoint, add it in{' '}
					<AppLink
						to={tabLink('sources')}
						className={styles.link}
						data-testid="open-sources"
					>
						Sources
					</AppLink>
					.
				</Text>
			)}
			{signal === 'logs' && (
				<div className={styles.section}>
					<Text strong color="main">
						In your clusters
					</Text>
					<Text>
						These run first, in your collectors, before logs are sent. Changes start
						when you apply them to a cluster.
					</Text>
				</div>
			)}
			{pipelines.length === 0 ? (
				<EmptyState
					title={`No ${signal} pipelines yet`}
					description={`A pipeline changes or drops ${signal} in your collectors, before they are stored. You see the result on your own data before you save it.`}
					action={
						<div className={styles.actions}>
							{addButton}
							{isAdmin && signal === 'logs' && (
								<MovePipelines clusters={clusters} here={pipelines} />
							)}
							{isAdmin && <SettingsTransfer signal={signal} canExport={false} />}
						</div>
					}
				/>
			) : (
				<>
					<div className={styles.toolbar}>
						<Text>{PIPELINE_ORDER[signal]}</Text>
						<div className={styles.actions}>
							{isAdmin && signal === 'logs' && (
								<MovePipelines clusters={clusters} here={pipelines} />
							)}
							{isAdmin && <SettingsTransfer signal={signal} />}
							{addButton}
						</div>
					</div>
					<div className={styles.tableWrap}>
						<table className={styles.table} data-testid="pipelines-table">
							<thead>
								<tr>
									<th>Order</th>
									<th>Pipeline</th>
									<th>Filter</th>
									<th>Steps</th>
									<th>Dropped in 1h</th>
									<th>Clusters</th>
									<th>On</th>
									<th aria-label="Actions" />
								</tr>
							</thead>
							<tbody>
								{pipelines.map((pipeline, index) => (
									<PipelineRow
										key={pipeline.id}
										pipeline={pipeline}
										dropped={
											telemetry?.pipelines.find(({ id }) => id === pipeline.id)?.dropped
										}
										position={index + 1}
										isLast={index === pipelines.length - 1}
										isAdmin={isAdmin}
										isMoving={isMoving}
										onMove={(by): void => move(index, by)}
										onOpen={(): void =>
											setParams({ pipeline: pipeline.id }, { push: true })
										}
										onDelete={(): void => setDeleting(pipeline)}
									/>
								))}
							</tbody>
						</table>
					</div>
				</>
			)}
			{deleting && (
				<ConfirmDialog
					title={`Delete ${deleting.name}`}
					description="The collectors run it until you apply the change to their clusters."
					confirmText="Delete pipeline"
					onConfirm={(): Promise<void> => remove(deleting.id)}
					onClose={(): void => setDeleting(null)}
					testId="delete-pipeline"
				/>
			)}
		</div>
	);
}

export default SignalPipelines;
