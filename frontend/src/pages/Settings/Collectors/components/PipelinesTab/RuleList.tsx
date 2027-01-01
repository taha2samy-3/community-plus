import { useMemo } from 'react';
import { Plus, Trash2 } from '@signozhq/icons';
import { Button } from '@signozhq/ui/button';
import { SelectField } from '@signozhq/ui/select';

import type { RuleTypeDefinition, UseRuleDraftsReturn } from '../../types';
import RuleField from './RuleField';

import styles from '../../Collectors.module.scss';

interface RuleListProps<TType extends string> {
	definitions: RuleTypeDefinition<TType>[];
	drafts: UseRuleDraftsReturn<TType>;
}

function RuleList<TType extends string>({
	definitions,
	drafts,
}: RuleListProps<TType>): JSX.Element {
	const items = useMemo(
		() =>
			definitions.map(({ type, label }) => ({
				type: 'item' as const,
				value: type,
				label,
			})),
		[definitions],
	);

	return (
		<div className={styles.ruleList}>
			{drafts.rules.map((rule) => {
				const definition = definitions.find(({ type }) => type === rule.type);
				return (
					<div key={rule.id} className={styles.rule} data-testid="rule">
						<SelectField
							label="Rule"
							placeholder="Choose a rule"
							items={items}
							value={rule.type}
							onChange={(next): void => {
								const chosen = definitions.find(({ type }) => type === next);
								if (chosen) {
									const names = new Set<string>(chosen.fields.map(({ name }) => name));
									const values = Object.fromEntries(
										Object.entries(rule.values).filter(([name]) => names.has(name)),
									);
									drafts.change({ ...rule, type: chosen.type, values });
								}
							}}
							testId={`rule-type-${rule.id}`}
						/>
						<div className={styles.ruleFields}>
							{definition?.fields
								.filter(
									({ onlyWhen }) =>
										!onlyWhen || rule.values[onlyWhen.name] === onlyWhen.value,
								)
								.map((field) => (
									<RuleField
										key={field.name}
										field={field}
										value={rule.values[field.name] ?? ''}
										onChange={(value): void =>
											drafts.change({
												...rule,
												values: { ...rule.values, [field.name]: value },
											})
										}
										testId={`rule-${field.name}-${rule.id}`}
									/>
								))}
						</div>
						<Button
							variant="ghost"
							color="secondary"
							size="sm"
							icon
							aria-label="Remove rule"
							onClick={(): void => drafts.remove(rule.id)}
							testId={`rule-remove-${rule.id}`}
						>
							<Trash2 size={14} />
						</Button>
					</div>
				);
			})}
			<div>
				<Button
					variant="outlined"
					color="secondary"
					size="sm"
					prefix={<Plus size={14} />}
					onClick={(): void => drafts.add(definitions[0].type)}
					testId="rule-add"
				>
					Add rule
				</Button>
			</div>
		</div>
	);
}

export default RuleList;
