import { Button } from '@signozhq/ui/button';
import type { PipelineSignal } from 'api/collectors';

import { TEMPLATES } from '../../pipelines/constants';
import type { PipelineTemplate } from '../../pipelines/types';
import Text from '../Text';

import styles from './PipelineEditor.module.scss';

interface TemplatesProps {
	signal: PipelineSignal;
	onUse: (template: PipelineTemplate) => void;
}

/** Ready steps, for a pipeline that has none. */
function Templates({ signal, onUse }: TemplatesProps): JSX.Element {
	return (
		<div className={styles.templates} data-testid="templates">
			<Text>Or start from one of these</Text>
			{TEMPLATES[signal].map((template, index) => (
				<div key={template.name} className={styles.template}>
					<span className={styles.templateText}>
						<Text strong color="main">
							{template.name}
						</Text>
						<Text>{template.description}</Text>
					</span>
					<Button
						variant="outlined"
						color="secondary"
						size="sm"
						onClick={(): void => onUse(template)}
						testId={`template-${index}`}
					>
						Use
					</Button>
				</div>
			))}
		</div>
	);
}

export default Templates;
