import type { ReactNode } from 'react';
import { Typography } from '@signozhq/ui/typography';

interface TextProps {
	children: ReactNode;
	strong?: boolean;
	color?: 'main' | 'secondary' | 'danger';
	testId?: string;
}

function Text({
	children,
	strong = false,
	color = 'secondary',
	testId,
}: TextProps): JSX.Element {
	return (
		<Typography
			as="span"
			variant="paragraph"
			size="base"
			weight={strong ? 'medium' : 'regular'}
			color={color}
			textOverflow="wrap"
			testId={testId}
		>
			{children}
		</Typography>
	);
}

export default Text;
