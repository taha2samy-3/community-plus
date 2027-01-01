import { Button } from '@signozhq/ui/button';
import { Dialog } from '@signozhq/ui/dialog';
import { Skeleton } from '@signozhq/ui/skeleton';
import { toast } from '@signozhq/ui/toast';

import { useSettingsImport } from '../../hooks/useSettingsImport';
import ErrorCallout from '../ErrorCallout';
import FormFooter from '../FormFooter';
import ImportChanges from './ImportChanges';
import ImportChoices from './ImportChoices';
import ImportFile from './ImportFile';

import styles from '../../Collectors.module.scss';

interface ImportDialogProps {
	onClose: () => void;
}

function ImportDialog({ onClose }: ImportDialogProps): JSX.Element {
	const form = useSettingsImport(() => {
		toast.success(
			'The settings are imported. Apply them to your clusters when you are ready.',
		);
		onClose();
	});
	const { result } = form;

	return (
		<Dialog
			open
			title="Import settings"
			description="Adds what is new and changes what has the same name. Nothing is deleted, and collectors get nothing until you apply their cluster."
			width="wide"
			onClose={onClose}
			testId="import-dialog"
			footerSuffix={
				result && (
					<FormFooter
						submitText="Import"
						isSaving={form.isSaving}
						missing={form.missing}
						onCancel={onClose}
						onSubmit={form.save}
						extra={
							<Button
								size="sm"
								variant="ghost"
								color="secondary"
								onClick={(): void => form.load('')}
								testId="import-another"
							>
								Choose another file
							</Button>
						}
					/>
				)
			}
		>
			<div className={styles.form}>
				<ErrorCallout message={form.error} testId="import-error" />
				{!result && !form.isPreviewing && (
					<ImportFile
						text={form.text}
						onTextChange={form.setText}
						onLoad={form.load}
					/>
				)}
				{!result && form.isPreviewing && (
					<Skeleton active paragraph={{ rows: 4 }} />
				)}
				{result && (
					<>
						<ImportChoices form={form} result={result} />
						{form.isOutdated ? (
							<Skeleton active paragraph={{ rows: 4 }} />
						) : (
							<ImportChanges changes={result.changes} />
						)}
					</>
				)}
			</div>
		</Dialog>
	);
}

export default ImportDialog;
