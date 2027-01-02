import { expect, type Locator, type Page } from '@playwright/test';

import { apiDriver, type Envelope } from '../api';
import { inputField } from '../input';

export const COLLECTORS_PATH = '/settings/collectors';

export type CollectorsTabKey =
	| 'overview'
	| 'clusters'
	| 'sources'
	| 'pipelines'
	| 'secrets';

export type PipelineSignalKey = 'logs' | 'metrics' | 'traces';

export interface CreatedCluster {
	id: string;
	name: string;
	token: string;
}

export interface CreatedSource {
	id: string;
	name: string;
}

export interface CreatedSecret {
	id: string;
	name: string;
}

export interface CreatedPipeline {
	id: string;
	name: string;
}

interface OwnedResources {
	clusterIds: Set<string>;
	sourceIds: Set<string>;
	pipelineIds: Set<string>;
	secretIds: Set<string>;
}

/** Control inside either an InputField (`${id}-field`) or an InputField.TextArea. */
function controlOf(scope: Page | Locator, testId: string): Locator {
	return scope
		.locator(
			`[data-testid="${testId}-field"], [data-testid="${testId}"] textarea, [data-testid="${testId}"] input`,
		)
		.first();
}

/** Pick an option by visible label from a `@signozhq/ui` SelectField. */
async function selectOption(
	page: Page,
	testId: string,
	optionLabel: string,
): Promise<void> {
	const trigger = page.getByTestId(testId);
	await trigger.click();
	const option = page.getByRole('option', { name: optionLabel, exact: true });
	await expect(option).toBeVisible();
	await option.click();
}

export interface CollectorsApi {
	createCluster(input: {
		name: string;
		dataEndpoint?: string;
		labels?: Record<string, string>;
	}): Promise<CreatedCluster>;
	deleteCluster(id: string): Promise<void>;
	deleteClusterByName(name: string): Promise<void>;
	createSource(input: {
		kind: string;
		name: string;
		clusterIds: string[];
		spec: Record<string, unknown>;
		enabled?: boolean;
	}): Promise<CreatedSource>;
	deleteSource(id: string): Promise<void>;
	deleteSourceByName(name: string): Promise<void>;
	createSecret(input: {
		name: string;
		kind?: 'ui' | 'k8s';
		value?: string;
	}): Promise<CreatedSecret>;
	deleteSecret(id: string): Promise<void>;
	deleteSecretByName(name: string): Promise<void>;
	createPipeline(input: {
		name: string;
		signal: PipelineSignalKey;
		clusterIds: string[];
		spec: Record<string, unknown>;
		enabled?: boolean;
	}): Promise<CreatedPipeline>;
	deletePipeline(id: string): Promise<void>;
	deletePipelineByName(signal: PipelineSignalKey, name: string): Promise<void>;
	applyCluster(clusterId: string): Promise<void>;
	cleanup(): Promise<void>;
}

export interface CollectorsDriver {
	api: CollectorsApi;
	goto(tab?: CollectorsTabKey): Promise<void>;
	reload(): Promise<void>;
	url(): URL;
	pathname(): string;
	pageRoot(): Locator;
	tab(
		label: 'Overview' | 'Collectors' | 'Sources' | 'Pipelines' | 'Secrets',
	): Locator;
	openTab(
		label: 'Overview' | 'Collectors' | 'Sources' | 'Pipelines' | 'Secrets',
	): Promise<void>;
	applyBar(): Locator;
	applyBarReviewLink(clusterName: string): Locator;
	fleetHealthBadge(): Locator;

	clusters: {
		addButton(): Locator;
		row(name: string): Locator;
		statusBadge(name: string): Locator;
		menuButton(name: string): Locator;
		reviewLink(name: string): Locator;
		openMenuItem(clusterName: string, itemTestId: string): Promise<void>;
		fillNewCluster(input: {
			name: string;
			dataEndpoint?: string;
			labels?: string;
		}): Promise<void>;
		submitNewCluster(): Promise<void>;
		tokenWarning(): Locator;
		tokenField(): Locator;
		installWaits(): Locator;
		installDoneLink(): Locator;
		rotatedTokenCode(): Locator;
		rotateInstallLink(): Locator;
		editDialog(): Locator;
		renameWarning(): Locator;
		fillEditName(name: string): Promise<void>;
		fillEditLabels(labels: string): Promise<void>;
		submitForm(): Promise<void>;
		rotateDialog(): Locator;
		confirmRotate(): Promise<void>;
		closeRotate(): Promise<void>;
		deleteDialog(): Locator;
		confirmDelete(): Promise<void>;
	};

	sources: {
		addButton(): Locator;
		searchInput(): Locator;
		filterEmpty(): Locator;
		formDialog(): Locator;
		rowToggle(name: string): Locator;
		rowState(name: string): Locator;
		duplicateButton(name: string): Locator;
		editButton(name: string): Locator;
		deleteButton(name: string): Locator;
		enabledSwitch(name: string): Locator;
		selectKind(label: string): Promise<void>;
		selectSecret(label: string): Promise<void>;
		selectDiscoveryMode(
			label: 'Static addresses' | 'Kubernetes pods',
		): Promise<void>;
		fillField(testId: string, value: string): Promise<void>;
		fieldValue(testId: string): Locator;
		toggleClusterCheckbox(clusterName: string): Promise<void>;
		previewButton(): Locator;
		previewCode(): Locator;
		submitForm(): Promise<void>;
		deleteDialog(): Locator;
		confirmDelete(): Promise<void>;
	};

	pipelines: {
		signalButton(label: 'Logs' | 'Metrics' | 'Traces'): Locator;
		openLogsPipelinesLink(): Locator;
		addButton(): Locator;
		rowOpen(name: string): Locator;
		rowDelete(name: string): Locator;
		rowEnabled(name: string): Locator;
		editorNameInput(): Locator;
		addStep(stepType: string): Promise<void>;
		fillStepField(testId: string, value: string): Promise<void>;
		saveButton(): Locator;
		deleteDialog(): Locator;
		confirmDelete(): Promise<void>;
	};

	secrets: {
		addButton(): Locator;
		formDialog(): Locator;
		fillName(name: string): Promise<void>;
		fillValue(value: string): Promise<void>;
		submitForm(): Promise<void>;
		replaceButton(name: string): Locator;
		deleteButton(name: string): Locator;
		deployedText(name: string): Locator;
		deleteDialog(): Locator;
		deleteError(): Locator;
		confirmDelete(): Promise<void>;
		cancelDelete(): Promise<void>;
		bodyText(): Promise<string>;
	};

	review: {
		root(): Locator;
		backLink(label: string): Locator;
		viewYamlButton(): Locator;
		yamlDialog(): Locator;
		closeYamlDialog(): Promise<void>;
		yamlDiffCounts(): Locator;
		yamlViewMode(): Locator;
		applyButton(): Locator;
		noChangesText(): Locator;
	};
}

export function collectorsDriver(page: Page): CollectorsDriver {
	const http = apiDriver(page);
	const owned: OwnedResources = {
		clusterIds: new Set(),
		sourceIds: new Set(),
		pipelineIds: new Set(),
		secretIds: new Set(),
	};

	const api: CollectorsApi = {
		createCluster: async ({
			name,
			dataEndpoint = 'https://ingest.e2e.test:4317',
			labels = {},
		}) => {
			const res = await http.post<Envelope<CreatedCluster>>(
				'/api/v1/collectors/clusters',
				{ name, dataEndpoint, labels },
			);
			owned.clusterIds.add(res.data.id);
			return res.data;
		},

		deleteCluster: async (id) => {
			await http.tryDel(`/api/v1/collectors/clusters/${id}`);
			owned.clusterIds.delete(id);
		},

		deleteClusterByName: async (name) => {
			const res = await http.get<Envelope<{ id: string; name: string }[]>>(
				'/api/v1/collectors/clusters',
			);
			const match = res.data.find((entry) => entry.name === name);
			if (match) {
				await api.deleteCluster(match.id);
			}
		},

		createSource: async ({ kind, name, clusterIds, spec, enabled = true }) => {
			const res = await http.post<Envelope<CreatedSource>>(
				'/api/v1/collectors/sources',
				{ kind, name, clusterIds, spec, enabled },
			);
			owned.sourceIds.add(res.data.id);
			return res.data;
		},

		deleteSource: async (id) => {
			await http.tryDel(`/api/v1/collectors/sources/${id}`);
			owned.sourceIds.delete(id);
		},

		deleteSourceByName: async (name) => {
			const res = await http.get<Envelope<{ id: string; name: string }[]>>(
				'/api/v1/collectors/sources',
			);
			const match = res.data.find((entry) => entry.name === name);
			if (match) {
				await api.deleteSource(match.id);
			}
		},

		createSecret: async ({ name, kind = 'ui', value = 'e2e-secret-val' }) => {
			const res = await http.post<Envelope<CreatedSecret>>(
				'/api/v1/collectors/secrets',
				{ name, kind, value },
			);
			owned.secretIds.add(res.data.id);
			return res.data;
		},

		deleteSecret: async (id) => {
			await http.tryDel(`/api/v1/collectors/secrets/${id}`);
			owned.secretIds.delete(id);
		},

		deleteSecretByName: async (name) => {
			const res = await http.get<Envelope<{ id: string; name: string }[]>>(
				'/api/v1/collectors/secrets',
			);
			const match = res.data.find((entry) => entry.name === name);
			if (match) {
				await api.deleteSecret(match.id);
			}
		},

		createPipeline: async ({
			name,
			signal,
			clusterIds,
			spec,
			enabled = true,
		}) => {
			const res = await http.post<Envelope<CreatedPipeline>>(
				'/api/v1/collectors/pipelines',
				{ name, signal, clusterIds, ...spec, enabled },
			);
			owned.pipelineIds.add(res.data.id);
			return res.data;
		},

		deletePipeline: async (id) => {
			await http.tryDel(`/api/v1/collectors/pipelines/${id}`);
			owned.pipelineIds.delete(id);
		},

		deletePipelineByName: async (signal, name) => {
			const res = await http.get<Envelope<{ id: string; name: string }[]>>(
				`/api/v1/collectors/pipelines?signal=${signal}`,
			);
			const match = res.data.find((entry) => entry.name === name);
			if (match) {
				await api.deletePipeline(match.id);
			}
		},

		applyCluster: async (clusterId) => {
			await http.post(`/api/v1/collectors/clusters/${clusterId}/apply`, {});
		},

		cleanup: async () => {
			// Delete dependents first: pipelines & sources, then clusters (clearing deployedBy), then secrets.
			for (const id of [...owned.pipelineIds]) {
				await http.tryDel(`/api/v1/collectors/pipelines/${id}`);
			}
			for (const id of [...owned.sourceIds]) {
				await http.tryDel(`/api/v1/collectors/sources/${id}`);
			}
			for (const id of [...owned.clusterIds]) {
				await http.tryDel(`/api/v1/collectors/clusters/${id}`);
			}
			for (const id of [...owned.secretIds]) {
				await http.tryDel(`/api/v1/collectors/secrets/${id}`);
			}
			owned.pipelineIds.clear();
			owned.sourceIds.clear();
			owned.secretIds.clear();
			owned.clusterIds.clear();
		},
	};

	const tab = (
		label: 'Overview' | 'Collectors' | 'Sources' | 'Pipelines' | 'Secrets',
	): Locator =>
		page.getByTestId('collectors-tabs').getByRole('tab', { name: label });

	return {
		api,

		goto: async (tabKey) => {
			const target = tabKey ? `${COLLECTORS_PATH}?tab=${tabKey}` : COLLECTORS_PATH;
			await page.goto(target);
			await expect(page.getByTestId('collectors-page')).toBeVisible();
		},

		reload: async () => {
			await page.reload();
			await expect(page.getByTestId('collectors-page')).toBeVisible();
		},

		url: () => new URL(page.url()),
		pathname: () => new URL(page.url()).pathname,
		pageRoot: () => page.getByTestId('collectors-page'),
		tab,

		openTab: async (label) => {
			await tab(label).click();
			await expect(tab(label)).toHaveAttribute('aria-selected', 'true');
		},

		applyBar: () => page.getByTestId('pipelines-apply-bar'),
		applyBarReviewLink: (clusterName) =>
			page.getByTestId(`pipelines-review-${clusterName}`),
		fleetHealthBadge: () => page.getByTestId('fleet-health-badge'),

		clusters: {
			addButton: () => page.getByTestId('add-cluster'),
			row: (name) => page.getByTestId(`cluster-${name}`),
			statusBadge: (name) => page.getByTestId(`cluster-settings-${name}`),
			menuButton: (name) => page.getByTestId(`cluster-menu-${name}`),
			reviewLink: (name) => page.getByTestId(`review-${name}`),
			openMenuItem: async (clusterName, itemTestId) => {
				await page.getByTestId(`cluster-menu-${clusterName}`).click();
				const item = page.getByTestId(itemTestId);
				await expect(item).toBeVisible();
				await item.click();
			},
			fillNewCluster: async ({ name, dataEndpoint, labels }) => {
				await controlOf(page, 'cluster-name').fill(name);
				if (dataEndpoint !== undefined) {
					await controlOf(page, 'cluster-endpoint').fill(dataEndpoint);
				}
				if (labels !== undefined) {
					await controlOf(page, 'cluster-labels').fill(labels);
				}
			},
			submitNewCluster: async () => {
				const done = page.waitForResponse(
					(res) =>
						res.request().method() === 'POST' &&
						res.url().includes('/api/v1/collectors/clusters') &&
						res.ok(),
				);
				await page.getByTestId('create-cluster').click();
				await done;
			},
			tokenWarning: () => page.getByTestId('install-token-warning'),
			tokenField: () => page.getByTestId('cluster-token'),
			installWaits: () => page.getByTestId('install-waits'),
			installDoneLink: () => page.getByTestId('install-done'),
			rotatedTokenCode: () =>
				page.getByTestId('rotate-token-dialog').locator('pre, code').first(),
			rotateInstallLink: () => page.getByTestId('rotate-token-install-link'),
			editDialog: () => page.getByTestId('cluster-form'),
			renameWarning: () => page.getByTestId('cluster-rename-warning'),
			fillEditName: async (name) => {
				await controlOf(page.getByTestId('cluster-form'), 'cluster-name').fill(
					name,
				);
			},
			fillEditLabels: async (labels) => {
				await controlOf(page.getByTestId('cluster-form'), 'cluster-labels').fill(
					labels,
				);
			},
			submitForm: async () => {
				const done = page.waitForResponse(
					(res) =>
						res.request().method() === 'PUT' &&
						res.url().includes('/api/v1/collectors/clusters/') &&
						res.ok(),
				);
				await page.getByTestId('collectors-form-submit').click();
				await done;
			},
			rotateDialog: () => page.getByTestId('rotate-token-dialog'),
			confirmRotate: async () => {
				const done = page.waitForResponse(
					(res) =>
						res.request().method() === 'POST' &&
						res.url().includes('/token') &&
						res.ok(),
				);
				await page.getByTestId('rotate-token-confirm').click();
				await done;
			},
			closeRotate: async () => {
				await page.getByTestId('rotate-token-done').click();
			},
			deleteDialog: () => page.getByTestId('delete-cluster'),
			confirmDelete: async () => {
				const done = page.waitForResponse(
					(res) =>
						res.request().method() === 'DELETE' &&
						res.url().includes('/api/v1/collectors/clusters/') &&
						res.ok(),
				);
				await page
					.getByTestId('delete-cluster')
					.getByRole('button', { name: 'Delete' })
					.click();
				await done;
			},
		},

		sources: {
			addButton: () => page.getByTestId('add-source'),
			searchInput: () => inputField(page, 'search-sources'),
			filterEmpty: () => page.getByTestId('sources-filter-empty'),
			formDialog: () => page.getByTestId('source-form'),
			rowToggle: (name) => page.getByTestId(`source-toggle-${name}`),
			rowState: (name) => page.getByTestId(`source-state-${name}`),
			duplicateButton: (name) => page.getByTestId(`duplicate-source-${name}`),
			editButton: (name) => page.getByTestId(`edit-source-${name}`),
			deleteButton: (name) => page.getByTestId(`delete-source-${name}`),
			enabledSwitch: (name) => page.getByTestId(`source-enabled-${name}`),
			selectKind: (label) => selectOption(page, 'source-kind', label),
			selectSecret: (label) => selectOption(page, 'source-secret', label),
			selectDiscoveryMode: (label) =>
				selectOption(page, 'source-discovery-mode', label),
			fillField: async (testId, value) => {
				await controlOf(page.getByTestId('source-form'), testId).fill(value);
			},
			fieldValue: (testId) => controlOf(page.getByTestId('source-form'), testId),
			toggleClusterCheckbox: async (clusterName) => {
				await page.getByTestId(`source-in-${clusterName}`).click();
			},
			previewButton: () => page.getByTestId('source-preview'),
			previewCode: () =>
				page.getByTestId('source-form').locator('pre, code').first(),
			submitForm: async () => {
				const done = page.waitForResponse(
					(res) =>
						(res.request().method() === 'POST' || res.request().method() === 'PUT') &&
						res.url().includes('/api/v1/collectors/sources') &&
						!res.url().includes('/preview') &&
						res.ok(),
				);
				await page.getByTestId('collectors-form-submit').click();
				await done;
			},
			deleteDialog: () => page.getByTestId('delete-source'),
			confirmDelete: async () => {
				const done = page.waitForResponse(
					(res) =>
						res.request().method() === 'DELETE' &&
						res.url().includes('/api/v1/collectors/sources/') &&
						res.ok(),
				);
				await page
					.getByTestId('delete-source')
					.getByRole('button', { name: 'Delete' })
					.click();
				await done;
			},
		},

		pipelines: {
			signalButton: (label) =>
				page
					.getByTestId('pipelines-signal')
					.getByRole('radio', { name: label })
					.or(
						page.getByTestId('pipelines-signal').getByRole('button', { name: label }),
					)
					.first(),
			openLogsPipelinesLink: () => page.getByTestId('open-log-pipelines'),
			addButton: () => page.getByTestId('add-pipeline'),
			rowOpen: (name) => page.getByTestId(`pipeline-open-${name}`),
			rowDelete: (name) => page.getByTestId(`pipeline-delete-${name}`),
			rowEnabled: (name) => page.getByTestId(`pipeline-enabled-${name}`),
			editorNameInput: () => controlOf(page, 'pipeline-name'),
			addStep: async (stepType) => {
				await page.getByTestId('add-step').click();
				const item = page.getByTestId(`add-step-${stepType}`);
				await expect(item).toBeVisible();
				await item.click();
			},
			fillStepField: async (testId, value) => {
				const target = page.getByTestId(testId);
				await expect(target).toBeVisible();
				await target.click();
				await target.fill(value);
			},
			saveButton: () => page.getByTestId('save-pipeline'),
			deleteDialog: () => page.getByTestId('delete-pipeline'),
			confirmDelete: async () => {
				const done = page.waitForResponse(
					(res) =>
						res.request().method() === 'DELETE' &&
						res.url().includes('/api/v1/collectors/pipelines/') &&
						res.ok(),
				);
				await page
					.getByTestId('delete-pipeline')
					.getByRole('button', { name: 'Delete' })
					.click();
				await done;
			},
		},

		secrets: {
			addButton: () => page.getByTestId('add-secret'),
			formDialog: () => page.getByTestId('secret-form'),
			fillName: async (name) => {
				await controlOf(page.getByTestId('secret-form'), 'secret-name').fill(name);
			},
			fillValue: async (value) => {
				await controlOf(page.getByTestId('secret-form'), 'secret-value').fill(
					value,
				);
			},
			submitForm: async () => {
				const done = page.waitForResponse(
					(res) =>
						(res.request().method() === 'POST' || res.request().method() === 'PUT') &&
						res.url().includes('/api/v1/collectors/secrets') &&
						res.ok(),
				);
				await page.getByTestId('collectors-form-submit').click();
				await done;
			},
			replaceButton: (name) => page.getByTestId(`replace-secret-${name}`),
			deleteButton: (name) => page.getByTestId(`delete-secret-${name}`),
			deployedText: (name) => page.getByTestId(`secret-deployed-${name}`),
			deleteDialog: () => page.getByTestId('delete-secret'),
			deleteError: () => page.getByTestId('delete-secret-error'),
			confirmDelete: async () => {
				await page
					.getByTestId('delete-secret')
					.getByRole('button', { name: 'Delete' })
					.click();
			},
			cancelDelete: async () => {
				await page
					.getByTestId('delete-secret')
					.getByRole('button', { name: 'Cancel' })
					.click();
			},
			bodyText: () => page.locator('body').innerText(),
		},

		review: {
			root: () => page.getByTestId('review-page'),
			backLink: (label) =>
				page.getByTestId('review-page').getByRole('link', { name: label }),
			viewYamlButton: () => page.getByTestId('review-yaml'),
			yamlDialog: () => page.getByTestId('version-yaml'),
			closeYamlDialog: async () => {
				await page.keyboard.press('Escape');
				await expect(page.getByTestId('version-yaml')).toBeHidden();
			},
			yamlDiffCounts: () => page.getByTestId('yaml-diff-counts'),
			yamlViewMode: () => page.getByTestId('yaml-view-mode'),
			applyButton: () => page.getByTestId('apply-changes'),
			noChangesText: () => page.getByTestId('no-changes'),
		},
	};
}
