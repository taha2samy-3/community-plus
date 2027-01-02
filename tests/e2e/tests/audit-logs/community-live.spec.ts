import { ADMIN, expect, test } from '../../drivers/collectors';

const unique = (prefix: string, workerIndex: number): string =>
	`${prefix}-w${workerIndex}-${Date.now()}`;

test.describe('Audit Logs — Community Plus live ClickHouse trail', () => {
	test('TC-01 admin sees Audit Logs in SideNav and live collector mutations appear without leaking secrets', async ({
		collectors,
		audit,
		shell,
	}, testInfo) => {
		// Audit Logs entry is visible to admins in Community Plus without a license.
		await shell.home.goto();
		await expect(shell.nav.item('audit-logs')).toBeVisible();

		const clusterName = unique('e2e-audit-c', testInfo.workerIndex);
		const secretName = unique('e2e-audit-s', testInfo.workerIndex);
		const secretSentinel = `e2e-audit-secret-must-not-leak-${Date.now()}`;

		const cluster = await collectors.api.createCluster({ name: clusterName });
		const secret = await collectors.api.createSecret({
			name: secretName,
			kind: 'ui',
			value: secretSentinel,
		});

		await audit.gotoAndWaitFor(
			`signoz.resource.id = '${cluster.id}'`,
			cluster.id,
		);

		const row = audit.rowByBody(cluster.id).first();
		await expect(row).toBeVisible();
		await audit.open(row);

		await expect(audit.drawer.field('principal')).toContainText(ADMIN.email);
		await expect(audit.drawer.field('outcome')).toContainText('success');
		await expect(audit.drawer.field('resource')).toContainText(
			'collector-cluster',
		);
		await expect(audit.drawer.field('resource-id')).toContainText(cluster.id);

		// Deep link on collector-cluster points to Settings → Collectors → Clusters tab.
		await expect(audit.drawer.resourceLink()).toHaveAttribute(
			'href',
			/\/settings\/collectors\?tab=clusters/,
		);

		// Verify secret audit event is also present and neither secret plaintext nor cluster token leaked.
		await audit.gotoAndWaitFor(`signoz.resource.id = '${secret.id}'`, secret.id);
		const secretRow = audit.rowByBody(secret.id).first();
		await audit.open(secretRow);
		await expect(audit.drawer.root()).not.toContainText(secretSentinel);
		await expect(audit.drawer.root()).not.toContainText(cluster.token);
	});
});

test.describe('Audit Logs — Community Plus viewer access', () => {
	test.use({ as: 'viewer' });

	test('TC-02 a viewer does not see Audit Logs in SideNav', async ({
		shell,
	}) => {
		await shell.home.goto();
		await expect(shell.nav.item('audit-logs')).toHaveCount(0);
	});
});
