import { useMemo } from 'react';
import { Dropdown } from '@signozhq/ui/dropdown';
import type { PipelineSignal } from 'api/collectors';

import type { FieldAction } from '../../pipelines/types';
import { UNITS } from '../../pipelines/constants';
import { OWN_FIELDS } from '../../suggest/constants';

import styles from './PipelineEditor.module.scss';

interface FieldMenuProps {
	signal: PipelineSignal;
	field: string;
	/** Before the steps. Empty for a field that a step adds. */
	arrived: string;
	value: string;
	onAction: (action: FieldAction) => void;
}

/** What can be done with a field of the data. */
function FieldMenu({
	signal,
	field,
	arrived,
	value,
	onAction,
}: FieldMenuProps): JSX.Element {
	const items = useMemo(() => {
		const item = (
			kind: FieldAction['kind'],
			label: string,
		): {
			type: 'item';
			value: string;
			label: string;
			onClick: () => void;
			testId: string;
		} => ({
			type: 'item',
			value: kind,
			label,
			onClick: (): void =>
				onAction({ kind, field, value: kind === 'filter' ? arrived : value }),
			testId: `field-${kind}`,
		});
		// The data always has these, so they can only be read or overwritten.
		const isOwn = OWN_FIELDS[signal].some(({ label }) => label === field);
		return [
			...(isOwn
				? []
				: [
						...(signal === 'metrics' ? [] : [item('mask', 'Hide its value')]),
						item('rename', 'Rename'),
						item('remove', 'Remove'),
					]),
			item('copy', 'Copy to another field'),
			item('map', 'Change its values'),
			{ type: 'separator' as const, value: 'separator' },
			item('drop', `Drop ${UNITS[signal]} with this value`),
			item('keep', `Keep only ${UNITS[signal]} with this value`),
			// The filter reads the data before the steps.
			...(arrived ? [item('filter', 'Add to the filter')] : []),
		];
	}, [signal, field, arrived, value, onAction]);

	return (
		<Dropdown items={items} nativeButton align="start" side="bottom">
			<button
				type="button"
				className={styles.fieldName}
				title={field}
				data-testid={`field-${field}`}
			>
				{field}
			</button>
		</Dropdown>
	);
}

export default FieldMenu;
