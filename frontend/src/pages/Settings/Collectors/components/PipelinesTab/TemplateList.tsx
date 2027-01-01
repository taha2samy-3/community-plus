import { Button } from '@signozhq/ui/button';

import type { PipelineTemplate } from '../../types';
import Text from '../Text';

import styles from '../../Collectors.module.scss';

interface TemplateListProps<TType extends string> {
	templates: PipelineTemplate<TType>[];
	onChoose: (template: PipelineTemplate<TType>) => void;
}

function TemplateList<TType extends string>({
	templates,
	onChoose,
}: TemplateListProps<TType>): JSX.Element {
	return (
		<div className={styles.section} data-testid="pipeline-templates">
			<Text strong color="main">
				Start from a template
			</Text>
			<div className={styles.templates}>
				{templates.map((template) => (
					<div key={template.name} className={styles.template}>
						<div className={styles.lines}>
							<Text strong color="main">
								{template.name}
							</Text>
							<Text>{template.description}</Text>
						</div>
						<Button
							variant="outlined"
							color="secondary"
							size="sm"
							aria-label={`Use ${template.name}`}
							onClick={(): void => onChoose(template)}
							testId={`template-${template.name}`}
						>
							Use
						</Button>
					</div>
				))}
			</div>
		</div>
	);
}

export default TemplateList;
