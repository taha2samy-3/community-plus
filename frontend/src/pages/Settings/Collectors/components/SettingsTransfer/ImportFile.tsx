import { ChangeEvent, useRef, useState } from 'react';
import { Upload } from '@signozhq/icons';
import { Button } from '@signozhq/ui/button';
import { InputField } from '@signozhq/ui/input';

import ErrorCallout from '../ErrorCallout';

import styles from '../../Collectors.module.scss';

const MAX_FILE_SIZE = 4 * 1024 * 1024;

interface ImportFileProps {
	text: string;
	onTextChange: (text: string) => void;
	onLoad: (yaml: string) => void;
}

function ImportFile({
	text,
	onTextChange,
	onLoad,
}: ImportFileProps): JSX.Element {
	const input = useRef<HTMLInputElement>(null);
	const [error, setError] = useState<string | null>(null);

	const handleFile = (event: ChangeEvent<HTMLInputElement>): void => {
		const file = event.target.files?.[0];
		if (!file) {
			return;
		}
		if (file.size > MAX_FILE_SIZE) {
			setError('The file is larger than 4 MB.');
			return;
		}
		const reader = new FileReader();
		reader.onload = (): void =>
			onLoad(typeof reader.result === 'string' ? reader.result : '');
		reader.onerror = (): void => setError('The file could not be read.');
		reader.readAsText(file);
	};

	return (
		<>
			<ErrorCallout message={error} testId="import-file-error" />
			<div>
				<input
					ref={input}
					type="file"
					accept=".yaml,.yml"
					hidden
					aria-label="Settings file"
					onChange={handleFile}
					data-testid="import-file"
				/>
				<Button
					variant="solid"
					color="primary"
					size="sm"
					prefix={<Upload size={14} />}
					onClick={(): void => input.current?.click()}
					testId="import-choose-file"
				>
					Choose a YAML file
				</Button>
			</div>
			<InputField.TextArea
				enterKeyHint="enter"
				label="Or paste it"
				rows={8}
				spellCheck={false}
				value={text}
				onChange={(e): void => onTextChange(e.target.value)}
				testId="import-text"
			/>
			<div className={styles.actionsEnd}>
				<Button
					variant="outlined"
					color="secondary"
					size="sm"
					disabled={!text.trim()}
					disabledTooltip="Paste the settings first"
					onClick={(): void => onLoad(text)}
					testId="import-preview"
				>
					Preview
				</Button>
			</div>
		</>
	);
}

export default ImportFile;
