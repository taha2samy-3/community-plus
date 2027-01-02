import { expect, test } from '../../drivers/collectors';

const unique = (prefix: string, workerIndex: number): string =>
	`${prefix}-w${workerIndex}-${Date.now()}`;

test.describe('Collectors — sources', () => {
	test('TC-01 creating a Prometheus source with timeout, dotted labels, and per-target labels previews YAML and persists', async ({
		collectors,
	}, testInfo) => {
		const cluster = await collectors.api.createCluster({
			name: unique('e2e-src-c', testInfo.workerIndex),
		});
		const sourceName = unique('e2e-prom', testInfo.workerIndex);

		try {
			await collectors.goto('sources');
			await collectors.sources.addButton().click();
			await expect(collectors.sources.formDialog()).toBeVisible();

			await collectors.sources.fillField('source-name', sourceName);
			await collectors.sources.fillField(
				'source-targets',
				'svc-a.internal:9090\nsvc-b.internal:9090',
			);
			await collectors.sources.fillField('source-timeout', '10s');
			await collectors.sources.fillField('source-labels', 'db.cluster.name=core');
			await collectors.sources.fillField(
				'source-target-labels',
				'svc-a.internal:9090 node.role=primary',
			);

			await collectors.sources.previewButton().click();
			await expect(collectors.sources.previewCode()).toContainText(
				'scrape_timeout: 10s',
			);
			await expect(collectors.sources.previewCode()).toContainText(
				'db.cluster.name',
			);
			await expect(collectors.sources.previewCode()).toContainText('node.role');

			await collectors.sources.submitForm();
			await expect(collectors.sources.formDialog()).toBeHidden();

			await collectors.reload();
			await expect(collectors.sources.rowToggle(sourceName)).toBeVisible();
			expect(cluster.id).not.toBe('');
		} finally {
			await collectors.api.deleteSourceByName(sourceName);
		}
	});

	test('TC-02 switching source kind resets kind-specific fields and supports PostgreSQL database filters', async ({
		collectors,
	}, testInfo) => {
		await collectors.api.createCluster({
			name: unique('e2e-pg-c', testInfo.workerIndex),
		});
		const secret = await collectors.api.createSecret({
			name: unique('e2e-pg-pass', testInfo.workerIndex),
			value: 'pg-e2e-password',
		});
		const sourceName = unique('e2e-pg', testInfo.workerIndex);

		try {
			await collectors.goto('sources');
			await collectors.sources.addButton().click();

			// Fill a Prometheus-specific field first, then switch kind to PostgreSQL.
			await collectors.sources.fillField('source-name', sourceName);
			await collectors.sources.fillField('source-targets', 'prom:9090');
			await collectors.sources.fillField('source-timeout', '12s');

			await collectors.sources.selectKind('PostgreSQL');
			// Name is kept while kind-specific targets are reset.
			await expect(collectors.sources.fieldValue('source-name')).toHaveValue(
				sourceName,
			);
			await expect(collectors.sources.fieldValue('source-targets')).toHaveValue(
				'',
			);

			await collectors.sources.fillField('source-targets', 'pg.internal:5432');
			await collectors.sources.fillField('source-username', 'monitor');
			await collectors.sources.selectSecret(secret.name);
			await collectors.sources.fillField('source-databases', 'app_db');
			await collectors.sources.fillField('source-exclude-databases', 'template0');

			await collectors.sources.previewButton().click();
			await expect(collectors.sources.previewCode()).toContainText('databases:');
			await expect(collectors.sources.previewCode()).toContainText(
				'exclude_databases:',
			);
		} finally {
			await collectors.api.deleteSourceByName(sourceName);
		}
	});

	test('TC-03 searching with token filters, duplicating, and deleting a source', async ({
		collectors,
	}, testInfo) => {
		const cluster = await collectors.api.createCluster({
			name: unique('e2e-flt-c', testInfo.workerIndex),
		});
		const promName = unique('e2e-flt-prom', testInfo.workerIndex);
		const redisName = unique('e2e-flt-redis', testInfo.workerIndex);
		const dupName = `${promName}-2`;

		await collectors.api.createSource({
			kind: 'prometheus',
			name: promName,
			clusterIds: [cluster.id],
			spec: {
				targets: ['metrics.internal:9090'],
				scheme: 'http',
				metricsPath: '/metrics',
				scrapeInterval: '30s',
				authKind: 'none',
			},
		});
		await collectors.api.createSource({
			kind: 'redis',
			name: redisName,
			clusterIds: [cluster.id],
			spec: { targets: ['redis.internal:6379'], scrapeInterval: '60s' },
		});

		try {
			await collectors.goto('sources');
			await expect(collectors.sources.rowToggle(promName)).toBeVisible();
			await expect(collectors.sources.rowToggle(redisName)).toBeVisible();

			// Filter by Bindplane-style token `kind:redis` plus unique prefix.
			await collectors.sources.searchInput().fill(`kind:redis ${redisName}`);
			await expect(collectors.sources.rowToggle(redisName)).toBeVisible();
			await expect(collectors.sources.rowToggle(promName)).toBeHidden();

			// Non-matching query displays the filter empty state.
			await collectors.sources
				.searchInput()
				.fill('kind:postgresql does-not-exist-9999');
			await expect(collectors.sources.filterEmpty()).toBeVisible();

			// Clear search, duplicate Prometheus source, verify spec copied, then delete the duplicate.
			await collectors.sources.searchInput().fill(promName);
			await collectors.sources.duplicateButton(promName).click();
			await expect(collectors.sources.formDialog()).toBeVisible();
			await expect(collectors.sources.fieldValue('source-targets')).toHaveValue(
				'metrics.internal:9090',
			);
			await collectors.sources.fillField('source-name', dupName);
			await collectors.sources.submitForm();
			await expect(collectors.sources.rowToggle(dupName)).toBeVisible();

			await collectors.sources.deleteButton(dupName).click();
			await expect(collectors.sources.deleteDialog()).toBeVisible();
			await collectors.sources.confirmDelete();
			await expect(collectors.sources.rowToggle(dupName)).toBeHidden();
		} finally {
			await collectors.api.deleteSourceByName(dupName);
		}
	});
});
