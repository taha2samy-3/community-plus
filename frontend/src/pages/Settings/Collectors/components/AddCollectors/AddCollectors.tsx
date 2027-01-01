import { useState } from 'react';
import { TriangleAlert } from '@signozhq/icons';
import { Callout } from '@signozhq/ui/callout';
import type {
	CollectorCluster,
	CollectorClusterWithToken,
	CollectorSource,
} from 'api/collectors';

import type { Platform } from '../../install/command';
import { tabLink } from '../../links';
import PageHeader from '../PageHeader';
import Text from '../Text';
import InstallSteps from './InstallSteps';
import NewClusterForm from './NewClusterForm';
import PlatformPicker from './PlatformPicker';
import TokenField from './TokenField';

import styles from '../../Collectors.module.scss';

interface AddCollectorsProps {
	/** Undefined for a new one. */
	cluster?: CollectorCluster;
	sources: CollectorSource[];
}

/** From nothing to data that arrives, on one page. */
function AddCollectors({
	cluster: saved,
	sources,
}: AddCollectorsProps): JSX.Element {
	const [platform, setPlatform] = useState<Platform>('kubernetes');
	const [added, setAdded] = useState<CollectorClusterWithToken>();
	const [failed, setFailed] = useState<string[]>([]);
	const [token, setToken] = useState('');
	const cluster = saved ?? added;

	return (
		<div className={styles.stack} data-testid="add-collectors">
			<PageHeader
				backTo={tabLink('clusters')}
				backText="Collectors"
				title={saved ? `Add collectors to ${saved.name}` : 'Add collectors'}
			/>
			<div className={styles.columns}>
				<section className={styles.stack}>
					<h2 className={styles.heading}>Where they run</h2>
					<PlatformPicker value={platform} onChange={setPlatform} />
					{!cluster && (
						<NewClusterForm
							platform={platform}
							sources={sources}
							onAdded={(next, problems): void => {
								setAdded(next);
								setToken(next.token);
								setFailed(problems);
							}}
						/>
					)}
					{saved && <TokenField cluster={saved} token={token} onChange={setToken} />}
					{added && (
						<Callout
							color="warning"
							size="sm"
							icon={<TriangleAlert />}
							testId="install-token-warning"
						>
							{`${added.name} is ready. The command holds its token, which is shown only now. Keep a copy to add more collectors later.`}
						</Callout>
					)}
					{failed.length > 0 && (
						<Callout
							color="danger"
							size="sm"
							icon={<TriangleAlert />}
							testId="install-failed-sources"
						>
							{`These could not be added: ${failed.join(', ')}. Add them in Sources, and then apply.`}
						</Callout>
					)}
				</section>
				<section className={styles.stack}>
					{cluster ? (
						<InstallSteps
							key={cluster.id}
							clusterId={cluster.id}
							platform={platform}
							token={token}
						/>
					) : (
						<Text testId="install-waits">
							The command shows up here. It installs the collectors, connects them to
							SigNoz, and keeps data on disk while SigNoz cannot be reached.
						</Text>
					)}
				</section>
			</div>
		</div>
	);
}

export default AddCollectors;
