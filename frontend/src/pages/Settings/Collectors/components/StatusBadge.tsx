import { Badge } from '@signozhq/ui/badge';

import type { StatusView } from '../types';

interface StatusBadgeProps {
	status: StatusView;
	testId?: string;
}

function StatusBadge({ status, testId }: StatusBadgeProps): JSX.Element {
	return (
		<Badge
			color={status.color}
			variant="outlined"
			textTransform="none"
			testId={testId}
		>
			{status.label}
		</Badge>
	);
}

export default StatusBadge;
