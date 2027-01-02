import {
	NO_DELAY_USER_EVENT,
	render,
	screen,
	userEvent,
	waitFor,
} from 'tests/test-utils';
import * as collectorsApi from 'api/collectors';
import { USER_ROLES } from 'types/roles';

import DeliveryOptionsDialog from '../components/ClustersTab/DeliveryOptionsDialog';
import ClusterPicker, {
	matchClustersByLabels,
} from '../components/PipelineEditor/ClusterPicker';
import SaveBundleDialog from '../components/PipelineEditor/SaveBundleDialog';
import Templates from '../components/PipelineEditor/Templates';
import { cluster } from './fixtures';

jest.mock('api/collectors');

const api = jest.mocked(collectorsApi);

const prodCluster: collectorsApi.CollectorCluster = {
	...cluster,
	id: 'c-prod',
	name: 'prod-eu',
	labels: { env: 'prod', region: 'eu-west' },
};

const stagingCluster: collectorsApi.CollectorCluster = {
	...cluster,
	id: 'c-staging',
	name: 'staging-eu',
	labels: { env: 'staging', region: 'eu-west' },
};

describe('PR E label selector scope, custom processor bundles, and delivery/routing UI', () => {
	const user = userEvent.setup(NO_DELAY_USER_EVENT);

	beforeEach(() => {
		jest.resetAllMocks();
		api.listSecrets.mockResolvedValue([]);
	});

	it('matches clusters by label selector and populates real label suggestions in ClusterPicker', async () => {
		expect(
			matchClustersByLabels([prodCluster, stagingCluster], { env: 'prod' }).map(
				(c) => c.id,
			),
		).toEqual(['c-prod']);
		expect(
			matchClustersByLabels([prodCluster, stagingCluster], {
				region: 'eu-west',
			}).map((c) => c.id),
		).toEqual(['c-prod', 'c-staging']);

		const onChange = jest.fn();
		render(
			<ClusterPicker
				clusters={[prodCluster, stagingCluster]}
				allClusters
				clusterIds={[]}
				labelSelector={{}}
				onChange={onChange}
			/>,
		);

		await user.click(screen.getByTestId('pipeline-clusters'));
		await user.click(screen.getByTestId('scope-mode-label'));

		const keyInput = screen.getByTestId('scope-label-key-0-field');
		const valInput = screen.getByTestId('scope-label-value-0-field');
		await user.type(keyInput, 'env');
		await user.type(valInput, 'prod');

		expect(screen.getByTestId('scope-summary')).toHaveTextContent(
			'Matches 1: prod-eu',
		);
		expect(onChange).toHaveBeenLastCalledWith({
			allClusters: false,
			clusterIds: [],
			labelSelector: { env: 'prod' },
		});
	});

	it('saves a custom processor bundle and renders/uses/deletes it in Templates Saved bundles tab', async () => {
		const savedBundle: collectorsApi.CollectorBundle = {
			id: 'b-1',
			signal: 'logs',
			name: 'Mask PII',
			description: 'Masks email addresses',
			steps: [{ type: 'mask', data: ['email'], maskWith: 'text' }],
			createdBy: 'admin@example.com',
			createdAt: '2027-01-02T00:00:00Z',
			updatedAt: '2027-01-02T00:00:00Z',
		};
		api.createBundle.mockResolvedValue(savedBundle);

		const onSaved = jest.fn();
		const onClose = jest.fn();
		render(
			<SaveBundleDialog
				signal="logs"
				steps={savedBundle.steps}
				onSaved={onSaved}
				onClose={onClose}
			/>,
			undefined,
			{ role: USER_ROLES.ADMIN },
		);

		await user.type(screen.getByTestId('bundle-name-field'), 'Mask PII');
		await user.type(
			screen.getByTestId('bundle-description-field'),
			'Masks email addresses',
		);
		await user.click(screen.getByRole('button', { name: 'Save bundle' }));

		await waitFor(() => {
			expect(api.createBundle).toHaveBeenCalledWith({
				signal: 'logs',
				name: 'Mask PII',
				description: 'Masks email addresses',
				steps: savedBundle.steps,
			});
			expect(onSaved).toHaveBeenCalledWith(savedBundle);
		});

		const onUse = jest.fn();
		const onDelete = jest.fn().mockResolvedValue(undefined);
		render(
			<Templates
				signal="logs"
				bundles={[savedBundle]}
				isAdmin
				onUse={onUse}
				onDeleteBundle={onDelete}
			/>,
		);

		await user.click(screen.getByTestId('blueprints-cat-saved'));
		expect(screen.getByTestId('bundle-card-Mask PII')).toBeInTheDocument();

		await user.click(screen.getByTestId('bundle-use-Mask PII'));
		expect(onUse).toHaveBeenCalledWith({
			name: 'Mask PII',
			description: 'Masks email addresses',
			steps: savedBundle.steps,
		});

		await user.click(screen.getByTestId('bundle-delete-Mask PII'));
		await waitFor(() => expect(onDelete).toHaveBeenCalledWith('b-1'));
	});

	it('configures primary pause, extra file destination, and conditional routing rule in DeliveryOptionsDialog', async () => {
		api.updateClusterDelivery.mockResolvedValue(prodCluster);
		const onClose = jest.fn();

		render(
			<DeliveryOptionsDialog cluster={prodCluster} onClose={onClose} />,
			undefined,
			{
				role: USER_ROLES.ADMIN,
			},
		);

		// Pause primary destination.
		await user.click(screen.getByTestId('delivery-primary-paused'));

		// Switch to Extra destinations tab and add a destination.
		await user.click(screen.getByTestId('delivery-tab-extras'));
		await user.click(screen.getByTestId('add-extra-destination'));
		const nameField = screen.getByTestId('extra-dest-name-0-field');
		await user.clear(nameField);
		await user.type(nameField, 'Backup OTLP');
		await user.type(
			screen.getByTestId('extra-dest-endpoint-0-field'),
			'https://backup.example.com:4318',
		);

		// Switch to Routing rules tab and add a conditional rule.
		await user.click(screen.getByTestId('delivery-tab-routing'));
		await user.click(screen.getByTestId('add-routing-rule'));
		await user.type(
			screen.getByTestId('routing-rule-condition-0-field'),
			"severity_text = 'ERROR'",
		);
		await user.click(screen.getByTestId('routing-rule-drop-primary-0'));

		await user.click(
			screen.getByRole('button', { name: 'Save delivery settings' }),
		);

		await waitFor(() => {
			expect(api.updateClusterDelivery).toHaveBeenCalledWith(
				prodCluster.id,
				expect.objectContaining({
					destinationConfig: expect.objectContaining({
						protocol: 'otlp_http',
						paused: true,
					}),
					extraDestinations: [
						expect.objectContaining({
							name: 'Backup OTLP',
							kind: 'otlp_http',
							endpoint: 'https://backup.example.com:4318',
							signals: ['logs'],
						}),
					],
					routingRules: [
						expect.objectContaining({
							signal: 'logs',
							condition: "severity_text = 'ERROR'",
							dropFromPrimary: true,
						}),
					],
				}),
			);
			expect(onClose).toHaveBeenCalled();
		});
	});

	it('hides label scope mode when ClusterPicker omits labelSelector, validates memory/batch/headers, and keeps routing refs aligned across ID edits', async () => {
		const { unmount } = render(
			<ClusterPicker
				clusters={[prodCluster]}
				allClusters
				clusterIds={[]}
				onChange={jest.fn()}
			/>,
		);
		await user.click(screen.getByTestId('pipeline-clusters'));
		expect(screen.queryByTestId('scope-mode-label')).not.toBeInTheDocument();
		unmount();

		api.updateClusterDelivery.mockResolvedValue(prodCluster);
		const onClose = jest.fn();
		render(
			<DeliveryOptionsDialog cluster={prodCluster} onClose={onClose} />,
			undefined,
			{
				role: USER_ROLES.ADMIN,
			},
		);

		// Memory spike without memory limit is rejected locally instead of silently dropped.
		await user.type(screen.getByTestId('delivery-memory-spike-field'), '64');
		await user.click(
			screen.getByRole('button', { name: 'Save delivery settings' }),
		);
		expect(screen.getByTestId('delivery-options-error')).toHaveTextContent(
			'Memory spike limit requires Memory limit',
		);
		await user.clear(screen.getByTestId('delivery-memory-spike-field'));

		// Batch max smaller than batch size is rejected locally.
		await user.type(screen.getByTestId('delivery-batch-size-field'), '500');
		await user.type(screen.getByTestId('delivery-batch-max-field'), '100');
		await user.click(
			screen.getByRole('button', { name: 'Save delivery settings' }),
		);
		expect(screen.getByTestId('delivery-options-error')).toHaveTextContent(
			'Batch max size must be between 500',
		);
		await user.clear(screen.getByTestId('delivery-batch-size-field'));
		await user.clear(screen.getByTestId('delivery-batch-max-field'));

		// Comma-separated static headers parse into separate keys.
		await user.type(
			screen.getByTestId('delivery-headers-field'),
			'x-env=prod, x-team=core',
		);

		// Add two destinations, delete the first, add another -> unused ID dest-1, no collision with dest-2.
		await user.click(screen.getByTestId('delivery-tab-extras'));
		await user.click(screen.getByTestId('add-extra-destination'));
		await user.click(screen.getByTestId('add-extra-destination'));
		await user.click(screen.getByTestId('extra-dest-remove-0'));
		await user.click(screen.getByTestId('add-extra-destination'));
		expect(screen.getByTestId('extra-dest-id-0-field')).toHaveValue('dest-2');
		expect(screen.getByTestId('extra-dest-id-1-field')).toHaveValue('dest-1');

		await user.type(
			screen.getByTestId('extra-dest-endpoint-0-field'),
			'https://a.example.com:4318',
		);
		await user.type(
			screen.getByTestId('extra-dest-endpoint-1-field'),
			'https://b.example.com:4318',
		);

		// Create a routing rule targeting dest-2, then clear and rename dest-2 to "backup.dest" -> rule must map to slugified "backup-dest".
		await user.click(screen.getByTestId('delivery-tab-routing'));
		await user.click(screen.getByTestId('add-routing-rule'));
		await user.type(
			screen.getByTestId('routing-rule-condition-0-field'),
			"severity_text = 'ERROR'",
		);
		await user.click(screen.getByTestId('delivery-tab-extras'));
		const idField = screen.getByTestId('extra-dest-id-0-field');
		await user.clear(idField);
		await user.type(idField, 'backup.dest');

		await user.click(
			screen.getByRole('button', { name: 'Save delivery settings' }),
		);
		await waitFor(() => {
			expect(api.updateClusterDelivery).toHaveBeenCalledWith(
				prodCluster.id,
				expect.objectContaining({
					destinationConfig: expect.objectContaining({
						headers: { 'x-env': 'prod', 'x-team': 'core' },
					}),
					extraDestinations: expect.arrayContaining([
						expect.objectContaining({ id: 'backup-dest' }),
						expect.objectContaining({ id: 'dest-1' }),
					]),
					routingRules: [
						expect.objectContaining({
							destinationIds: ['backup-dest'],
						}),
					],
				}),
			);
		});
	});
});
