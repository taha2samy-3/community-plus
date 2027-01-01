import { useState } from 'react';
import { AlertDialog } from '@signozhq/ui/alert-dialog';

import { getErrorMessage } from '../utils';
import ErrorCallout from './ErrorCallout';

interface ConfirmDialogProps {
	title: string;
	description: string;
	confirmText: string;
	onConfirm: () => Promise<unknown>;
	onClose: () => void;
	testId: string;
}

/** Stays open with the reason when the change fails. */
function ConfirmDialog({
	title,
	description,
	confirmText,
	onConfirm,
	onClose,
	testId,
}: ConfirmDialogProps): JSX.Element {
	const [error, setError] = useState<string | null>(null);

	const handleConfirm = async (): Promise<void> => {
		setError(null);
		try {
			await onConfirm();
			onClose();
		} catch (err) {
			setError(getErrorMessage(err, 'The change failed.'));
		}
	};

	return (
		<AlertDialog
			open
			title={title}
			color="danger"
			confirmText={confirmText}
			onConfirm={handleConfirm}
			onCancel={onClose}
			testId={testId}
		>
			{description}
			<ErrorCallout message={error} testId={`${testId}-error`} />
		</AlertDialog>
	);
}

export default ConfirmDialog;
