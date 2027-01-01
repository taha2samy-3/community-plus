import { AlertDialog } from '@signozhq/ui/alert-dialog';

interface LeaveDialogProps {
	open: boolean;
	onLeave: () => void;
	onStay: () => void;
}

function LeaveDialog({ open, onLeave, onStay }: LeaveDialogProps): JSX.Element {
	return (
		<AlertDialog
			open={open}
			title="Leave without saving"
			color="danger"
			confirmText="Leave"
			cancelText="Keep editing"
			onConfirm={onLeave}
			onCancel={onStay}
			testId="leave-pipeline"
		>
			The changes to this pipeline are lost.
		</AlertDialog>
	);
}

export default LeaveDialog;
