import type { Meta, StoryObj } from '@storybook/react-vite';
import SettingsPage from 'pages/Settings';
import { screen, userEvent } from 'storybook/test';

import { storyMocks } from '@/storybook/controls/defineStoryMocks';
import type { PageStoryArgs } from '@/storybook/runtime/resolveStory';

import { collectorsMocks } from './Collectors.stories.mocks';

type CollectorsArgs = PageStoryArgs<typeof collectorsMocks>;

const pageStory = storyMocks(collectorsMocks, { layout: 'app' });

/**
 * The OpenTelemetry collectors of every cluster: what they read, the pipelines that
 * change or drop it, and the settings they run. Viewers see everything and change
 * nothing.
 *
 * Route: `/settings/collectors`, the page control picks the tab or page.
 */
const meta = {
	title: 'Pages/Settings/Collectors',
	tags: ['role-gated', 'play'],
	component: SettingsPage,
	...pageStory,
	parameters: { ...pageStory.parameters },
} satisfies Meta<CollectorsArgs>;

export default meta;

type Story = StoryObj<CollectorsArgs>;

/** From the sources to what is stored and what each pipeline drops. */
export const Default: Story = {};

/** The collectors of each cluster, grouped by what they do. */
export const Fleet: Story = { args: { page: 'collectors' } };

/** The steps of a pipeline beside real logs before and after them. */
export const PipelineEditor: Story = { args: { page: 'pipeline editor' } };

/** A time in the layout of Python, and the fields that link a log to its trace. */
export const TimeAndTrace: Story = { args: { page: 'time and trace steps' } };

/** The log pipelines of SigNoz as steps, with what cannot move. */
export const MovePipelines: Story = {
	args: { page: 'pipelines' },
	play: async (): Promise<void> => {
		await userEvent.click(await screen.findByTestId('move-pipelines'));
		await screen.findByTestId('move-table');
	},
};

/** What changes for a cluster, and which collectors get it first. */
export const Review: Story = { args: { page: 'review' } };

/** The form for a new cluster, before it has a command. */
export const AddCollectors: Story = { args: { page: 'add collectors' } };

/** The numbers and facts of one collector. */
export const OneCollector: Story = { args: { page: 'one collector' } };

/** Before the first cluster is added. */
export const Empty: Story = { args: { clusters: 0, hasPipelines: false } };
