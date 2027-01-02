import { useMemo, useState } from 'react';
import { Button } from '@signozhq/ui/button';
import { Input } from '@signozhq/ui/input';
import type { PipelineSignal } from 'api/collectors';
import cx from 'classnames';

import { TEMPLATES } from '../../pipelines/constants';
import type { PipelineTemplate, TemplateCategory } from '../../pipelines/types';
import Text from '../Text';
import BlueprintPreviewDialog from './BlueprintPreviewDialog';

import styles from './PipelineEditor.module.scss';

const CATEGORY_LABELS: { value: 'all' | TemplateCategory; label: string }[] = [
	{ value: 'all', label: 'All' },
	{ value: 'hygiene', label: 'Cost & Hygiene' },
	{ value: 'k8s', label: 'Kubernetes' },
	{ value: 'security', label: 'Security' },
	{ value: 'parsing', label: 'Parsing' },
];

interface TemplatesProps {
	signal: PipelineSignal;
	onUse: (template: PipelineTemplate) => void;
}

/** Ready Blueprints gallery, for a pipeline that has no steps yet. */
function Templates({ signal, onUse }: TemplatesProps): JSX.Element {
	const [query, setQuery] = useState('');
	const [category, setCategory] = useState<'all' | TemplateCategory>('all');
	const [previewing, setPreviewing] = useState<PipelineTemplate | null>(null);

	const all = useMemo(
		() => TEMPLATES[signal].map((template, index) => ({ template, index })),
		[signal],
	);
	const availableCats = useMemo(() => {
		const present = new Set(
			all.map(({ template }) => template.category).filter(Boolean),
		);
		return CATEGORY_LABELS.filter(
			(item) => item.value === 'all' || present.has(item.value),
		);
	}, [all]);

	const visible = useMemo(() => {
		const needle = query.trim().toLowerCase();
		return all.filter(({ template }) => {
			if (category !== 'all' && template.category !== category) {
				return false;
			}
			if (!needle) {
				return true;
			}
			return (
				template.name.toLowerCase().includes(needle) ||
				template.description.toLowerCase().includes(needle)
			);
		});
	}, [all, category, query]);

	return (
		<section
			className={styles.templates}
			aria-label="Blueprints"
			data-testid="templates"
		>
			<div className={styles.bpToolbar}>
				<h3 className={styles.bpHeading}>Blueprints</h3>
				{all.length > 2 && (
					<div className={styles.bpSearch}>
						<Input
							aria-label="Search blueprints"
							placeholder="Search blueprints…"
							value={query}
							onChange={(event): void => setQuery(event.target.value)}
							testId="blueprints-search"
						/>
					</div>
				)}
			</div>
			{availableCats.length > 2 && (
				<div
					className={styles.bpCats}
					role="tablist"
					aria-label="Blueprint categories"
				>
					{availableCats.map((item) => (
						<button
							key={item.value}
							type="button"
							role="tab"
							aria-selected={category === item.value}
							className={cx(
								styles.bpCat,
								category === item.value && styles.bpCatActive,
							)}
							onClick={(): void => setCategory(item.value)}
							data-testid={`blueprints-cat-${item.value}`}
						>
							{item.label}
						</button>
					))}
				</div>
			)}
			{visible.length === 0 ? (
				<div className={styles.bpEmpty}>
					<Text>No blueprints match this filter.</Text>
				</div>
			) : (
				<div className={styles.bpGrid}>
					{visible.map(({ template, index }) => (
						<article key={template.name} className={styles.bpCard}>
							<div className={styles.templateText}>
								<Text strong color="main">
									{template.name}
								</Text>
								<Text>{template.description}</Text>
							</div>
							<div className={styles.bpMeta}>
								<Text>{`${template.steps.length} ${template.steps.length === 1 ? 'step' : 'steps'}`}</Text>
								<div className={styles.bpActions}>
									<Button
										variant="ghost"
										color="secondary"
										size="sm"
										onClick={(): void => setPreviewing(template)}
										testId={`template-preview-${index}`}
									>
										Preview
									</Button>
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
							</div>
						</article>
					))}
				</div>
			)}
			{previewing && (
				<BlueprintPreviewDialog
					signal={signal}
					template={previewing}
					onUse={(): void => onUse(previewing)}
					onClose={(): void => setPreviewing(null)}
				/>
			)}
		</section>
	);
}

export default Templates;
