import {
	NO_DELAY_USER_EVENT,
	render,
	screen,
	userEvent,
	waitFor,
} from 'tests/test-utils';
import * as collectorsApi from 'api/collectors';

import MetricsPreview from '../components/ProcessingTab/MetricsPreview';

jest.mock('api/collectors');

const api = jest.mocked(collectorsApi);

describe('MetricsPreview', () => {
	const user = userEvent.setup(NO_DELAY_USER_EVENT);

	beforeEach(() => jest.resetAllMocks());

	it('sends the filters and rules, then sums up the result', async () => {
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
		render(<MetricsPreview />);

		await user.click(screen.getByTestId('preview-metric-field'));
		await user.paste('http_requests_total');
		await user.click(screen.getByTestId('preview-run'));

		await waitFor(() =>
			expect(api.previewMetricsRules.mock.calls[0][0]).toEqual({
				window: '15m',
				metricName: 'http_requests_total',
				jobName: undefined,
				rules: [{ type: 'drop_label', label: 'instance' }],
			}),
		);
		expect(await screen.findByTestId('preview-summary')).toHaveTextContent(
			'4 series become 1 (75% fewer), 0 of 4 samples dropped',
		);
	});

	it('does not send values of a rule type that was replaced', async () => {
		render(<MetricsPreview />);

		await user.click(screen.getByTestId('rule-type-0'));
		await user.click(await screen.findByRole('option', { name: 'Drop metric' }));
		await user.click(screen.getByTestId('rule-match-0-field'));
		await user.paste('^go_');
		await user.click(screen.getByTestId('preview-run'));

		await waitFor(() =>
			expect(api.previewMetricsRules.mock.calls[0][0].rules).toStrictEqual([
				expect.objectContaining({
					type: 'drop_metric',
					match: '^go_',
					label: undefined,
				}),
			]),
		);
	});

	it('shows the reason when the preview is refused', async () => {
		api.previewMetricsRules.mockRejectedValue(new Error('invalid regex'));
		render(<MetricsPreview />);

		await user.click(screen.getByTestId('preview-run'));
		expect(await screen.findByTestId('preview-error')).toHaveTextContent(
			'invalid regex',
		);
	});
});
