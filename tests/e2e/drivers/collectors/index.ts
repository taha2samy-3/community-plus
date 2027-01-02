import { withAuditLogs } from '../audit-logs';
import { driver, kit, type Layer } from '../kit';
import { shellDriver, type Shell } from '../shell';

import { collectorsDriver, type CollectorsDriver } from './driver';

export const withCollectors: Layer<{ collectors: CollectorsDriver }> = (base) =>
	driver(
		'collectors',
		({ page }) => collectorsDriver(page),
		async (collectors) => {
			await collectors.api.cleanup();
		},
	)(base);

const withCollectorsShell: Layer<{ shell: Shell }> = (base) =>
	driver('shell', ({ page }) => shellDriver(page))(base);

/** The Collectors E2E `test`: fleet driver (with automatic teardown), shell, and audit logs. */
export const test = withCollectors(withCollectorsShell(withAuditLogs(kit)));

export { ADMIN, expect } from '../kit';
export * from './driver';
