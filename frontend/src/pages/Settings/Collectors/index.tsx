import { useCallback, useMemo } from 'react';
import { CircleAlert } from '@signozhq/icons';
import { Callout } from '@signozhq/ui/callout';
import { Tabs } from '@signozhq/ui/tabs';
import { Typography } from '@signozhq/ui/typography';
import { parseAsStringLiteral, useQueryState } from 'nuqs';
import { useAppContext } from 'providers/App/App';
import { USER_ROLES } from 'types/roles';

import ClustersTab from './components/ClustersTab/ClustersTab';
import PipelinesTab from './components/PipelinesTab/PipelinesTab';
import SettingsTransfer from './components/SettingsTransfer/SettingsTransfer';
import SecretsTab from './components/SecretsTab/SecretsTab';
import SourcesTab from './components/SourcesTab/SourcesTab';
import { COLLECTORS_TABS } from './constants';
import { useClusters, useSecrets, useSources } from './hooks/useCollectors';
import { getErrorMessage } from './utils';

import styles from './Collectors.module.scss';

function CollectorsPage(): JSX.Element {
	const { user } = useAppContext();
	const isAdmin = user.role === USER_ROLES.ADMIN;
	const [tab, setTab] = useQueryState(
		'tab',
		parseAsStringLiteral(COLLECTORS_TABS).withDefault('clusters'),
	);
	const clustersQuery = useClusters();
	const sourcesQuery = useSources();
	const secretsQuery = useSecrets(isAdmin);
	const clusters = clustersQuery.data;
	const sources = sourcesQuery.data;
	const secrets = secretsQuery.data;

	const handleTabChange = useCallback(
		(key: string): void => {
			const next = COLLECTORS_TABS.find((item) => item === key);
			void setTab(next ?? null);
		},
		[setTab],
	);

	const items = useMemo(() => {
		const all = [
			{
				key: 'clusters',
				label: 'Clusters',
				children: <ClustersTab clusters={clusters} isAdmin={isAdmin} />,
			},
			{
				key: 'sources',
				label: 'Sources',
				children: (
					<SourcesTab
						sources={sources}
						clusters={clusters}
						secrets={secrets}
						isAdmin={isAdmin}
					/>
				),
			},
			{
				key: 'pipelines',
				label: 'Pipelines',
				children: <PipelinesTab />,
			},
		];
		if (isAdmin) {
			all.push({
				key: 'secrets',
				label: 'Secrets',
				children: <SecretsTab secrets={secrets} />,
			});
		}
		return all;
	}, [clusters, sources, secrets, isAdmin]);

	const error = clustersQuery.error ?? sourcesQuery.error ?? secretsQuery.error;

	return (
		<div className={styles.page} data-testid="collectors-page">
			<header className={styles.header}>
				<Typography
					as="h1"
					variant="label"
					size="large"
					weight="medium"
					color="main"
					textOverflow="wrap"
				>
					Collectors
				</Typography>
				<Typography
					as="p"
					variant="paragraph"
					size="base"
					weight="regular"
					color="secondary"
					textOverflow="wrap"
				>
					Control the OpenTelemetry collectors in your clusters: what they collect,
					which credentials they use, and which version of the settings they run.
				</Typography>
				{isAdmin && <SettingsTransfer />}
			</header>

			{Boolean(error) && (
				<Callout
					color="danger"
					size="sm"
					icon={<CircleAlert />}
					testId="collectors-error"
				>
					{getErrorMessage(error, 'The collector settings could not be loaded.')}
				</Callout>
			)}

			<Tabs
				variant="primary"
				orientation="horizontal"
				alignment="start"
				noTabContentPadding
				value={!isAdmin && tab === 'secrets' ? 'clusters' : tab}
				onChange={handleTabChange}
				items={items}
				testId="collectors-tabs"
			/>
		</div>
	);
}

export default CollectorsPage;
