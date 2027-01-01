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

function AffectedAlerts({ changes }: AffectedAlertsProps): JSX.Element | null {
	const { alerts, isNeeded, isChecking, isPartial, hasMore, hasFailed } =
		useAffectedAlerts(changes);

	if (!isNeeded) {
		return null;
	}
	if (isChecking) {
		return <Text>Checking which alerts read these fields…</Text>;
	}
	const scope = isPartial ? 'the 50 newest alerts' : 'your alerts';
	let limit = '';
	if (hasFailed) {
		limit = 'Some alerts could not be loaded, so they were not checked.';
	} else if (hasMore) {
		limit =
			'Some steps change fields that only the data shows, so check the alerts that read such fields yourself.';
	}
	if (alerts.length === 0 && limit) {
		return <Text testId="unknown-alerts">{limit}</Text>;
	}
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
				{limit && <span>{limit}</span>}
			</div>
		</Callout>
	);
}

export default AffectedAlerts;
