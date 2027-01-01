import { ToggleGroup } from '@signozhq/ui/toggle-group';
import { Typography } from '@signozhq/ui/typography';
import type { PipelineSignal } from 'api/collectors';
import ROUTES from 'constants/routes';
import { AppLink } from 'lib/router/AppLink';
import { parseAsStringLiteral, useQueryStates } from 'nuqs';

import { SIGNAL_TITLES } from '../../pipelines/constants';
import SignalPipelines from './SignalPipelines';

import styles from '../../Collectors.module.scss';

const SIGNAL_KEYS: PipelineSignal[] = ['logs', 'traces', 'metrics'];
const SIGNALS = SIGNAL_KEYS.map((value) => ({
	value,
	label: SIGNAL_TITLES[value],
}));

function PipelinesTab(): JSX.Element {
	const [{ signal }, setParams] = useQueryStates({
		signal: parseAsStringLiteral(SIGNAL_KEYS).withDefault('logs'),
		pipeline: { parse: String },
	});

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
						void setParams({
							signal: SIGNAL_KEYS.find((value) => value === next) ?? signal,
							pipeline: null,
						})
					}
					testId="pipelines-signal"
				/>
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
			</div>
			<SignalPipelines key={signal} signal={signal} />
		</section>
	);
}

export default PipelinesTab;
