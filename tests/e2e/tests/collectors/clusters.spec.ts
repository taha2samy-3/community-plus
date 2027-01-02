import { expect, test } from '../../drivers/collectors';

const unique = (prefix: string, workerIndex: number): string =>
	`${prefix}-w${workerIndex}-${Date.now()}`;

test.describe('Collectors — clusters', () => {
	test('TC-01 creating a cluster shows its one-time token and persists across reload', async ({
		collectors,
	}, testInfo) => {
		const name = unique('e2e-cluster', testInfo.workerIndex);

		try {
			await collectors.goto('clusters');
			await collectors.clusters.addButton().click();
			await expect(collectors.clusters.installWaits()).toBeVisible();
			await collectors.clusters.fillNewCluster({
				name,
				dataEndpoint: 'https://ingest.e2e.test:4318',
				labels: 'env=staging\nregion=eu',
			});
			await collectors.clusters.submitNewCluster();

			await expect(collectors.clusters.tokenWarning()).toBeVisible();
			await expect(collectors.clusters.installDoneLink()).toBeVisible();

			await collectors.clusters.installDoneLink().click();
			await expect(collectors.clusters.row(name)).toBeVisible();

			await collectors.reload();
			await expect(collectors.clusters.row(name)).toBeVisible();
		} finally {
			await collectors.api.deleteClusterByName(name);
		}
	});

	test('TC-02 renaming a cluster shows the rename warning and persists', async ({
		collectors,
	}, testInfo) => {
		const original = unique('e2e-rename-src', testInfo.workerIndex);
		const renamed = unique('e2e-rename-dst', testInfo.workerIndex);
		await collectors.api.createCluster({ name: original });

		await collectors.goto('clusters');
		await expect(collectors.clusters.row(original)).toBeVisible();

		await collectors.clusters.openMenuItem(original, `edit-cluster-${original}`);
		await expect(collectors.clusters.editDialog()).toBeVisible();
		await expect(collectors.clusters.renameWarning()).toBeHidden();

		await collectors.clusters.fillEditName(renamed);
		await expect(collectors.clusters.renameWarning()).toBeVisible();
		await collectors.clusters.fillEditLabels('tier=edge');
		await collectors.clusters.submitForm();

		await expect(collectors.clusters.editDialog()).toBeHidden();
		await collectors.reload();
		await expect(collectors.clusters.row(renamed)).toBeVisible();
		await expect(collectors.clusters.row(original)).toBeHidden();
	});

	test('TC-03 rotating a cluster token issues a new token in the dialog', async ({
		collectors,
	}, testInfo) => {
		const name = unique('e2e-rotate', testInfo.workerIndex);
		await collectors.api.createCluster({ name });

		await collectors.goto('clusters');
		await collectors.clusters.openMenuItem(name, `rotate-cluster-${name}`);
		await expect(collectors.clusters.rotateDialog()).toBeVisible();

		await collectors.clusters.confirmRotate();
		await expect(collectors.clusters.rotatedTokenCode()).toBeVisible();
		await expect(collectors.clusters.rotateInstallLink()).toBeVisible();

		await collectors.clusters.closeRotate();
		await expect(collectors.clusters.rotateDialog()).toBeHidden();
	});

	test('TC-04 deleting a cluster removes it after reload', async ({
		collectors,
	}, testInfo) => {
		const name = unique('e2e-delete', testInfo.workerIndex);
		await collectors.api.createCluster({ name });

		await collectors.goto('clusters');
		await expect(collectors.clusters.row(name)).toBeVisible();

		await collectors.clusters.openMenuItem(name, `delete-cluster-${name}`);
		await expect(collectors.clusters.deleteDialog()).toBeVisible();
		await collectors.clusters.confirmDelete();

		await expect(collectors.clusters.row(name)).toBeHidden();
		await collectors.reload();
		await expect(collectors.clusters.row(name)).toBeHidden();
	});
});
