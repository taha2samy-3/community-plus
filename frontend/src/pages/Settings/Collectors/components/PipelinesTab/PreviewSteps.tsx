import type { PreviewStep } from 'api/collectors';

import Text from '../Text';

import styles from '../../Collectors.module.scss';

interface PreviewStepsProps {
	steps: PreviewStep[];
	/** The pipeline that is edited, whose rules need no name. */
	target: string;
}

function origin({ pipeline, rule }: PreviewStep, target: string): string {
	if (rule === 0) {
		return '';
	}
	return !pipeline || pipeline === target
		? `Rule ${rule}: `
		: `${pipeline}, rule ${rule}: `;
}

/** Names every rule that did something to a sample, in the order in which they ran. */
function PreviewSteps({ steps, target }: PreviewStepsProps): JSX.Element {
	if (steps.length === 0) {
		return <Text>No rule changes it</Text>;
	}
	return (
		<ol className={styles.ruleLines}>
			{steps.map((step, index) => (
				// One rule can do the same twice, and the list never changes.
				// oxlint-disable-next-line react/no-array-index-key -- see above
				<li key={index} className={step.dropped ? styles.droppedStep : undefined}>
					{origin(step, target)}
					{step.text}
				</li>
			))}
		</ol>
	);
}

export default PreviewSteps;
