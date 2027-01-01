import { TriangleAlert } from '@signozhq/icons';
import { Callout } from '@signozhq/ui/callout';
import type { VersionChange } from 'api/collectors';
import ROUTES from 'constants/routes';
import { AppLink } from 'lib/router/AppLink';

import { useAffectedAlerts } from '../../hooks/useAffectedAlerts';
import Text from '../Text';

import styles from '../../Collectors.module.scss';

interface AffectedAlertsProps {
	changes: VersionChange[];
}

function AffectedAlerts({ changes }: AffectedAlertsProps): JSX.Element {
	const { alerts, isChecking, isPartial } = useAffectedAlerts(changes);

	if (isChecking) {
		return <Text>Checking which alerts read these fields…</Text>;
	}
	const scope = isPartial ? 'the 50 newest alerts' : 'your alerts';
	if (alerts.length === 0) {
		return (
			<Text testId="no-affected-alerts">{`None of ${scope} read a field that changes here.`}</Text>
		);
	}
	return (
		<Callout
			color="warning"
			size="sm"
			icon={<TriangleAlert />}
			testId="affected-alerts"
		>
			<div className={styles.lines}>
				<span>These alerts read a field that changes here. Check them first.</span>
				{alerts.map(({ id, name, field }) => (
					<span key={id}>
						<AppLink
							to={`${ROUTES.ALERT_OVERVIEW}?ruleId=${id}`}
							className={styles.link}
						>
							{name}
						</AppLink>
						{` reads ${field}`}
					</span>
				))}
			</div>
		</Callout>
	);
}

export default AffectedAlerts;
