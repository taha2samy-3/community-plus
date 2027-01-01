import { Checkbox } from '@signozhq/ui/checkbox';
import { InputField } from '@signozhq/ui/input';

import type { RuleFieldDefinition } from '../../types';

interface RuleFieldProps {
	field: RuleFieldDefinition;
	value: string;
	onChange: (value: string) => void;
	testId: string;
}

function RuleField({
	field,
	value,
	onChange,
	testId,
}: RuleFieldProps): JSX.Element {
	if (field.kind === 'boolean') {
		return (
			<Checkbox
				color="primary"
				value={value === 'true'}
				onChange={(isOn): void => onChange(String(isOn))}
				testId={testId}
			>
				{field.label}
			</Checkbox>
		);
	}
	return (
		<InputField
			label={field.label}
			type={field.kind === 'number' ? 'number' : 'text'}
			value={value}
			placeholder={field.placeholder}
			onChange={(e): void => onChange(e.target.value)}
			testId={testId}
		/>
	);
}

export default RuleField;
