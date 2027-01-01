import type { ReactNode } from 'react';

import Text from './Text';

import styles from '../Collectors.module.scss';

interface EmptyStateProps {
	title: string;
	description: string;
	action?: ReactNode;
}

function EmptyState({
	title,
	description,
	action,
}: EmptyStateProps): JSX.Element {
	return (
		<div className={styles.empty} data-testid="collectors-empty">
			<div className={styles.emptyText}>
				<Text strong color="main">
					{title}
				</Text>
				<Text>{description}</Text>
			</div>
			{action}
		</div>
	);
}

export default EmptyState;
