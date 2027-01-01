import type { ReactNode } from 'react';
import { Button } from '@signozhq/ui/button';
import { ToggleGroup } from '@signozhq/ui/toggle-group';
import type { CollectorCluster, SourceStatusWindow } from 'api/collectors';

import { STATUS_WINDOWS } from '../../constants';
import ErrorCallout from '../ErrorCallout';
import Text from '../Text';

import styles from '../../Collectors.module.scss';

const WINDOW_ITEMS = STATUS_WINDOWS.map((value) => ({ value, label: value }));

interface PreviewFormProps {
	filters: ReactNode;
	window: SourceStatusWindow;
	onWindowChange: (window: SourceStatusWindow) => void;
	/** Undefined for all clusters. */
	clusters?: CollectorCluster[];
	error: string | null | undefined;
	isRunning: boolean;
	onRun: () => void;
}

function describeScope(clusters?: CollectorCluster[]): string {
	if (!clusters) {
		return 'Data of all clusters.';
	}
	if (clusters.length === 0) {
		return 'No cluster is chosen, so there is no data to try.';
	}
	return `Only data of ${clusters.map(({ name }) => name).join(' or ')}.`;
}

function PreviewForm({
	filters,
	window,
	onWindowChange,
	clusters,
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
			<Text testId="preview-scope">{describeScope(clusters)}</Text>
			<div className={styles.formRow}>{filters}</div>
			<ErrorCallout message={error} testId="preview-error" />
			<div className={styles.actionsEnd}>
				<Button
					variant="solid"
					color="primary"
					size="sm"
					loading={isRunning}
					disabled={clusters?.length === 0}
					disabledTooltip="No cluster is chosen"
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
