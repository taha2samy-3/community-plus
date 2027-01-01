import { Checkbox } from '@signozhq/ui/checkbox';
import { InputField } from '@signozhq/ui/input';

import type { SourceFormChange, SourceFormValues } from '../../types';

import styles from '../../Collectors.module.scss';

interface SourceLocalFieldsProps {
	values: SourceFormValues;
	change: SourceFormChange;
}

/** For the kinds that read what is next to the collector. */
function SourceLocalFields({
	values,
	change,
}: SourceLocalFieldsProps): JSX.Element | null {
	switch (values.kind) {
		case 'log_files':
			return (
				<>
					<div className={styles.formRow}>
						<InputField.TextArea
							enterKeyHint="enter"
							label="Files"
							description="One full path on each line. * is any name, ** any folders."
							required
							rows={3}
							value={values.paths}
							placeholder={'/var/log/app/*.log\nC:\\app\\logs\\*.log'}
							onChange={(e): void => change({ paths: e.target.value })}
							testId="source-paths"
						/>
						<InputField.TextArea
							enterKeyHint="enter"
							label="Except"
							rows={3}
							value={values.excludePaths}
							placeholder="/var/log/app/*.gz"
							onChange={(e): void => change({ excludePaths: e.target.value })}
							testId="source-exclude-paths"
						/>
					</div>
					<InputField
						label="A new log starts with (regex)"
						description="For logs with several lines, such as stack traces. Empty when every line is a log."
						value={values.lineStart}
						placeholder="^\d{4}-\d{2}-\d{2}"
						onChange={(e): void => change({ lineStart: e.target.value })}
						testId="source-line-start"
					/>
					<Checkbox
						color="primary"
						value={values.fromStart}
						onChange={(isOn): void => change({ fromStart: isOn === true })}
						testId="source-from-start"
					>
						Also read what is in the files already
					</Checkbox>
				</>
			);
		case 'kubernetes_logs':
			return (
				<div className={styles.formRow}>
					<InputField
						label="Only these namespaces"
						value={values.namespaces}
						placeholder="All"
						onChange={(e): void => change({ namespaces: e.target.value })}
						testId="source-namespaces"
					/>
					<InputField
						label="Except these namespaces"
						value={values.excludeNamespaces}
						placeholder="kube-system"
						onChange={(e): void => change({ excludeNamespaces: e.target.value })}
						testId="source-exclude-namespaces"
					/>
				</div>
			);
		case 'windows_events':
			return (
				<InputField.TextArea
					enterKeyHint="enter"
					label="Event logs"
					description="One on each line. Application and System when it is empty."
					rows={3}
					value={values.channels}
					placeholder={'Application\nSystem\nSecurity'}
					onChange={(e): void => change({ channels: e.target.value })}
					testId="source-channels"
				/>
			);
		default:
			return null;
	}
}

export default SourceLocalFields;
