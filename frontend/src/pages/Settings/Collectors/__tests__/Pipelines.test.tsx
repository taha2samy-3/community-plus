import {
	NO_DELAY_USER_EVENT,
	render,
	screen,
	userEvent,
	waitFor,
} from 'tests/test-utils';
import * as collectorsApi from 'api/collectors';
import type { CollectorPipeline } from 'api/collectors';
import { USER_ROLES } from 'types/roles';

import SignalPipelines from '../components/PipelinesTab/SignalPipelines';
import { cluster, version } from './fixtures';

jest.mock('api/collectors');

const api = jest.mocked(collectorsApi);

const pipeline: CollectorPipeline = {
	id: 'p1',
	signal: 'metrics',
	name: 'no-pods',
	description: '',
	enabled: true,
	metricRules: [{ type: 'drop_label', label: 'pod', match: '^http_' }],
	allClusters: true,
	clusterIds: [],
	clusters: [
		{
			clusterId: 'c1',
			clusterName: 'prod-eu',
			state: 'failed',
			error: 'cannot start',
		},
	],
	createdBy: 'admin@example.com',
	updatedBy: 'admin@example.com',
	createdAt: '2027-01-01T00:00:00Z',
	updatedAt: '2027-01-01T00:00:00Z',
};

const asAdmin = (): void => {
	render(<SignalPipelines signal="metrics" />, undefined, {
		role: USER_ROLES.ADMIN,
	});
};

describe('SignalPipelines', () => {
	const user = userEvent.setup(NO_DELAY_USER_EVENT);

	beforeEach(() => {
		jest.resetAllMocks();
		api.listClusters.mockResolvedValue([cluster]);
		api.listPipelines.mockResolvedValue([pipeline]);
	});

	it('tries the rules, then saves them', async () => {
		api.listPipelines.mockResolvedValue([]);
		api.createPipeline.mockResolvedValue(pipeline);
		api.previewMetricsRules.mockResolvedValue({
			sampleSource: 'live',
			beforeCount: 4,
			afterCount: 4,
			droppedCount: 0,
			uniqueSeriesBefore: 4,
			uniqueSeriesAfter: 1,
			reductionPercent: 75,
			diffs: [],
			generatedYaml: '',
		});
		asAdmin();

		await user.click(await screen.findByTestId('add-pipeline'));
		await user.click(screen.getByTestId('pipeline-name-field'));
		await user.paste('no-go');
		await user.click(screen.getByTestId('rule-match-0-field'));
		await user.paste('^go_');
		await user.click(screen.getByTestId('preview-metric-field'));
		await user.paste('go_threads');
		await user.click(screen.getByTestId('preview-run'));

		const rules = [{ type: 'drop_metric', match: '^go_' }];
		expect(await screen.findByTestId('preview-summary')).toHaveTextContent(
			'4 series become 1 (75% fewer), 0 of 4 samples dropped',
		);
		expect(api.previewMetricsRules.mock.calls[0][0]).toMatchObject({
			metricName: 'go_threads',
			rules,
		});

		await user.click(screen.getByTestId('collectors-form-submit'));
		await waitFor(() =>
			expect(api.createPipeline.mock.calls[0][0]).toMatchObject({
				signal: 'metrics',
				name: 'no-go',
				enabled: true,
				allClusters: true,
				metricRules: rules,
			}),
		);
		expect(await screen.findByTestId('collectors-empty')).toBeInTheDocument();
	});

	it('does not send values of a rule type that was replaced', async () => {
		asAdmin();

		await user.click(await screen.findByTestId('pipeline-open-no-pods'));
		await user.click(screen.getByTestId('rule-type-0'));
		await user.click(await screen.findByRole('option', { name: 'Drop metric' }));
		await user.click(screen.getByTestId('preview-run'));

		await waitFor(() =>
			expect(api.previewMetricsRules.mock.calls[0][0].rules).toStrictEqual([
				expect.objectContaining({
					type: 'drop_metric',
					match: '^http_',
					label: undefined,
				}),
			]),
		);
	});

	it('shows the reason when the preview is refused', async () => {
		api.previewMetricsRules.mockRejectedValue(new Error('invalid regex'));
		asAdmin();

		await user.click(await screen.findByTestId('pipeline-open-no-pods'));
		await user.click(screen.getByTestId('preview-run'));
		expect(await screen.findByTestId('preview-error')).toHaveTextContent(
			'invalid regex',
		);
	});

	it('only tries the rules on the clusters of the pipeline', async () => {
		api.listPipelines.mockResolvedValue([
			{ ...pipeline, allClusters: false, clusterIds: ['c1'] },
		]);
		api.previewMetricsRules.mockRejectedValue(new Error('no data'));
		asAdmin();

		await user.click(await screen.findByTestId('pipeline-open-no-pods'));
		expect(screen.getByTestId('preview-scope')).toHaveTextContent(
			'Only data of prod-eu.',
		);
		await user.click(screen.getByTestId('preview-run'));
		await waitFor(() =>
			expect(api.previewMetricsRules.mock.calls[0][0].clusterIds).toStrictEqual([
				'c1',
			]),
		);
	});

	it('does not try the rules on all clusters when the chosen one was deleted', async () => {
		api.listPipelines.mockResolvedValue([
			{ ...pipeline, allClusters: false, clusterIds: ['deleted'] },
		]);
		asAdmin();

		await user.click(await screen.findByTestId('pipeline-open-no-pods'));
		expect(screen.getByTestId('preview-scope')).toHaveTextContent(
			'No cluster is chosen',
		);
		await user.click(screen.getByTestId('preview-run'));
		expect(api.previewMetricsRules).not.toHaveBeenCalled();
	});

	it('shows where a pipeline failed and changes nothing else when it is turned off', async () => {
		api.switchPipeline.mockResolvedValue(pipeline);
		asAdmin();

		expect(
			await screen.findByTestId('pipeline-state-no-pods-prod-eu'),
		).toHaveTextContent('Failed');
		expect(screen.getByText('cannot start')).toBeInTheDocument();
		expect(screen.getByText('Drop label: pod, ^http_')).toBeInTheDocument();

		await user.click(screen.getByRole('switch'));
		await waitFor(() =>
			expect(api.switchPipeline).toHaveBeenCalledWith('p1', false),
		);
		expect(api.updatePipeline).not.toHaveBeenCalled();
	});

	it('shows where a pipeline that is off still runs', async () => {
		api.listPipelines.mockResolvedValue([
			{
				...pipeline,
				enabled: false,
				clusters: [{ clusterId: 'c1', clusterName: 'prod-eu', state: 'removing' }],
			},
		]);
		asAdmin();

		expect(
			await screen.findByTestId('pipeline-state-no-pods-prod-eu'),
		).toHaveTextContent('Runs until you apply');
	});

	it('hides a result when the rules change', async () => {
		api.previewMetricsRules.mockResolvedValue({
			sampleSource: 'live',
			beforeCount: 1,
			afterCount: 1,
			droppedCount: 0,
			uniqueSeriesBefore: 1,
			uniqueSeriesAfter: 1,
			reductionPercent: 0,
			diffs: [],
		});
		asAdmin();

		await user.click(await screen.findByTestId('pipeline-open-no-pods'));
		await user.click(screen.getByTestId('preview-run'));
		expect(await screen.findByTestId('preview-result')).toBeInTheDocument();
		await user.type(screen.getByTestId('rule-match-0-field'), 'x');
		expect(screen.queryByTestId('preview-result')).not.toBeInTheDocument();
	});

	it('applies to the chosen cluster, or to all that do not have the saved settings', async () => {
		api.listClusters.mockResolvedValue([
			cluster,
			{ ...cluster, id: 'c2', name: 'staging', unappliedChanges: true },
			{ ...cluster, id: 'c3', name: 'dev', configState: 'failed' },
		]);
		api.applyClusterConfig.mockResolvedValue(version);
		asAdmin();

		expect(
			await screen.findByTestId('pipelines-waiting-staging'),
		).toHaveTextContent('not applied yet');
		expect(
			screen.queryByTestId('pipelines-waiting-prod-eu'),
		).not.toBeInTheDocument();
		await user.click(screen.getByTestId('pipelines-apply-staging'));
		await waitFor(() =>
			expect(api.applyClusterConfig.mock.calls).toStrictEqual([['c2']]),
		);
		await user.click(screen.getByTestId('pipelines-apply-all'));
		await waitFor(() =>
			expect(api.applyClusterConfig.mock.calls).toStrictEqual([
				['c2'],
				['c2'],
				['c3'],
			]),
		);
	});

	it('moves a pipeline', async () => {
		api.listPipelines.mockResolvedValue([
			pipeline,
			{ ...pipeline, id: 'p2', name: 'second' },
		]);
		asAdmin();

		await user.click(await screen.findByTestId('pipeline-down-no-pods'));
		await waitFor(() =>
			expect(api.reorderPipelines).toHaveBeenCalledWith('metrics', ['p2', 'p1']),
		);
	});

	it('starts from a template and shows what it does to all logs', async () => {
		api.listPipelines.mockResolvedValue([]);
		api.createPipeline.mockResolvedValue({ ...pipeline, signal: 'logs' });
		const log = {
			timestamp: '2027-01-01T00:00:00Z',
			serviceName: 'pay',
			severity: 'INFO',
			severityNumber: 9,
			body: 'paid by a@b.com',
		};
		api.previewLogsRules.mockResolvedValue({
			sampleSource: 'live',
			beforeCount: 2,
			afterCount: 1,
			droppedCount: 1,
			reductionPercent: 50,
			effect: { total: 12000, dropped: 9000, reductionPercent: 75 },
			diffs: [
				{
					before: log,
					after: { ...log, body: 'paid by ****' },
					dropped: false,
					steps: [{ pipeline: 'first', rule: 3, text: 'hid email in the text' }],
				},
				{
					before: log,
					dropped: true,
					steps: [
						{
							pipeline: 'Keep errors and 10% of the rest',
							rule: 1,
							text: 'not in the sample of 10%',
							dropped: true,
						},
					],
				},
			],
		});
		render(<SignalPipelines signal="logs" />, undefined, {
			role: USER_ROLES.ADMIN,
		});

		await user.click(await screen.findByTestId('add-pipeline'));
		await user.click(
			screen.getByTestId('template-Keep errors and 10% of the rest'),
		);
		await user.click(screen.getByTestId('rule-add'));
		await user.click(screen.getByTestId('preview-run'));

		expect(await screen.findByTestId('preview-summary')).toHaveTextContent(
			'12,000 logs of the last 15m become 3,000 (75% fewer). This pipeline alone. Of the newest 2 logs, 1 dropped and 1 changed.',
		);
		expect(screen.getByText('paid by ****')).toBeInTheDocument();
		expect(
			screen.getAllByRole('listitem').map((e) => e.textContent),
		).toStrictEqual(
			expect.arrayContaining([
				'first, rule 3: hid email in the text',
				'Rule 1: not in the sample of 10%',
			]),
		);

		await user.click(screen.getByLabelText('Remove rule 2'));
		await user.click(screen.getByTestId('collectors-form-submit'));
		await waitFor(() =>
			expect(api.createPipeline.mock.calls[0][0]).toMatchObject({
				signal: 'logs',
				name: 'Keep errors and 10% of the rest',
				logRules: [
					{ type: 'sample_log', samplePercent: 10, belowSeverity: 'ERROR' },
				],
			}),
		);
	});

	it('runs the rules in the order that the user sets', async () => {
		const first = { type: 'drop_log' as const, bodyMatch: 'health' };
		const second = { type: 'remove_attribute' as const, attribute: 'token' };
		api.listPipelines.mockResolvedValue([
			{ ...pipeline, signal: 'logs', logRules: [first, second] },
		]);
		const onEditingChange = jest.fn();
		render(
			<SignalPipelines signal="logs" onEditingChange={onEditingChange} />,
			undefined,
			{ role: USER_ROLES.ADMIN },
		);

		await user.click(await screen.findByTestId('pipeline-open-no-pods'));
		expect(onEditingChange).toHaveBeenLastCalledWith(true);
		await user.click(screen.getByLabelText('Move rule 1 up'));
		await user.click(screen.getByLabelText('Move rule 2 up'));
		await user.click(screen.getByTestId('preview-run'));

		await waitFor(() =>
			expect(api.previewLogsRules.mock.calls[0][0]).toMatchObject({
				pipeline: { id: 'p1', name: 'no-pods' },
				rules: [second, first],
			}),
		);
		await user.click(screen.getByText('Cancel'));
		expect(onEditingChange).toHaveBeenLastCalledWith(false);
	});

	it('lets a viewer look and try, but not change', async () => {
		render(<SignalPipelines signal="metrics" />, undefined, {
			role: USER_ROLES.VIEWER,
		});

		await user.click(await screen.findByTestId('pipeline-open-no-pods'));
		expect(screen.getByTestId('preview-run')).toBeInTheDocument();
		expect(
			screen.queryByTestId('collectors-form-submit'),
		).not.toBeInTheDocument();
		await user.click(screen.getByTestId('pipeline-back'));
		expect(
			screen.queryByTestId('pipeline-delete-no-pods'),
		).not.toBeInTheDocument();
	});
});
