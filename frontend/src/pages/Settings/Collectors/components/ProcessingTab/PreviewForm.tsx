import type { ReactNode } from 'react';
import { Button } from '@signozhq/ui/button';
import { ToggleGroup } from '@signozhq/ui/toggle-group';
import type { SourceStatusWindow } from 'api/collectors';

import { STATUS_WINDOWS } from '../../constants';
import ErrorCallout from '../ErrorCallout';
import Text from '../Text';

import styles from '../../Collectors.module.scss';

const WINDOW_ITEMS = STATUS_WINDOWS.map((value) => ({ value, label: value }));

interface PreviewFormProps {
	filters: ReactNode;
	rules: ReactNode;
	window: SourceStatusWindow;
	onWindowChange: (window: SourceStatusWindow) => void;
	error: string | null | undefined;
	isRunning: boolean;
	onRun: () => void;
}

function PreviewForm({
	filters,
	rules,
	window,
	onWindowChange,
	error,
	isRunning,
	onRun,
}: PreviewFormProps): JSX.Element {
	return (
		<div className={styles.card}>
			<div className={styles.toolbar}>
				<Text strong color="main">
					Try on data that arrived in the last
				</Text>
				<ToggleGroup
					type="single"
					variant="outlined"
					color="secondary"
					size="sm"
					aria-label="Time range"
					items={WINDOW_ITEMS}
					value={window}
					onChange={(next): void =>
						onWindowChange(STATUS_WINDOWS.find((item) => item === next) ?? window)
					}
					testId="preview-window"
				/>
			</div>
			<div className={styles.formRow}>{filters}</div>
			{rules}
			<ErrorCallout message={error} testId="preview-error" />
			<div className={styles.actionsEnd}>
				<Button
					variant="solid"
					color="primary"
					size="sm"
					loading={isRunning}
					onClick={onRun}
					testId="preview-run"
				>
					Show the result
				</Button>
			</div>
		</div>
	);
}

export default PreviewForm;
