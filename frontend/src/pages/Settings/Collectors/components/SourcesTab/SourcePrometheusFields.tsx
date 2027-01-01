import { InputField } from '@signozhq/ui/input';
import { SelectField } from '@signozhq/ui/select';
import type { CollectorSecret } from 'api/collectors';

import type { SourceFormChange, SourceFormValues } from '../../types';
import SourceAuthFields from './SourceAuthFields';

import styles from '../../Collectors.module.scss';

const SCHEME_ITEMS = [
	{ type: 'item' as const, value: 'http', label: 'http' },
	{ type: 'item' as const, value: 'https', label: 'https' },
];

interface SourcePrometheusFieldsProps {
	values: SourceFormValues;
	change: SourceFormChange;
	secrets: CollectorSecret[];
}

function SourcePrometheusFields({
	values,
	change,
	secrets,
}: SourcePrometheusFieldsProps): JSX.Element {
	return (
		<>
			<div className={styles.formRow}>
				<SelectField
					label="Scheme"
					placeholder="Choose a scheme"
					items={SCHEME_ITEMS}
					value={values.scheme}
					onChange={(scheme): void =>
						change({ scheme: scheme === 'https' ? 'https' : 'http' })
					}
					testId="source-scheme"
				/>
				<InputField
					label="Path"
					value={values.metricsPath}
					onChange={(e): void => change({ metricsPath: e.target.value })}
					testId="source-path"
				/>
			</div>
			<SourceAuthFields values={values} change={change} secrets={secrets} />
			<InputField.TextArea
				enterKeyHint="enter"
				label="Labels"
				description="Added to every metric of this source. One name=value on each line."
				rows={2}
				value={values.labels}
				placeholder="team=payments"
				onChange={(e): void => change({ labels: e.target.value })}
				testId="source-labels"
			/>
		</>
	);
}

export default SourcePrometheusFields;
