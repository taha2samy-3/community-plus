import { expect, test } from '../../drivers/collectors';

const unique = (prefix: string, workerIndex: number): string =>
	`${prefix}-w${workerIndex}-${Date.now()}`;

test.describe('Collectors — pipelines', () => {
	test('TC-01 Logs Pipelines link shows on Logs and is hidden on Metrics and Traces', async ({
		collectors,
	}) => {
		await collectors.goto('pipelines');
		await expect(collectors.pipelines.openLogsPipelinesLink()).toBeVisible();

		await collectors.pipelines.signalButton('Metrics').click();
		await expect(collectors.pipelines.openLogsPipelinesLink()).toBeHidden();

		await collectors.pipelines.signalButton('Traces').click();
		await expect(collectors.pipelines.openLogsPipelinesLink()).toBeHidden();

		await collectors.pipelines.signalButton('Logs').click();
		await expect(collectors.pipelines.openLogsPipelinesLink()).toBeVisible();
	});

	test('TC-02 creating, persisting, and deleting a Logs collector pipeline', async ({
		collectors,
	}, testInfo) => {
		await collectors.api.createCluster({
			name: unique('e2e-pipe-c', testInfo.workerIndex),
		});
		const name = unique('e2e-logs-pipe', testInfo.workerIndex);

		try {
			await collectors.goto('pipelines');
			await collectors.pipelines.addButton().click();
			await expect(collectors.pipelines.editorNameInput()).toBeVisible();

			await collectors.pipelines.editorNameInput().fill(name);
			await collectors.pipelines.addStep('set');
			await collectors.pipelines.fillStepField('step-1-to-0', 'env');
			await collectors.pipelines.fillStepField('step-1-value-0', "'e2e'");

			await collectors.pipelines.saveButton().click();
			await expect(collectors.pipelines.rowOpen(name)).toBeVisible();

			await collectors.reload();
			await expect(collectors.pipelines.rowOpen(name)).toBeVisible();

			await collectors.pipelines.rowDelete(name).click();
			await expect(collectors.pipelines.deleteDialog()).toBeVisible();
			await collectors.pipelines.confirmDelete();
			await expect(collectors.pipelines.rowOpen(name)).toBeHidden();
		} finally {
			await collectors.api.deletePipelineByName('logs', name);
		}
	});
});
