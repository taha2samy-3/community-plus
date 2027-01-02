import { useState } from 'react';
import { Dialog } from '@signozhq/ui/dialog';
import { InputField } from '@signozhq/ui/input';
import {
	CollectorSnapshot,
	createSnapshot,
	PipelineSignal,
	PreviewRecord,
} from 'api/collectors';

import { getErrorMessage } from '../../utils';
import ErrorCallout from '../ErrorCallout';
import FormFooter from '../FormFooter';

import collectorStyles from '../../Collectors.module.scss';

interface SaveSnapshotDialogProps {
	signal: PipelineSignal;
	samples: PreviewRecord[];
	onSaved: (snapshot: CollectorSnapshot) => void;
	onClose: () => void;
}

function SaveSnapshotDialog({
	signal,
	samples,
	onSaved,
	onClose,
}: SaveSnapshotDialogProps): JSX.Element {
	const [name, setName] = useState('');
	const [isSaving, setIsSaving] = useState(false);
	const [error, setError] = useState<string | null>(null);

	const trimmed = name.trim();
	const missing = !trimmed ? 'Enter a snapshot name' : null;

	const handleSave = async (): Promise<void> => {
		if (!trimmed) {
			return;
		}
		setIsSaving(true);
		setError(null);
		try {
			const created = await createSnapshot({ signal, name: trimmed, samples });
			onSaved(created);
			onClose();
		} catch (err) {
			setError(getErrorMessage(err, 'The snapshot could not be saved.'));
		} finally {
			setIsSaving(false);
		}
	};

	return (
		<Dialog
			open
			title="Save snapshot recording"
			width="base"
			onClose={onClose}
			testId="snapshot-save-dialog"
			footerSuffix={
				<FormFooter
					submitText="Save snapshot"
					isSaving={isSaving}
					missing={missing}
					onCancel={onClose}
					onSubmit={handleSave}
				/>
			}
		>
			<div className={collectorStyles.form}>
				<ErrorCallout message={error} testId="snapshot-save-error" />
				<InputField
					label="Name"
					description={`Encrypts and saves ${samples.length} sample ${samples.length === 1 ? 'record' : 'records'} so future edits can be replayed against the same baseline.`}
					required
					value={name}
					placeholder={`baseline-${signal}`}
					onChange={(e): void => setName(e.target.value)}
					testId="snapshot-name"
				/>
			</div>
		</Dialog>
	);
}

export default SaveSnapshotDialog;
