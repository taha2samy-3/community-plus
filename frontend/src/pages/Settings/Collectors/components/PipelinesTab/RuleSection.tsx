import type {
	PipelineTemplate,
	RuleTypeDefinition,
	UseRuleDraftsReturn,
} from '../../types';
import Text from '../Text';
import RuleList from './RuleList';
import TemplateList from './TemplateList';

import styles from '../../Collectors.module.scss';

interface RuleSectionProps<TType extends string> {
	order: string;
	definitions: RuleTypeDefinition<TType>[];
	templates: PipelineTemplate<TType>[];
	drafts: UseRuleDraftsReturn<TType>;
	showTemplates: boolean;
	onNameChange: (name: string) => void;
}

function RuleSection<TType extends string>({
	order,
	definitions,
	templates,
	drafts,
	showTemplates,
	onNameChange,
}: RuleSectionProps<TType>): JSX.Element {
	return (
		<div className={styles.card}>
			{showTemplates && (
				<TemplateList
					templates={templates}
					onChoose={({ name, rules }): void => {
						drafts.replace(rules);
						onNameChange(name);
					}}
				/>
			)}
			<Text>{order}</Text>
			<RuleList definitions={definitions} drafts={drafts} />
		</div>
	);
}

export default RuleSection;
