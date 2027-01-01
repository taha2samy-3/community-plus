import { useMemo } from 'react';
import { Plus } from '@signozhq/icons';
import { Button } from '@signozhq/ui/button';
import { Dropdown } from '@signozhq/ui/dropdown';
import type { PipelineSignal, PipelineStep } from 'api/collectors';

import { STEPS } from '../../pipelines/constants';

import styles from './PipelineEditor.module.scss';

interface AddStepProps {
	signal: PipelineSignal;
	onAdd: (step: PipelineStep) => void;
}

function AddStep({ signal, onAdd }: AddStepProps): JSX.Element {
	const items = useMemo(
		() =>
			STEPS[signal].map(({ type, label, help, create }) => ({
				type: 'item' as const,
				value: type,
				label: (
					<span className={styles.menuItem}>
						{label}
						<span className={styles.menuHelp}>{help}</span>
					</span>
				),
				onClick: (): void => onAdd(create()),
				testId: `add-step-${type}`,
			})),
		[signal, onAdd],
	);
	return (
		<Dropdown items={items} nativeButton align="start" side="bottom">
			<Button
				variant="link"
				color="primary"
				size="sm"
				prefix={<Plus size={14} />}
				testId="add-step"
			>
				Add step
			</Button>
		</Dropdown>
	);
}

export default AddStep;
