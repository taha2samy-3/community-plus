import { useMemo } from 'react';
import { Select } from '@signozhq/ui/select';

interface ChoiceProps {
	label: string;
	items: { value: string; label: string }[];
	value: string;
	onChange: (value: string) => void;
	placeholder?: string;
	testId: string;
}

/** A select without a label of its own, for rows that have a heading. */
function Choice({
	label,
	items,
	value,
	onChange,
	placeholder = 'Choose',
	testId,
}: ChoiceProps): JSX.Element {
	const options = useMemo(
		() => items.map((item) => ({ type: 'item' as const, ...item })),
		[items],
	);
	return (
		<Select
			aria-label={label}
			placeholder={placeholder}
			items={options}
			value={value}
			onChange={onChange}
			testId={testId}
		/>
	);
}

export default Choice;
