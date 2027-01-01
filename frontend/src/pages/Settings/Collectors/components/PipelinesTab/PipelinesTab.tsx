import { useState } from 'react';
import { ToggleGroup } from '@signozhq/ui/toggle-group';
import { Typography } from '@signozhq/ui/typography';
import type { PipelineSignal } from 'api/collectors';
import ROUTES from 'constants/routes';
import { AppLink } from 'lib/router/AppLink';

import SignalPipelines from './SignalPipelines';

import styles from '../../Collectors.module.scss';

const SIGNALS: { value: PipelineSignal; label: string }[] = [
	{ value: 'metrics', label: 'Metrics' },
	{ value: 'traces', label: 'Traces' },
	{ value: 'logs', label: 'Logs' },
];

function PipelinesTab(): JSX.Element {
	const [signal, setSignal] = useState<PipelineSignal>('metrics');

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
						setSignal(SIGNALS.find(({ value }) => value === next)?.value ?? signal)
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
						Split and edit log fields in Logs → Pipelines
					</Typography>
				</AppLink>
			</div>
			<SignalPipelines key={signal} signal={signal} />
		</section>
	);
}

export default PipelinesTab;
