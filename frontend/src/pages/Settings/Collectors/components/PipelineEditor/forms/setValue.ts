import type { StepField } from 'api/collectors';

import { BARE_VALUE } from '../../../suggest/constants';
import { quote, unquote } from '../../../suggest/options';

/** What the value of a field looks like in its input: text has quotes, a field has none. */
export function toValueText({ from, value, valueType }: StepField): string {
	if (from) {
		return from;
	}
	if (!value) {
		return '';
	}
	if (valueType === 'number' || valueType === 'bool') {
		return value;
	}
	// The space keeps the quotes around texts that look like numbers.
	const quoted = quote(`${value} `);
	return `${quoted.slice(0, -2)}'`;
}

export function fromValueText(
	text: string,
): Pick<StepField, 'from' | 'value' | 'valueType'> {
	const typed = text.trim();
	if (/^['"]/.test(typed)) {
		return { from: undefined, value: unquote(typed), valueType: undefined };
	}
	if (BARE_VALUE.test(typed)) {
		const isBool = typed === 'true' || typed === 'false';
		return {
			from: undefined,
			value: typed,
			valueType: isBool ? 'bool' : 'number',
		};
	}
	return { from: typed || undefined, value: undefined, valueType: undefined };
}
