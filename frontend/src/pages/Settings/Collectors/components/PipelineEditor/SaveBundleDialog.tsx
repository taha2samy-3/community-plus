import { useState } from 'react';
import { Dialog } from '@signozhq/ui/dialog';
import { InputField } from '@signozhq/ui/input';
import { toast } from '@signozhq/ui/toast';
import {
	CollectorBundle,
	createBundle,
	PipelineSignal,
	PipelineStep,
} from 'api/collectors';

import { useCollectorMutation } from '../../hooks/useCollectors';
import { getErrorMessage } from '../../utils';
import ErrorCallout from '../ErrorCallout';
import FormFooter from '../FormFooter';

import collectorStyles from '../../Collectors.module.scss';

interface SaveBundleDialogProps {
	signal: PipelineSignal;
	steps: PipelineStep[];
	defaultName?: string;
	onSaved: (bundle: CollectorBundle) => void;
	onClose: () => void;
}

function SaveBundleDialog({
	signal,
	steps,
	defaultName = '',
	onSaved,
	onClose,
}: SaveBundleDialogProps): JSX.Element {
	const [name, setName] = useState(defaultName);
	const [description, setDescription] = useState('');
	const [error, setError] = useState<string | null>(null);
	const save = useCollectorMutation<void, CollectorBundle>(() =>
		createBundle({
			signal,
			name: name.trim(),
			description: description.trim() || undefined,
			steps,
		}),
	);

	const trimmed = name.trim();
	let missing: string | null = null;
	if (!trimmed) {
		missing = 'Enter a bundle name';
	} else if (steps.length === 0) {
		missing = 'Add at least one step';
	}

	const handleSubmit = async (): Promise<void> => {
		if (missing) {
			return;
		}
		setError(null);
		try {
			const created = await save.mutateAsync(undefined);
			toast.success(`Saved bundle "${created.name}".`);
			onSaved(created);
			onClose();
		} catch (err) {
			setError(getErrorMessage(err, 'The processor bundle could not be saved.'));
		}
	};

	return (
		<Dialog
			open
			title="Save as processor bundle"
			width="base"
			onClose={onClose}
			testId="save-bundle-dialog"
			footerSuffix={
				<FormFooter
					submitText="Save bundle"
					isSaving={save.isLoading}
					missing={missing}
					onCancel={onClose}
					onSubmit={handleSubmit}
				/>
			}
		>
			<div className={collectorStyles.form}>
				<ErrorCallout message={error} testId="save-bundle-error" />
				<InputField
					label="Bundle name"
					description={`Saves ${steps.length} ${steps.length === 1 ? 'step' : 'steps'} so your team can reuse them in any ${signal} pipeline.`}
					required
					value={name}
					placeholder="Standard PII redaction"
					onChange={(e): void => setName(e.target.value)}
					testId="bundle-name"
				/>
				<InputField
					label="Description"
					description="Optional summary shown in the Saved bundles tab."
					value={description}
					placeholder="Masks email addresses and credentials before export."
					onChange={(e): void => setDescription(e.target.value)}
					testId="bundle-description"
				/>
			</div>
		</Dialog>
	);
}

export default SaveBundleDialog;
