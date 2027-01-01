import { Plus, X } from '@signozhq/icons';
import { Button } from '@signozhq/ui/button';

interface RowButtonProps {
	/** Adds a row with this label, or removes one without it. */
	add?: string;
	label: string;
	onClick: () => void;
	testId: string;
}

function RowButton({
	add,
	label,
	onClick,
	testId,
}: RowButtonProps): JSX.Element {
	return add ? (
		<Button
			variant="link"
			color="primary"
			size="sm"
			prefix={<Plus size={14} />}
			aria-label={label}
			onClick={onClick}
			testId={testId}
		>
			{add}
		</Button>
	) : (
		<Button
			variant="ghost"
			color="secondary"
			size="sm"
			icon
			aria-label={label}
			onClick={onClick}
			testId={testId}
		>
			<X size={14} />
		</Button>
	);
}

export default RowButton;
