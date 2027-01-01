import type { StatusView } from '../types';

import styles from '../Collectors.module.scss';

interface StatusBadgeProps {
	status: StatusView;
	testId?: string;
}

function StatusBadge({ status, testId }: StatusBadgeProps): JSX.Element {
	return (
		<span className={styles.status} data-tone={status.color} data-testid={testId}>
			{status.label}
		</span>
	);
}

export default StatusBadge;
