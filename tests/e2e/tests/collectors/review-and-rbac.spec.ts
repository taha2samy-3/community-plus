import { expect, test } from '../../drivers/collectors';

const unique = (prefix: string, workerIndex: number): string =>
	`${prefix}-w${workerIndex}-${Date.now()}`;

test.describe('Collectors — review diff, apply bar, and overview', () => {
	test('TC-01 global ApplyBar persists across tabs, Review shows Before/After YAML diff and smart Back', async ({
		collectors,
	}, testInfo) => {
		const cluster = await collectors.api.createCluster({
			name: unique('e2e-rev-c', testInfo.workerIndex),
		});
		await collectors.api.createSource({
			kind: 'host_metrics',
			name: unique('e2e-rev-host', testInfo.workerIndex),
			clusterIds: [cluster.id],
			spec: { scrapeInterval: '60s' },
		});
		// Apply version 1 first so adding a second source produces a Before/After YAML diff.
		await collectors.api.applyCluster(cluster.id);
		await collectors.api.createSource({
			kind: 'redis',
			name: unique('e2e-rev-redis', testInfo.workerIndex),
			clusterIds: [cluster.id],
			spec: { targets: ['redis.internal:6379'], scrapeInterval: '60s' },
		});

		await collectors.goto('overview');
		await expect(collectors.fleetHealthBadge()).toBeVisible();
		await expect(collectors.applyBarReviewLink(cluster.name)).toBeVisible();

		await collectors.openTab('Sources');
		await expect(collectors.applyBarReviewLink(cluster.name)).toBeVisible();

		// Open Review from Sources tab and verify smart Back returns to Sources.
		await collectors.applyBarReviewLink(cluster.name).click();
		await expect(collectors.review.root()).toBeVisible();
		await expect(collectors.review.backLink('Sources')).toBeVisible();

		// Open YAML modal and verify Before/After diff counts & bounded batch defaults render.
		await collectors.review.viewYamlButton().click();
		await expect(collectors.review.yamlDialog()).toBeVisible();
		await expect(collectors.review.yamlDiffCounts()).toBeVisible();
		await expect(collectors.review.yamlDialog()).toContainText('redis');

		// Switch to Full YAML to check bounded batch defaults, then close and apply.
		await collectors.review.yamlViewMode().getByText('Full YAML').click();
		await expect(collectors.review.yamlDialog()).toContainText(
			'send_batch_size: 8192',
		);
		await collectors.review.closeYamlDialog();

		await collectors.review.applyButton().click();
		await expect(collectors.review.noChangesText()).toBeVisible();

		// Smart Back link navigates back to Sources tab.
		await collectors.review.backLink('Sources').click();
		await expect(collectors.tab('Sources')).toHaveAttribute(
			'aria-selected',
			'true',
		);
	});
});

test.describe('Collectors — viewer read-only RBAC', () => {
	test.use({ as: 'viewer' });

	test('TC-02 a viewer sees Collectors read-only without Secrets tab or Admin controls', async ({
		collectors,
		shell,
	}) => {
		await collectors.goto('overview');
		await expect(collectors.tab('Overview')).toBeVisible();
		await expect(collectors.tab('Collectors')).toBeVisible();
		await expect(collectors.tab('Sources')).toBeVisible();
		await expect(collectors.tab('Pipelines')).toBeVisible();
		await expect(collectors.tab('Secrets')).toHaveCount(0);

		await collectors.openTab('Collectors');
		await expect(collectors.clusters.addButton()).toHaveCount(0);

		await collectors.openTab('Sources');
		await expect(collectors.sources.addButton()).toHaveCount(0);

		// Audit Logs nav item is also hidden from viewers.
		await expect(shell.nav.item('audit-logs')).toHaveCount(0);
	});
});
