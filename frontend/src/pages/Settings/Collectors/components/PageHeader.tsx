import type { ReactNode } from 'react';
import { AppLink } from 'lib/router/AppLink';

import styles from '../Collectors.module.scss';

interface PageHeaderProps {
	backTo: string;
	backText: string;
	title: ReactNode;
	actions?: ReactNode;
}

function PageHeader({
	backTo,
	backText,
	title,
	actions,
}: PageHeaderProps): JSX.Element {
	return (
		<header className={styles.toolbar}>
			<h1 className={styles.title}>
				<AppLink to={backTo} className={styles.crumb} data-testid="page-back">
					{backText}
				</AppLink>
				<span className={styles.crumb} aria-hidden>
					/
				</span>
				<span>{title}</span>
			</h1>
			<div className={styles.actions}>{actions}</div>
		</header>
	);
}

export default PageHeader;
