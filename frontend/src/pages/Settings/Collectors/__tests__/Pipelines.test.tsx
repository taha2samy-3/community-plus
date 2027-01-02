import {
	act,
	NO_DELAY_USER_EVENT,
	render,
	screen,
	userEvent,
	waitFor,
} from 'tests/test-utils';
import * as collectorsApi from 'api/collectors';
import getLogPipelines from 'api/pipeline/get';
import type { Pipeline } from 'types/api/pipeline/def';
import { USER_ROLES } from 'types/roles';

import SignalPipelines from '../components/PipelinesTab/SignalPipelines';
import {
	cluster,
	movable,
	oldPipelines,
	pipeline,
	preview,
	telemetry,
	version,
} from './fixtures';

jest.mock('api/collectors');
jest.mock('api/pipeline/get');

const api = jest.mocked(collectorsApi);

const open = (query = '', role: string = USER_ROLES.ADMIN): void => {
	render(<SignalPipelines signal="logs" />, undefined, {
		role,
		initialRoute: `/?${query}`,
	});
};

describe('SignalPipelines', () => {
	const user = userEvent.setup(NO_DELAY_USER_EVENT);

	beforeEach(() => {
		jest.resetAllMocks();
		api.listClusters.mockResolvedValue([cluster]);
		api.listPipelines.mockResolvedValue([pipeline]);
		api.listSnapshots.mockResolvedValue([]);
		api.listBundles.mockResolvedValue([]);
		api.getTelemetry.mockResolvedValue(telemetry);
		api.previewPipeline.mockResolvedValue(preview);
	});

	it('shows what each step does to real data', async () => {
		open('pipeline=p1');

		await waitFor(() =>
			expect(screen.getByTestId('step-2-effect')).toHaveTextContent('15K'),
		);
		expect(screen.getByTestId('steps-arrived')).toHaveTextContent('20K');
		expect(screen.getByTestId('steps-left')).toHaveTextContent('5,000');
		expect(screen.getByTestId('steps-reduction')).toHaveTextContent(
			'75% fewer logs',
		);
		expect(screen.getByTestId('after-user')).toHaveTextContent('42');
		expect(api.previewPipeline.mock.calls[0][1]).toMatchObject({
			filter: pipeline.filter,
			steps: pipeline.steps,
			pipeline: { id: 'p1' },
		});
	});

	it('turns a click on a field into a step, and saves it', async () => {
		api.updatePipeline.mockResolvedValue(pipeline);
		open('pipeline=p1');

		await user.click(await screen.findByTestId('field-user'));
		await user.click(await screen.findByTestId('field-mask'));
		expect(screen.getByTestId('step-3')).toHaveTextContent('hide user');

		await user.click(screen.getByTestId('save-pipeline'));
		await waitFor(() =>
			expect(api.updatePipeline).toHaveBeenCalledWith(
				'p1',
				expect.objectContaining({
					filter: pipeline.filter,
					enabled: true,
					steps: [
						...pipeline.steps.map((step) => expect.objectContaining(step)),
						expect.objectContaining({
							type: 'set',
							fields: [{ to: 'user', value: '****', ifExists: 'only' }],
						}),
					],
				}),
			),
		);
		expect(await screen.findByTestId('pipelines-table')).toBeInTheDocument();
	});

	it('does not save a step that is not ready', async () => {
		open('pipeline=new');

		await user.type(await screen.findByTestId('pipeline-name-field'), 'noise');
		await user.click(screen.getByTestId('add-step'));
		await user.click(await screen.findByTestId('add-step-drop'));

		expect(screen.getByText('Step 1: Enter what to drop')).toBeInTheDocument();
		expect(screen.getByTestId('save-pipeline')).toHaveAttribute(
			'aria-disabled',
			'true',
		);
		expect(api.createPipeline).not.toHaveBeenCalled();
	});

	it('starts from a template', async () => {
		api.createPipeline.mockResolvedValue(pipeline);
		open('pipeline=new');

		await user.click(await screen.findByTestId('template-0'));
		await user.click(screen.getByTestId('save-pipeline'));
		await waitFor(() =>
			expect(api.createPipeline).toHaveBeenCalledWith(
				expect.objectContaining({
					signal: 'logs',
					name: 'Read JSON logs',
					allClusters: true,
					steps: [
						expect.objectContaining({ type: 'parse', format: 'json' }),
						expect.objectContaining({ type: 'severity', from: 'level' }),
					],
				}),
			),
		);
	});

	it('saves and replays a snapshot recording', async () => {
		const savedSnapshot: collectorsApi.CollectorSnapshot = {
			id: 'snap-1',
			signal: 'logs',
			name: 'baseline-logs',
			sampleCount: preview.samples.length,
			createdBy: 'admin@example.com',
			createdAt: '2027-01-01T00:00:00Z',
		};
		api.previewPipeline.mockImplementation(async (_signal, req) => ({
			...preview,
			sampleSource: req.snapshotId ? 'snapshot' : 'live',
		}));
		api.createSnapshot.mockResolvedValue(savedSnapshot);
		api.listSnapshots
			.mockResolvedValueOnce([])
			.mockResolvedValue([savedSnapshot]);
		open('pipeline=p1');

		await user.click(await screen.findByTestId('snapshot-save'));
		await user.type(
			await screen.findByTestId('snapshot-name-field'),
			'baseline-logs',
		);
		await user.click(screen.getByTestId('collectors-form-submit'));

		await waitFor(() =>
			expect(api.createSnapshot).toHaveBeenCalledWith({
				signal: 'logs',
				name: 'baseline-logs',
				samples: preview.samples.map((item) => item.before),
			}),
		);
		await waitFor(() =>
			expect(screen.getByTestId('snapshot-active-note')).toHaveTextContent(
				'Replaying saved snapshot "baseline-logs"',
			),
		);
		expect(screen.queryByTestId('snapshot-save')).not.toBeInTheDocument();
		await waitFor(() =>
			expect(
				api.previewPipeline.mock.calls.some(
					([, req]) => req.snapshotId === 'snap-1',
				),
			).toBe(true),
		);
	});

	it('explains stale snapshot samples while switching back to live data', async () => {
		const savedSnapshot: collectorsApi.CollectorSnapshot = {
			id: 'snap-1',
			signal: 'logs',
			name: 'baseline-logs',
			sampleCount: preview.samples.length,
			createdBy: 'admin@example.com',
			createdAt: '2027-01-01T00:00:00Z',
		};
		let shouldHoldLive = false;
		let resolveLive: ((value: collectorsApi.PreviewResponse) => void) | undefined;
		api.listSnapshots.mockResolvedValue([savedSnapshot]);
		api.previewPipeline.mockImplementation(async (_signal, req) => {
			if (req.snapshotId) {
				return { ...preview, sampleSource: 'snapshot', notes: [] };
			}
			if (shouldHoldLive) {
				return new Promise((resolve) => {
					resolveLive = resolve;
				});
			}
			return { ...preview, sampleSource: 'live', notes: [] };
		});
		open('pipeline=p1');

		await user.click(await screen.findByTestId('preview-source'));
		await user.click(
			await screen.findByRole('option', {
				name: `baseline-logs (${preview.samples.length})`,
			}),
		);
		await waitFor(() =>
			expect(screen.getByTestId('snapshot-active-note')).toHaveTextContent(
				'Replaying saved snapshot "baseline-logs"',
			),
		);

		shouldHoldLive = true;
		await user.click(screen.getByTestId('preview-source'));
		await user.click(await screen.findByRole('option', { name: 'Live data' }));

		expect(
			await screen.findByTestId('snapshot-switching-note'),
		).toHaveTextContent(
			'Loading live data… Below is the last result from the previous source.',
		);
		act(() => resolveLive?.({ ...preview, sampleSource: 'live', notes: [] }));
		await waitFor(() =>
			expect(
				screen.queryByTestId('snapshot-switching-note'),
			).not.toBeInTheDocument(),
		);
	});

	it('starts from the ClickHouse Log Hygiene blueprint', async () => {
		api.createPipeline.mockResolvedValue(pipeline);
		open('pipeline=new');

		await user.click(await screen.findByTestId('template-4'));
		await user.click(screen.getByTestId('save-pipeline'));
		await waitFor(() =>
			expect(api.createPipeline).toHaveBeenCalledWith(
				expect.objectContaining({
					signal: 'logs',
					name: 'ClickHouse Log Hygiene',
					steps: expect.arrayContaining([
						expect.objectContaining({ type: 'severity_filter', minSeverity: 'INFO' }),
						expect.objectContaining({
							type: 'dedup',
							interval: '30s',
							logCountAttribute: 'dedup_count',
						}),
					]),
				}),
			),
		);
	});

	it('keeps the last result when a later preview fails', async () => {
		open('pipeline=p1');
		await waitFor(() =>
			expect(screen.getByTestId('step-2-effect')).toHaveTextContent('15K'),
		);

		api.previewPipeline.mockRejectedValue(new Error('invalid regex'));
		await user.click(screen.getByTestId('preview-refresh'));
		expect(await screen.findByTestId('preview-error')).toHaveTextContent(
			'invalid regex',
		);
		expect(screen.getByTestId('steps-left')).toHaveTextContent('5,000');
	});

	it('asks before it leaves changes behind', async () => {
		open('pipeline=p1');

		await user.type(await screen.findByTestId('pipeline-name-field'), '2');
		await user.click(screen.getByTestId('pipeline-back'));
		expect(screen.getByTestId('pipeline-editor')).toBeInTheDocument();
		await user.click(await screen.findByTestId('leave-pipeline-confirm'));
		expect(await screen.findByTestId('pipelines-table')).toBeInTheDocument();
	});

	it('keeps changes when the browser goes back', async () => {
		open();
		await user.click(await screen.findByTestId('pipeline-open-checkout'));
		await user.type(await screen.findByTestId('pipeline-name-field'), '2');

		act(() => window.history.back());
		await user.click(await screen.findByTestId('leave-pipeline-cancel'));
		expect(screen.getByTestId('pipeline-name-field')).toHaveValue('checkout2');

		// The router puts the address back in a later task.
		await waitFor(() => expect(window.location.search).toContain('pipeline=p1'));
		act(() => window.history.back());
		await user.click(await screen.findByTestId('leave-pipeline-confirm'));
		expect(await screen.findByTestId('pipelines-table')).toBeInTheDocument();
	});

	it('counts a step where it stands now, before the next preview', async () => {
		open('pipeline=p1');
		await waitFor(() =>
			expect(screen.getByTestId('step-2-effect')).toHaveTextContent('15K'),
		);

		await user.click(screen.getByTestId('step-1-toggle'));
		await user.click(screen.getByTestId('step-1-delete'));
		expect(screen.getByTestId('step-1-effect')).toHaveTextContent('15K');
	});

	it('removes the right row of a map', async () => {
		const values = [
			{ from: ['500'], to: 'failed' },
			{ from: ['200'], to: 'fine' },
		];
		api.listPipelines.mockResolvedValue([
			{ ...pipeline, steps: [{ type: 'map', from: 'code', values }] },
		]);
		open('pipeline=p1');

		await user.click(await screen.findByTestId('step-1-toggle'));
		await user.click(screen.getByTestId('step-1-remove-0'));
		expect(screen.getByTestId('step-1-when-0')).toHaveTextContent('200');
		expect(screen.getByTestId('step-1-value-0-field')).toHaveValue('fine');
	});

	it('shows where a pipeline failed, and switches it without touching its steps', async () => {
		api.listPipelines.mockResolvedValue([
			{
				...pipeline,
				clusters: [
					{
						clusterId: 'c1',
						clusterName: 'prod-eu',
						state: 'failed',
						error: 'cannot start',
					},
				],
			},
		]);
		api.switchPipeline.mockResolvedValue(pipeline);
		open();

		expect(
			await screen.findByTestId('pipeline-state-checkout-prod-eu'),
		).toHaveTextContent('Failed');
		expect(screen.getByText('cannot start')).toBeInTheDocument();
		await waitFor(() =>
			expect(screen.getByTestId('pipeline-dropped-checkout')).toHaveTextContent(
				'600',
			),
		);

		await user.click(screen.getByTestId('pipeline-enabled-checkout'));
		await waitFor(() =>
			expect(api.switchPipeline).toHaveBeenCalledWith('p1', false),
		);
		expect(api.updatePipeline).not.toHaveBeenCalled();
	});

	it('moves a pipeline', async () => {
		api.listPipelines.mockResolvedValue([
			pipeline,
			{ ...pipeline, id: 'p2', name: 'second' },
		]);
		open();

		await user.click(await screen.findByTestId('pipeline-down-checkout'));
		await waitFor(() =>
			expect(api.reorderPipelines).toHaveBeenCalledWith('logs', ['p2', 'p1']),
		);
	});

	it('applies to every cluster that does not have the saved settings', async () => {
		api.listClusters.mockResolvedValue([
			cluster,
			{ ...cluster, id: 'c2', name: 'staging', unappliedChanges: true },
			{ ...cluster, id: 'c3', name: 'dev', configState: 'failed' },
		]);
		api.applyClusterConfig.mockResolvedValue(version);
		open();

		expect(
			await screen.findByTestId('pipelines-waiting-staging'),
		).toHaveTextContent('not applied yet');
		expect(
			screen.queryByTestId('pipelines-waiting-prod-eu'),
		).not.toBeInTheDocument();
		await user.click(screen.getByTestId('pipelines-apply-all'));
		await waitFor(() =>
			expect(api.applyClusterConfig.mock.calls).toStrictEqual([['c2'], ['c3']]),
		);
	});

	it('copies the log pipelines of SigNoz to the chosen clusters', async () => {
		jest.mocked(getLogPipelines).mockResolvedValue({
			statusCode: 200,
			error: null,
			message: 'success',
			payload: oldPipelines as Pipeline,
		});
		api.convertLogPipelines.mockResolvedValue(movable);
		open();

		await user.click(await screen.findByTestId('move-pipelines'));
		expect(await screen.findByTestId('move-0')).toHaveTextContent(
			'Replaces the pipeline with this name here.',
		);
		expect(screen.getByTestId('move-1')).toHaveTextContent('Not complete');
		expect(screen.getByTestId('move-2-choose')).toHaveAttribute(
			'aria-disabled',
			'true',
		);

		await user.click(screen.getByTestId('pipeline-clusters'));
		await user.click(await screen.findByTestId('pipeline-all-clusters'));
		await user.click(await screen.findByTestId('pipeline-in-prod-eu'));
		await user.click(screen.getByTestId('collectors-form-submit'));
		await waitFor(() => expect(api.importSettings).toHaveBeenCalledTimes(1));
		const [{ yaml, dryRun }] = api.importSettings.mock.calls[0];
		expect(dryRun).toBe(false);
		expect(JSON.parse(yaml)).toStrictEqual({
			version: 1,
			pipelines: [
				{
					signal: 'logs',
					name: 'checkout',
					enabled: true,
					filter: "service.name = 'checkout'",
					steps: movable[0].steps,
					allClusters: false,
					clusters: ['prod-eu'],
				},
			],
		});
	});

	it('reads a time in any layout, and tells when the layout is missing', async () => {
		api.listPipelines.mockResolvedValue([
			{
				...pipeline,
				steps: [{ type: 'time', from: 'ts', format: '%Y-%m-%d %H:%M:%S,%f' }],
			},
		]);
		open('pipeline=p1');

		await user.click(await screen.findByTestId('step-1-toggle'));
		expect(screen.getByTestId('step-1-layout')).toHaveTextContent(
			'%Y-%m-%d %H:%M:%S,%f',
		);
		expect(screen.getByTestId('step-1-timezone')).toBeInTheDocument();
	});

	it('links logs to traces', async () => {
		open('pipeline=new');

		await user.type(await screen.findByTestId('pipeline-name-field'), 'links');
		await user.click(screen.getByTestId('add-step'));
		await user.click(await screen.findByTestId('add-step-trace'));
		expect(screen.getByTestId('step-1-traceIdFrom')).toHaveTextContent(
			'attribute.trace_id',
		);
		await user.click(screen.getByTestId('save-pipeline'));
		await waitFor(() =>
			expect(api.createPipeline).toHaveBeenCalledWith(
				expect.objectContaining({
					steps: [
						expect.objectContaining({
							type: 'trace',
							traceIdFrom: 'attribute.trace_id',
							spanIdFrom: 'attribute.span_id',
						}),
					],
				}),
			),
		);
	});

	it('lets a viewer look and try, but not change', async () => {
		open('pipeline=p1', USER_ROLES.VIEWER);

		expect(await screen.findByTestId('steps')).toBeInTheDocument();
		expect(screen.queryByTestId('save-pipeline')).not.toBeInTheDocument();
		await user.click(screen.getByTestId('pipeline-back'));
		expect(await screen.findByTestId('pipeline-checkout')).toBeInTheDocument();
		expect(
			screen.queryByTestId('pipeline-delete-checkout'),
		).not.toBeInTheDocument();
	});
});
