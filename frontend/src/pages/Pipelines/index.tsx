import { useEffect, useMemo } from 'react';
import { useTranslation } from 'react-i18next';
import { useQuery } from 'react-query';
import * as Sentry from '@sentry/react';
import type { TabsProps } from 'antd';
import { Tabs } from 'antd';
import getPipeline from 'api/pipeline/get';
import Spinner from 'components/Spinner';
import ChangeHistory from 'container/PipelinePage/Layouts/ChangeHistory';
import PipelinePage from 'container/PipelinePage/Layouts/Pipeline';
import { useNotifications } from 'hooks/useNotifications';
import ErrorBoundaryFallback from 'pages/ErrorBoundaryFallback/ErrorBoundaryFallback';
import SignalPipelines from 'pages/Settings/Collectors/components/PipelinesTab/SignalPipelines';
import Text from 'pages/Settings/Collectors/components/Text';
import { usePageParams } from 'pages/Settings/Collectors/hooks/usePageParams';
import { SuccessResponse } from 'types/api';
import { Pipeline } from 'types/api/pipeline/def';

import './Pipelines.styles.scss';

const FAST_REFRESH_FOR_MS = 5 * 60_000;

const pipelineRefetchInterval = (
	pipelineResponse: SuccessResponse<Pipeline> | undefined,
): number | false => {
	// Refetch pipeline data periodically if deployment of
	// its latest changes is not complete yet.
	const latestVersion = pipelineResponse?.payload?.history?.[0];
	const isLatestDeploymentFinished = ['DEPLOYED', 'FAILED'].includes(
		latestVersion?.deployStatus || '',
	);
	if (latestVersion && !isLatestDeploymentFinished) {
		// A version can stay unfinished for good, such as when no collector connects.
		const age = Date.now() - new Date(latestVersion.createdAt).getTime();
		return age > FAST_REFRESH_FOR_MS ? 60_000 : 3000;
	}
	return false;
};

function Pipelines(): JSX.Element {
	const { t } = useTranslation('common');
	const { notifications } = useNotifications();
	const [{ pipeline: openPipeline }] = usePageParams();
	const {
		isLoading,
		data: pipelineData,
		isError,
		refetch: refetchPipelineLists,
	} = useQuery(['version', 'latest', 'pipeline'], {
		queryFn: () =>
			getPipeline({
				version: 'latest',
			}),
		refetchInterval: pipelineRefetchInterval,
	});

	const tabItems: TabsProps['items'] = useMemo(
		() => [
			{
				key: 'pipelines',
				label: `Pipelines`,
				children: (
					<div className="pipeline-tabs-list">
						<SignalPipelines signal="logs" />
						<section
							className="pipeline-tabs-signoz"
							hidden={openPipeline !== null}
							data-testid="signoz-pipelines"
						>
							<Text strong color="main">
								In SigNoz
							</Text>
							<Text>
								These run next, on every log that reaches SigNoz. Changes start when you
								save them.
							</Text>
							<PipelinePage
								refetchPipelineLists={refetchPipelineLists}
								pipelineData={pipelineData?.payload as Pipeline}
							/>
						</section>
					</div>
				),
			},
			{
				key: 'change-history',
				label: `Change History`,
				children: (
					<ChangeHistory pipelineData={pipelineData?.payload as Pipeline} />
				),
			},
		],
		[openPipeline, pipelineData?.payload, refetchPipelineLists],
	);

	useEffect(() => {
		if (pipelineData?.error && isError) {
			notifications.error({
				message: pipelineData?.error || t('something_went_wrong'),
			});
		}
	}, [isError, notifications, pipelineData?.error, t]);

	if (isLoading) {
		return <Spinner height="75vh" tip="Loading Pipelines..." />;
	}

	return (
		<Sentry.ErrorBoundary fallback={<ErrorBoundaryFallback />}>
			<Tabs
				className="pipeline-tabs"
				defaultActiveKey="pipelines"
				items={tabItems}
			/>
		</Sentry.ErrorBoundary>
	);
}

export default Pipelines;
