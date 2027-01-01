import { TIMEZONE_DATA } from 'components/CustomTimePicker/timezoneUtils';

import { TIME_FORMATS, TIME_LAYOUTS } from '../../../pipelines/constants';
import { suggestFrom } from '../../../suggest/options';
import SuggestInput from '../../../suggest/SuggestInput';
import Choice from '../../Choice';
import type { StepFormProps } from './types';

import styles from '../PipelineEditor.module.scss';

const LAYOUT = 'layout';
const ITEMS = [...TIME_FORMATS, { value: LAYOUT, label: 'Another way' }];
const HAS_NO_ZONE = ['unix', 'unix_ms', 'unix_us', 'unix_ns'];

const suggestLayout = suggestFrom(TIME_LAYOUTS);
const suggestZone = suggestFrom(
	TIMEZONE_DATA.map(({ value, offset }) => ({ label: value, detail: offset })),
);

function TimeForm({
	step,
	change,
	suggestions,
	testId,
}: StepFormProps): JSX.Element {
	const format = step.format ?? 'iso8601';
	const isLayout = TIME_FORMATS.every(({ value }) => value !== format);

	return (
		<div className={styles.rowTwo}>
			<span className={styles.rowLabel}>Read it from</span>
			<SuggestInput
				label="Read from"
				value={step.from ?? ''}
				onChange={(from): void => change({ from })}
				suggest={suggestions.field}
				placeholder="time"
				testId={`${testId}-from`}
			/>
			<span className={styles.rowLabel}>It is written as</span>
			<Choice
				label="Format"
				items={ITEMS}
				value={isLayout ? LAYOUT : format}
				onChange={(next): void =>
					change({
						format: next === LAYOUT ? TIME_LAYOUTS[0].label : next,
						timezone: HAS_NO_ZONE.includes(next) ? undefined : step.timezone,
					})
				}
				testId={`${testId}-format`}
			/>
			{isLayout && (
				<>
					<span className={styles.rowLabel}>Layout</span>
					<SuggestInput
						label="Layout"
						value={format}
						onChange={(layout): void => change({ format: layout })}
						suggest={suggestLayout}
						placeholder={TIME_LAYOUTS[0].label}
						testId={`${testId}-layout`}
					/>
				</>
			)}
			{!HAS_NO_ZONE.includes(format) && (
				<>
					<span className={styles.rowLabel}>Time zone, if it has none</span>
					<SuggestInput
						label="Time zone"
						value={step.timezone ?? ''}
						onChange={(timezone): void => change({ timezone })}
						suggest={suggestZone}
						placeholder="UTC"
						testId={`${testId}-timezone`}
					/>
				</>
			)}
		</div>
	);
}

export default TimeForm;
