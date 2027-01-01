import { useState } from 'react';
import { Info } from '@signozhq/icons';
import { Callout } from '@signozhq/ui/callout';
import { ToggleGroup } from '@signozhq/ui/toggle-group';
import { Typography } from '@signozhq/ui/typography';
import ROUTES from 'constants/routes';
import { AppLink } from 'lib/router/AppLink';

import MetricsPreview from './MetricsPreview';
import TracesPreview from './TracesPreview';

import styles from '../../Collectors.module.scss';

const SIGNALS = [
	{ value: 'metrics', label: 'Metrics' },
	{ value: 'traces', label: 'Traces' },
];

function ProcessingTab(): JSX.Element {
	const [signal, setSignal] = useState('metrics');

	return (
		<section className={styles.tab} data-testid="processing-tab">
			<Callout
				color="info"
				size="sm"
				icon={<Info />}
				testId="processing-preview-only"
			>
				This page only shows what rules would do to your data. Collectors do not run
				them yet: copy the YAML to use it in a collector that you manage yourself.
			</Callout>
			<div className={styles.toolbar}>
				<ToggleGroup
					type="single"
					variant="outlined"
					color="secondary"
					size="sm"
					aria-label="Signal"
					items={SIGNALS}
					value={signal}
					onChange={setSignal}
					testId="processing-signal"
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
						Logs have their own pipelines
					</Typography>
				</AppLink>
			</div>
			{signal === 'metrics' ? <MetricsPreview /> : <TracesPreview />}
		</section>
	);
}

export default ProcessingTab;
