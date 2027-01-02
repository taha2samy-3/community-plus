import { useMemo, useState } from 'react';
import { Trash2 } from '@signozhq/icons';
import { Button } from '@signozhq/ui/button';
import { Input } from '@signozhq/ui/input';
import { toast } from '@signozhq/ui/toast';
import type { CollectorBundle, PipelineSignal } from 'api/collectors';
import cx from 'classnames';

import { TEMPLATES } from '../../pipelines/constants';
import type { PipelineTemplate, TemplateCategory } from '../../pipelines/types';
import { getErrorMessage } from '../../utils';
import Text from '../Text';
import BlueprintPreviewDialog from './BlueprintPreviewDialog';

import styles from './PipelineEditor.module.scss';

type BlueprintTab = 'all' | TemplateCategory | 'saved';

const CATEGORY_LABELS: { value: 'all' | TemplateCategory; label: string }[] = [
	{ value: 'all', label: 'All' },
	{ value: 'hygiene', label: 'Cost & Hygiene' },
	{ value: 'k8s', label: 'Kubernetes' },
	{ value: 'security', label: 'Security' },
	{ value: 'parsing', label: 'Parsing' },
];

interface TemplatesProps {
	signal: PipelineSignal;
	bundles?: CollectorBundle[];
	isAdmin?: boolean;
	onUse: (template: PipelineTemplate) => void;
	onDeleteBundle?: (id: string) => Promise<void>;
}

/** Ready Blueprints gallery + Saved custom bundles, for a pipeline that has no steps yet. */
function Templates({
	signal,
	bundles = [],
	isAdmin = false,
	onUse,
	onDeleteBundle,
}: TemplatesProps): JSX.Element {
	const [query, setQuery] = useState('');
	const [category, setCategory] = useState<BlueprintTab>('all');
	const [previewing, setPreviewing] = useState<PipelineTemplate | null>(null);
	const [deletingId, setDeletingId] = useState<string | null>(null);

	const all = useMemo(
		() => TEMPLATES[signal].map((template, index) => ({ template, index })),
		[signal],
	);
	const availableCats = useMemo(() => {
		const present = new Set(
			all.map(({ template }) => template.category).filter(Boolean),
		);
		const tabs: { value: BlueprintTab; label: string }[] = CATEGORY_LABELS.filter(
			(item) => item.value === 'all' || present.has(item.value),
		);
		if (bundles.length > 0 || isAdmin) {
			tabs.push({
				value: 'saved',
				label:
					bundles.length > 0 ? `Saved bundles (${bundles.length})` : 'Saved bundles',
			});
		}
		return tabs;
	}, [all, bundles.length, isAdmin]);

	const visibleTemplates = useMemo(() => {
		if (category === 'saved') {
			return [];
		}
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

	const visibleBundles = useMemo(() => {
		if (category !== 'saved' && category !== 'all') {
			return [];
		}
		const needle = query.trim().toLowerCase();
		if (!needle) {
			return bundles;
		}
		return bundles.filter(
			(b) =>
				b.name.toLowerCase().includes(needle) ||
				(b.description ?? '').toLowerCase().includes(needle),
		);
	}, [bundles, category, query]);

	const handleDeleteBundle = async (bundle: CollectorBundle): Promise<void> => {
		if (!onDeleteBundle) {
			return;
		}
		setDeletingId(bundle.id);
		try {
			await onDeleteBundle(bundle.id);
			toast.success(`Deleted bundle "${bundle.name}".`);
		} catch (err) {
			toast.danger(getErrorMessage(err, 'The bundle could not be deleted.'), {
				action: { label: 'Dismiss' },
			});
		} finally {
			setDeletingId(null);
		}
	};

	const toTemplate = (bundle: CollectorBundle): PipelineTemplate => ({
		name: bundle.name,
		description: bundle.description || 'Saved custom processor bundle.',
		steps: bundle.steps,
	});

	const hasAny =
		category === 'saved'
			? visibleBundles.length > 0
			: visibleTemplates.length > 0 || visibleBundles.length > 0;

	return (
		<section
			className={styles.templates}
			aria-label="Blueprints"
			data-testid="templates"
		>
			<div className={styles.bpToolbar}>
				<h3 className={styles.bpHeading}>Blueprints</h3>
				{(all.length > 2 || bundles.length > 0) && (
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
			{!hasAny ? (
				<div className={styles.bpEmpty}>
					<Text>
						{category === 'saved' && bundles.length === 0
							? 'No saved bundles yet. Build steps in any pipeline and click "Save as bundle" to reuse them here.'
							: 'No blueprints match this filter.'}
					</Text>
				</div>
			) : (
				<div className={styles.bpGrid}>
					{visibleBundles.map((bundle) => {
						const tpl = toTemplate(bundle);
						return (
							<article
								key={`bundle-${bundle.id}`}
								className={styles.bpCard}
								data-testid={`bundle-card-${bundle.name}`}
							>
								<div className={styles.templateText}>
									<Text strong color="main">
										{bundle.name}
									</Text>
									<Text>{bundle.description || 'Saved processor bundle.'}</Text>
								</div>
								<div className={styles.bpMeta}>
									<Text>{`${bundle.steps.length} ${bundle.steps.length === 1 ? 'step' : 'steps'} · Saved`}</Text>
									<div className={styles.bpActions}>
										<Button
											variant="ghost"
											color="secondary"
											size="sm"
											onClick={(): void => setPreviewing(tpl)}
											testId={`bundle-preview-${bundle.name}`}
										>
											Preview
										</Button>
										<Button
											variant="outlined"
											color="secondary"
											size="sm"
											onClick={(): void => onUse(tpl)}
											testId={`bundle-use-${bundle.name}`}
										>
											Use
										</Button>
										{isAdmin && onDeleteBundle && (
											<Button
												variant="ghost"
												color="secondary"
												size="sm"
												icon
												loading={deletingId === bundle.id}
												aria-label={`Delete bundle ${bundle.name}`}
												onClick={(): Promise<void> => handleDeleteBundle(bundle)}
												testId={`bundle-delete-${bundle.name}`}
											>
												<Trash2 size={14} />
											</Button>
										)}
									</div>
								</div>
							</article>
						);
					})}
					{visibleTemplates.map(({ template, index }) => (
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
