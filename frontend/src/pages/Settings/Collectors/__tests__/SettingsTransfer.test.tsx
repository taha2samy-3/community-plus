import {
	fireEvent,
	NO_DELAY_USER_EVENT,
	render,
	screen,
	userEvent,
	waitFor,
} from 'tests/test-utils';
import * as collectorsApi from 'api/collectors';
import type { ImportSettingsResult } from 'api/collectors';
import { downloadFile } from 'lib/exportData/downloadFile';
import { USER_ROLES } from 'types/roles';

import SettingsTransfer from '../components/SettingsTransfer/SettingsTransfer';
import CollectorsPage from '../index';
import { cluster, telemetry } from './fixtures';

jest.mock('api/collectors');
jest.mock('lib/exportData/downloadFile', () => ({
	...jest.requireActual('lib/exportData/downloadFile'),
	downloadFile: jest.fn(),
}));

const api = jest.mocked(collectorsApi);

const result: ImportSettingsResult = {
	saved: false,
	changes: [
		{ kind: 'source', name: 'payments', action: 'add' },
		{
			kind: 'pipeline',
			signal: 'logs',
			name: 'noise',
			action: 'change',
			fields: ['rules', 'clusters'],
		},
		{ kind: 'cluster', name: 'prod-eu', action: 'same' },
	],
	missingClusters: [{ name: 'old-prod', canCreate: false }],
	missingSecrets: ['payments-token'],
	revision: 'r1',
};

describe('SettingsTransfer', () => {
	const user = userEvent.setup(NO_DELAY_USER_EVENT);

	beforeEach(() => {
		jest.resetAllMocks();
		api.listClusters.mockResolvedValue([cluster]);
		api.listSources.mockResolvedValue([]);
		api.listSecrets.mockResolvedValue([]);
		api.listPipelines.mockResolvedValue([]);
		api.getTelemetry.mockResolvedValue(telemetry);
		api.importSettings.mockResolvedValue(result);
	});

	it('downloads the pipelines of one signal', async () => {
		api.exportSettings.mockResolvedValue({ yaml: 'version: 1\n' });
		render(<SettingsTransfer signal="logs" />);

		await user.click(screen.getByTestId('export-settings'));

		await waitFor(() => expect(downloadFile).toHaveBeenCalled());
		expect(api.exportSettings).toHaveBeenCalledWith('logs');
		expect(jest.mocked(downloadFile).mock.calls[0]).toStrictEqual([
			'version: 1\n',
			expect.stringMatching(/^signoz-logs-pipelines-.*\.yaml$/),
			'application/yaml',
		]);
	});

	it('shows the changes, and saves them after the missing answers', async () => {
		render(<SettingsTransfer />);
		await user.click(screen.getByTestId('import-settings'));
		fireEvent.change(await screen.findByTestId('import-file'), {
			target: { files: [new File(['version: 1'], 'settings.yaml')] },
		});

		const changes = await screen.findByTestId('import-changes');
		expect(changes).toHaveTextContent('Logs pipeline');
		expect(changes).toHaveTextContent('rules, clusters');
		expect(changes).not.toHaveTextContent('prod-eu');
		expect(screen.getByTestId('import-same')).toHaveTextContent(
			'1 already the same here.',
		);
		expect(api.importSettings).toHaveBeenLastCalledWith({
			yaml: 'version: 1',
			clusters: {},
			dryRun: true,
		});
		expect(screen.getByTestId('collectors-form-submit')).toHaveAttribute(
			'aria-disabled',
			'true',
		);

		let answer: (value: ImportSettingsResult) => void = () => undefined;
		api.importSettings.mockReturnValueOnce(
			new Promise((resolve) => {
				answer = resolve;
			}),
		);
		await user.click(screen.getByTestId('import-cluster-old-prod'));
		await user.click(
			await screen.findByTestId('import-cluster-old-prod-item-c1'),
		);
		await waitFor(() =>
			expect(api.importSettings).toHaveBeenLastCalledWith({
				yaml: 'version: 1',
				clusters: { 'old-prod': 'prod-eu' },
				dryRun: true,
			}),
		);
		expect(screen.queryByTestId('import-changes')).not.toBeInTheDocument();
		expect(
			screen.queryByTestId('import-secret-payments-token-field'),
		).not.toBeInTheDocument();
		answer(result);
		await user.click(
			await screen.findByTestId('import-secret-payments-token-field'),
		);
		await user.paste('s3cr3t');
		await waitFor(() =>
			expect(screen.getByTestId('collectors-form-submit')).not.toHaveAttribute(
				'aria-disabled',
				'true',
			),
		);
		await user.click(screen.getByTestId('collectors-form-submit'));

		await waitFor(() =>
			expect(api.importSettings).toHaveBeenLastCalledWith({
				yaml: 'version: 1',
				clusters: { 'old-prod': 'prod-eu' },
				secretValues: { 'payments-token': 's3cr3t' },
				revision: 'r1',
				dryRun: false,
			}),
		);
		await waitFor(() =>
			expect(screen.queryByTestId('import-dialog')).not.toBeInTheDocument(),
		);
	});

	it('lets the user choose another file when one cannot be read', async () => {
		api.importSettings.mockRejectedValue(new Error('the file has no settings'));
		render(<SettingsTransfer />);
		await user.click(screen.getByTestId('import-settings'));
		await user.click(await screen.findByTestId('import-text-field'));
		await user.paste('version: 1');
		await user.click(screen.getByTestId('import-preview'));

		expect(await screen.findByTestId('import-error')).toHaveTextContent(
			'the file has no settings',
		);
		expect(screen.getByTestId('import-file')).toBeInTheDocument();
		expect(screen.getByTestId('import-text-field')).toHaveValue('version: 1');

		api.importSettings.mockResolvedValue(result);
		await user.click(screen.getByTestId('import-preview'));
		expect(await screen.findByTestId('import-changes')).toBeInTheDocument();
	});

	it('is not offered to a viewer', async () => {
		render(<CollectorsPage />, undefined, { role: USER_ROLES.VIEWER });

		expect(await screen.findByTestId('overview-tab')).toBeInTheDocument();
		expect(screen.queryByTestId('import-settings')).not.toBeInTheDocument();
		expect(screen.queryByTestId('export-settings')).not.toBeInTheDocument();
	});
});
