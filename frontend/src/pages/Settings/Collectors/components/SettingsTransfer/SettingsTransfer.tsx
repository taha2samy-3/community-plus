import { useState } from 'react';
import { Download, Upload } from '@signozhq/icons';
import { Button } from '@signozhq/ui/button';
import { toast } from '@signozhq/ui/toast';
import { exportSettings, PipelineSignal } from 'api/collectors';
import {
	downloadFile,
	getTimestampedFileName,
} from 'lib/exportData/downloadFile';

import { getErrorMessage } from '../../utils';
import ImportDialog from './ImportDialog';

import styles from '../../Collectors.module.scss';

interface SettingsTransferProps {
	/** Exports only the pipelines of this signal. */
	signal?: PipelineSignal;
	canExport?: boolean;
}

function SettingsTransfer({
	signal,
	canExport = true,
}: SettingsTransferProps): JSX.Element {
	const [isExporting, setIsExporting] = useState(false);
	const [isImporting, setIsImporting] = useState(false);

	const handleExport = async (): Promise<void> => {
		setIsExporting(true);
		try {
			const { yaml } = await exportSettings(signal);
			downloadFile(
				yaml,
				getTimestampedFileName(
					signal ? `signoz-${signal}-pipelines` : 'signoz-collectors',
					'yaml',
				),
				'application/yaml',
			);
		} catch (err) {
			toast.danger(getErrorMessage(err, 'The settings could not be exported.'), {
				action: { label: 'Dismiss' },
			});
		} finally {
			setIsExporting(false);
		}
	};

	return (
		<div className={styles.actions}>
			<Button
				variant="outlined"
				color="secondary"
				size="sm"
				prefix={<Upload size={14} />}
				onClick={(): void => setIsImporting(true)}
				testId="import-settings"
			>
				Import
			</Button>
			{canExport && (
				<Button
					variant="outlined"
					color="secondary"
					size="sm"
					prefix={<Download size={14} />}
					loading={isExporting}
					onClick={handleExport}
					testId="export-settings"
				>
					{signal ? 'Export' : 'Export all'}
				</Button>
			)}
			{isImporting && <ImportDialog onClose={(): void => setIsImporting(false)} />}
		</div>
	);
}

export default SettingsTransfer;
