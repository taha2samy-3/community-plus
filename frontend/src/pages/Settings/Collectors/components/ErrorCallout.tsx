import { CircleAlert } from '@signozhq/icons';
import { Callout } from '@signozhq/ui/callout';

interface ErrorCalloutProps {
	message: string | null | undefined;
	testId: string;
}

function ErrorCallout({
	message,
	testId,
}: ErrorCalloutProps): JSX.Element | null {
	if (!message) {
		return null;
	}
	return (
		<Callout color="danger" size="sm" icon={<CircleAlert />} testId={testId}>
			{message}
		</Callout>
	);
}

export default ErrorCallout;
