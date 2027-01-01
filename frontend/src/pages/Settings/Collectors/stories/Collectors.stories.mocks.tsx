/**
 * AI-owned. Generated and maintained by the `signoz-page-story` skill.
 * Do not hand-edit: regenerate instead.
 */

import type { PipelineSignal, PreviewRequest } from 'api/collectors';
import ROUTES from 'constants/routes';
import { rest } from 'msw';

import {
	choiceControl,
	countControl,
	toggleControl,
} from '@/storybook/controls/controls';
import { defineStoryMocks } from '@/storybook/controls/defineStoryMocks';
import type { MockRequest, MockResolver } from '@/storybook/msw/types';

import { STATUS_WINDOWS } from '../constants';
import {
	buildChanges,
	buildClusters,
	buildCollectors,
	buildPipelines,
	buildPreview,
	buildTelemetry,
	buildVersions,
	MOVABLE,
	type SettingsState,
	SOURCES,
} from './__story_mockdata__/collectors';

const PAGE = 'Collectors · page';
const DATA = 'Collectors · data';
const API = 'http://localhost/api/v1/collectors';

const PAGES = {
	overview: 'tab=overview',
	collectors: 'tab=clusters',
	sources: 'tab=sources',
	pipelines: 'tab=pipelines',
	'pipeline editor': 'tab=pipelines&pipeline=checkout',
	'time and trace steps': 'tab=pipelines&pipeline=payments',
	'new pipeline': 'tab=pipelines&pipeline=new',
	review: 'view=review&cluster=prod-eu',
	'older version': 'view=review&cluster=prod-eu&version=6',
	'add collectors': 'view=add',
	'one collector': 'view=collector&cluster=prod-eu&collector=prod-eu-node-1',
};
type PageName = keyof typeof PAGES;
const PAGE_NAMES: PageName[] = [
	'overview',
	'collectors',
	'sources',
	'pipelines',
	'pipeline editor',
	'time and trace steps',
	'new pipeline',
	'review',
	'older version',
	'add collectors',
	'one collector',
];
const SETTINGS: SettingsState[] = ['up to date', 'changes to apply', 'failed'];
const SIGNALS: PipelineSignal[] = ['logs', 'traces', 'metrics'];

const signalOf = (value: string | null): PipelineSignal =>
	SIGNALS.find((signal) => signal === value) ?? 'logs';

export const collectorsMocks = defineStoryMocks({
	controls: {
		page: choiceControl<PageName>('Page', {
			group: PAGE,
			options: PAGE_NAMES,
			value: 'overview',
		}),
		clusters: countControl('Clusters', { group: DATA, value: 2, max: 3 }),
		hasPipelines: toggleControl('Pipelines', { group: DATA, value: true }),
		settings: choiceControl<SettingsState>('Settings of the first cluster', {
			group: DATA,
			options: SETTINGS,
			value: 'changes to apply',
		}),
	},
	handlers: ({ clusters, hasPipelines, settings }, response) => {
		const data = (build: (req: MockRequest) => unknown): MockResolver =>
			response.json(async (req) => ({
				status: 'success',
				data: await build(req),
			}));
		return [
			rest.get(
				`${API}/clusters`,
				data(() => buildClusters(clusters, settings)),
			),
			rest.get(
				`${API}/clusters/:id/versions`,
				data((req) => buildVersions(String(req.params.id))),
			),
			rest.get(
				`${API}/clusters/:id/changes`,
				data((req) =>
					buildChanges(
						Number(req.url.searchParams.get('version')) || null,
						settings,
					),
				),
			),
			rest.get(
				`${API}/clusters/:id`,
				data((req) => ({
					...buildClusters(clusters, settings).find(
						({ id }) => id === req.params.id,
					),
					collectors: buildCollectors(String(req.params.id)),
				})),
			),
			rest.get(
				`${API}/sources`,
				data(() => SOURCES),
			),
			rest.get(
				`${API}/sources/:id/status`,
				data(() => ({
					sourceId: 'payments',
					jobName: 'payments',
					window: '15m',
					checkedAt: new Date().toISOString(),
					receivingData: true,
					targetsUp: 1,
					targetsTotal: 1,
					targets: [
						{
							cluster: 'prod-eu',
							instance: 'payments.prod.svc:9090',
							state: 'up',
							up: true,
							scrapeDurationSeconds: 0.042,
							samplesScraped: 420,
							lastScrapeAt: new Date().toISOString(),
						},
					],
					sampleMetrics: [],
				})),
			),
			rest.get(
				`${API}/secrets`,
				data(() => []),
			),
			rest.get(
				`${API}/telemetry`,
				data((req) =>
					buildTelemetry(
						STATUS_WINDOWS.find(
							(item) => item === req.url.searchParams.get('window'),
						) ?? '1h',
						req.url.searchParams.get('collector'),
					),
				),
			),
			rest.get(
				`${API}/pipelines`,
				data((req) =>
					buildPipelines(signalOf(req.url.searchParams.get('signal')), hasPipelines),
				),
			),
			rest.get(
				'http://localhost/api/v1/logs/pipelines/:version',
				data(() => ({
					pipelines: MOVABLE.map(({ name }) => ({ name })),
					history: [],
				})),
			),
			rest.post(
				`${API}/pipelines/convert`,
				data(() => MOVABLE),
			),
			rest.post(
				`${API}/preview/:signal`,
				data(async (req) => {
					const request: PreviewRequest = await req.json();
					return buildPreview(signalOf(String(req.params.signal)), request);
				}),
			),
			rest.get(
				'http://localhost/api/v3/rules',
				data(() => ({
					rules: [],
					total: 0,
					labels: [],
					reservedKeywords: [],
				})),
			),
		];
	},
	config: ({ page }) => ({ route: `${ROUTES.COLLECTORS}?${PAGES[page]}` }),
});
