import { ToggleGroup } from '@signozhq/ui/toggle-group';
import { Typography } from '@signozhq/ui/typography';
import ROUTES from 'constants/routes';
import { AppLink } from 'lib/router/AppLink';

import { SIGNAL_KEYS, usePageParams } from '../../hooks/usePageParams';
import { SIGNAL_TITLES } from '../../pipelines/constants';
import SignalPipelines from './SignalPipelines';

import styles from '../../Collectors.module.scss';

const SIGNALS = SIGNAL_KEYS.map((value) => ({
	value,
	label: SIGNAL_TITLES[value],
}));

interface PipelinesTabProps {
	hideApplyBar?: boolean;
}

function PipelinesTab({ hideApplyBar }: PipelinesTabProps): JSX.Element {
	const [{ signal }, setParams] = usePageParams();

	return (
		<section className={styles.tab} data-testid="pipelines-tab">
			<div className={styles.toolbar}>
				<ToggleGroup
					type="single"
					variant="outlined"
					color="secondary"
					size="sm"
					aria-label="Signal"
					items={SIGNALS}
					value={signal}
					onChange={(next): void =>
						setParams({ signal: next || signal, pipeline: null })
					}
					testId="pipelines-signal"
				/>
				{signal === 'logs' && (
					<AppLink to={ROUTES.LOGS_PIPELINES} data-testid="open-log-pipelines">
						<Typography
							as="span"
							variant="paragraph"
							size="base"
							weight="regular"
							color="primary"
							textOverflow="wrap"
						>
							Pipelines in SigNoz, for every log
						</Typography>
					</AppLink>
				)}
			</div>
			<SignalPipelines key={signal} signal={signal} hideApplyBar={hideApplyBar} />
		</section>
	);
}

export default PipelinesTab;
