import { expect, test } from '../../drivers/collectors';

const unique = (prefix: string, workerIndex: number): string =>
	`${prefix}-w${workerIndex}-${Date.now()}`;

test.describe('Collectors — secrets', () => {
	test('TC-01 secrets never render plaintext, block delete while used, and show deployed clusters', async ({
		collectors,
	}, testInfo) => {
		const cluster = await collectors.api.createCluster({
			name: unique('e2e-sec-c', testInfo.workerIndex),
		});
		const secretName = unique('e2e-secret', testInfo.workerIndex);
		const plaintext = `never-show-in-dom-${Date.now()}`;
		const sourceName = unique('e2e-sec-src', testInfo.workerIndex);

		try {
			await collectors.goto('secrets');
			await collectors.secrets.addButton().click();
			await expect(collectors.secrets.formDialog()).toBeVisible();

			await collectors.secrets.fillName(secretName);
			await collectors.secrets.fillValue(plaintext);
			await collectors.secrets.submitForm();
			await expect(collectors.secrets.formDialog()).toBeHidden();

			await expect(collectors.secrets.replaceButton(secretName)).toBeVisible();
			expect(await collectors.secrets.bodyText()).not.toContain(plaintext);

			// Reference secret from a Prometheus source and apply config to cluster.
			const source = await collectors.api.createSource({
				kind: 'prometheus',
				name: sourceName,
				clusterIds: [cluster.id],
				spec: {
					targets: ['secured.internal:9090'],
					scheme: 'https',
					metricsPath: '/metrics',
					scrapeInterval: '30s',
					authKind: 'bearer',
					secretName,
				},
			});
			await collectors.api.applyCluster(cluster.id);

			await collectors.reload();
			await expect(collectors.secrets.deployedText(secretName)).toContainText(
				cluster.name,
			);

			// A secret still referenced by a source disables deletion.
			await expect(collectors.secrets.deleteButton(secretName)).toBeDisabled();

			// Remove the source and reapply cluster config so the secret is no longer deployed, then delete it.
			await collectors.api.deleteSource(source.id);
			await collectors.api.applyCluster(cluster.id);
			await collectors.reload();
			await expect(collectors.secrets.deleteButton(secretName)).toBeEnabled();
			await collectors.secrets.deleteButton(secretName).click();
			await expect(collectors.secrets.deleteDialog()).toBeVisible();
			await collectors.secrets.confirmDelete();
			await expect(collectors.secrets.replaceButton(secretName)).toBeHidden();
		} finally {
			await collectors.api.deleteSourceByName(sourceName);
			await collectors.api.deleteCluster(cluster.id);
			await collectors.api.deleteSecretByName(secretName);
		}
	});
});
