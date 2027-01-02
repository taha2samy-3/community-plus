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
		});
		expect(onSaved).toHaveBeenCalledWith(savedBundle);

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
		});
		expect(onClose).toHaveBeenCalled();
	});
});
