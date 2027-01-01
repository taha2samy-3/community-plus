import { Input } from '@signozhq/ui/input';

interface PercentInputProps {
	label: string;
	value: number;
	onChange: (value: number) => void;
	testId: string;
}

function PercentInput({
	label,
	value,
	onChange,
	testId,
}: PercentInputProps): JSX.Element {
	return (
		<Input
			type="number"
			aria-label={label}
			value={String(value)}
			min={0}
			max={100}
			suffix="%"
			onChange={(e): void =>
				onChange(Math.min(100, Math.max(0, Number(e.target.value) || 0)))
			}
			testId={testId}
		/>
	);
}

export default PercentInput;
