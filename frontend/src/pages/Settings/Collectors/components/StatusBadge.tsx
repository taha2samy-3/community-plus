import type { StatusView } from '../types';

import styles from '../Collectors.module.scss';

interface StatusBadgeProps {
	status: StatusView;
	testId?: string;
	title?: string;
}

function StatusBadge({ status, testId, title }: StatusBadgeProps): JSX.Element {
	return (
		<span
			className={styles.status}
			data-tone={status.color}
			data-testid={testId}
			title={title}
		>
			{status.label}
		</span>
	);
}

export default StatusBadge;
