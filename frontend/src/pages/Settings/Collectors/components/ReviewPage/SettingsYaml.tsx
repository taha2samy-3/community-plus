import { useMemo, useState } from 'react';
import { Button } from '@signozhq/ui/button';
import { Dialog } from '@signozhq/ui/dialog';
import { ToggleGroup } from '@signozhq/ui/toggle-group';
import CodeBlock from 'components/CodeBlock/CodeBlock';

import { countYamlDiffChanges, diffYamlLines } from '../../review/yamlDiff';
import Text from '../Text';

import styles from '../../Collectors.module.scss';

interface SettingsYamlProps {
	/** Previous YAML version when comparing changes. */
	fromYaml?: string;
	/** Only admins and editors get it. */
	yaml?: string;
}

type YamlMode = 'diff' | 'full';

function SettingsYaml({
	fromYaml,
	yaml,
}: SettingsYamlProps): JSX.Element | null {
	const [isOpen, setIsOpen] = useState(false);
	const hasComparison = Boolean(fromYaml && yaml && fromYaml !== yaml);
	const [mode, setMode] = useState<YamlMode>(hasComparison ? 'diff' : 'full');

	const diffLines = useMemo(
		() =>
			hasComparison && fromYaml && yaml ? diffYamlLines(fromYaml, yaml) : [],
		[fromYaml, hasComparison, yaml],
	);
	const counts = useMemo(() => countYamlDiffChanges(diffLines), [diffLines]);

	if (!yaml) {
		return null;
	}

	const activeMode: YamlMode = hasComparison ? mode : 'full';

	return (
		<>
			<Button
				variant="ghost"
				color="secondary"
				size="sm"
				onClick={(): void => {
					setMode(hasComparison ? 'diff' : 'full');
					setIsOpen(true);
				}}
				testId="review-yaml"
			>
				{hasComparison ? 'View YAML diff' : 'View YAML'}
			</Button>
			{isOpen && (
				<Dialog
					open
					title="Settings of the collectors"
					description="They name secret files, never their contents."
					width="wide"
					onClose={(): void => setIsOpen(false)}
					testId="version-yaml"
				>
					<div className={styles.section}>
						{hasComparison && (
							<div className={styles.toolbar}>
								<ToggleGroup
									type="single"
									variant="outlined"
									color="secondary"
									size="sm"
									aria-label="YAML view mode"
									items={[
										{ value: 'diff', label: 'Changes' },
										{ value: 'full', label: 'Full YAML' },
									]}
									value={activeMode}
									onChange={(next): void => {
										if (next === 'diff' || next === 'full') {
											setMode(next);
										}
									}}
									testId="yaml-view-mode"
								/>
								<Text testId="yaml-diff-counts">
									{`+${counts.added} added, −${counts.removed} removed`}
								</Text>
							</div>
						)}
						{activeMode === 'diff' ? (
							<div className={styles.yamlDiff} data-testid="yaml-diff-view">
								{diffLines.map((entry, idx) => {
									let lineClass = styles.diffLine;
									if (entry.sign === '+') {
										lineClass = `${styles.diffLine} ${styles.diffAdded}`;
									} else if (entry.sign === '−') {
										lineClass = `${styles.diffLine} ${styles.diffRemoved}`;
									}
									return (
										<div key={`${idx}-${entry.sign}`} className={lineClass}>
											<span className={styles.diffNum}>{entry.beforeLine ?? ''}</span>
											<span className={styles.diffNum}>{entry.afterLine ?? ''}</span>
											<span className={styles.diffSign}>{entry.sign || ' '}</span>
											<span>{entry.text}</span>
										</div>
									);
								})}
							</div>
						) : (
							<CodeBlock code={yaml} language="yaml" />
						)}
					</div>
				</Dialog>
			)}
		</>
	);
}

export default SettingsYaml;
