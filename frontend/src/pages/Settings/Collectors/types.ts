import type {
	CollectorCluster,
	CollectorPipeline,
	CollectorSource,
	ImportSettingsResult,
	LogRuleType,
	MetricRuleType,
	PipelineSignal,
	PrometheusAuthKind,
	PrometheusSourceSpec,
	TraceRuleType,
} from 'api/collectors';

import type { COLLECTORS_TABS } from './constants';

export type CollectorsTab = (typeof COLLECTORS_TABS)[number];

export type BadgeTone = 'success' | 'danger' | 'warning' | 'secondary';

export interface StatusView {
	label: string;
	color: BadgeTone;
}

export interface SourceSummary extends StatusView {
	samples: string;
	duration: string;
	lastScrape: string;
}

export interface SourceFormValues {
	name: string;
	targets: string;
	metricsPath: string;
	scheme: PrometheusSourceSpec['scheme'];
	scrapeInterval: string;
	labels: string;
	authKind: PrometheusAuthKind;
	secretName: string;
	username: string;
	clientId: string;
	tokenUrl: string;
	caFile: string;
	certFile: string;
	keyFile: string;
	clusterIds: string[];
}

export type SourceFormChange = (patch: Partial<SourceFormValues>) => void;

export interface UseSourceFormArgs {
	source: CollectorSource | null;
	clusters: CollectorCluster[];
	onSaved: () => void;
}

export interface UseSourceFormReturn {
	values: SourceFormValues;
	change: SourceFormChange;
	error: string | null;
	previewYaml: string;
	isSaving: boolean;
	isPreviewing: boolean;
	preview: () => Promise<void>;
	save: () => Promise<void>;
}

export interface RuleFieldDefinition {
	name: string;
	label: string;
	placeholder?: string;
	kind?: 'number' | 'boolean' | 'select';
	options?: { value: string; label: string }[];
	/** Shows the field only while another one has this value, or any value without one. */
	onlyWhen?: { name: string; value?: string };
}

export interface RuleTypeDefinition<TType extends string> {
	type: TType;
	label: string;
	fields: RuleFieldDefinition[];
}

export interface RuleDraft<TType extends string> {
	id: number;
	type: TType;
	values: Record<string, string>;
}

/** A ready pipeline to start from. */
export interface PipelineTemplate<TType extends string> {
	name: string;
	description: string;
	rules: Omit<RuleDraft<TType>, 'id'>[];
}

export interface UseRuleDraftsReturn<TType extends string> {
	rules: RuleDraft<TType>[];
	add: (type: TType) => void;
	change: (rule: RuleDraft<TType>) => void;
	remove: (id: number) => void;
	/** Swaps the rule with the one `by` places further. */
	move: (index: number, by: number) => void;
	replace: (rules: Omit<RuleDraft<TType>, 'id'>[]) => void;
}

export interface UsePreviewReturn<TResult> {
	result: TResult | undefined;
	error: string | undefined;
	isRunning: boolean;
	run: () => void;
}

export interface PipelineFormValues {
	name: string;
	description: string;
	allClusters: boolean;
	clusterIds: string[];
}

export interface UsePipelineFormArgs {
	signal: PipelineSignal;
	pipeline: CollectorPipeline | null;
	onSaved: () => void;
}

export interface UsePipelineFormReturn {
	values: PipelineFormValues;
	change: (patch: Partial<PipelineFormValues>) => void;
	metricDrafts: UseRuleDraftsReturn<MetricRuleType>;
	traceDrafts: UseRuleDraftsReturn<TraceRuleType>;
	logDrafts: UseRuleDraftsReturn<LogRuleType>;
	missing: string | null;
	error: string | null;
	isSaving: boolean;
	save: () => Promise<void>;
}

export interface UseSettingsImportReturn {
	/** What the file would change. */
	result: ImportSettingsResult | undefined;
	/** From the name of a cluster that is not here to the name of one that is. */
	clusters: Record<string, string>;
	secretValues: Record<string, string>;
	isPreviewing: boolean;
	/** The result is the one of an earlier choice. */
	isOutdated: boolean;
	isSaving: boolean;
	missing: string | null;
	error: string | null;
	/** What is typed or was loaded, so that it can be corrected. */
	text: string;
	setText: (text: string) => void;
	/** An empty text goes back to choosing a file. */
	load: (yaml: string) => void;
	/** An empty name creates the cluster. */
	chooseCluster: (name: string, instead: string) => void;
	setSecretValue: (name: string, value: string) => void;
	save: () => void;
}
