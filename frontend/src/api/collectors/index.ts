import axios from 'api';

export type CollectorState = 'connected' | 'disconnected' | 'error';
export type TargetState = 'up' | 'down' | 'no_data';
export type SourceStatusWindow = '15m' | '1h' | '6h';
export type PrometheusAuthKind =
	| 'none'
	| 'bearer'
	| 'basic'
	| 'oauth2'
	| 'mtls';
export type SecretKind = 'ui' | 'k8s';

export interface CollectorInstance {
	id: string;
	clusterId: string;
	instanceUid: string;
	version: string;
	state: CollectorState;
	lastSeenAt: string;
	lastError: string;
	configHash: string;
	/** 0 when it runs none of the versions of the cluster. */
	configVersion: number;
	configState: ConfigVersionState | '';
	configError: string;
}

export interface CollectorCluster {
	id: string;
	orgId: string;
	name: string;
	dataEndpoint: string;
	labels: Record<string, string>;
	collectorCount: number;
	connectedCount: number;
	state: CollectorState;
	lastSeenAt?: string;
	collectors?: CollectorInstance[];
	configVersion: number;
	configState: ConfigVersionState | '';
	unappliedChanges: boolean;
	createdAt: string;
	updatedAt: string;
}

export interface CollectorClusterWithToken extends CollectorCluster {
	token: string;
}

export interface PrometheusSourceSpec {
	targets: string[];
	metricsPath: string;
	scheme: 'http' | 'https';
	scrapeInterval: string;
	scrapeTimeout?: string;
	authKind: PrometheusAuthKind;
	secretName?: string;
	username?: string;
	clientId?: string;
	tokenUrl?: string;
	caFile?: string;
	certFile?: string;
	keyFile?: string;
	labels?: Record<string, string>;
}

export interface CollectorSource {
	id: string;
	orgId: string;
	kind: 'prometheus';
	name: string;
	enabled: boolean;
	spec: PrometheusSourceSpec;
	clusterIds: string[];
	yaml: string;
	createdAt: string;
	updatedAt: string;
}

export interface PreviewSourceResponse {
	valid: boolean;
	yaml: string;
	errors?: string[];
}

export type ConfigVersionState = 'pending' | 'sent' | 'applied' | 'failed';

export interface CollectorConfigVersion {
	id: string;
	clusterId: string;
	version: number;
	yaml?: string;
	hash: string;
	state: ConfigVersionState;
	createdBy: string;
	createdAt: string;
	updatedAt: string;
}

export interface TargetScrapeStatus {
	cluster?: string;
	instance: string;
	state: TargetState;
	up?: boolean;
	scrapeDurationSeconds?: number;
	samplesScraped?: number;
	lastScrapeAt?: string;
}

export interface SampleMetricPoint {
	cluster?: string;
	name: string;
	value: number;
	labels?: Record<string, string>;
	timestamp: string;
}

export interface SourceStatusResponse {
	sourceId: string;
	jobName: string;
	window: SourceStatusWindow;
	checkedAt: string;
	receivingData: boolean;
	targetsUp: number;
	targetsTotal: number;
	targets: TargetScrapeStatus[];
	sampleMetrics: SampleMetricPoint[];
	error?: string;
}

export interface CollectorSecret {
	id: string;
	orgId: string;
	name: string;
	kind: SecretKind;
	fileName: string;
	filePath: string;
	hasValue: boolean;
	usedBy: string[];
	createdAt: string;
	updatedAt: string;
}

export interface CreateClusterInput {
	name: string;
	dataEndpoint: string;
	labels: Record<string, string>;
}

export interface CreateSourceInput {
	kind: 'prometheus';
	name: string;
	enabled?: boolean;
	spec: PrometheusSourceSpec;
	clusterIds: string[];
}

export type UpdateSourceInput = Omit<CreateSourceInput, 'kind'>;

export interface CreateSecretInput {
	name: string;
	kind: SecretKind;
	fileName?: string;
	value?: string;
}

const unwrap = <T>(res: { data: { data: T } }): T => res.data.data;

export const listClusters = async (): Promise<CollectorCluster[]> =>
	unwrap(await axios.get('/collectors/clusters'));

export const createCluster = async (
	input: CreateClusterInput,
): Promise<CollectorClusterWithToken> =>
	unwrap(await axios.post('/collectors/clusters', input));

export const getCluster = async (id: string): Promise<CollectorCluster> =>
	unwrap(await axios.get(`/collectors/clusters/${id}`));

export const updateCluster = async (
	id: string,
	input: CreateClusterInput,
): Promise<CollectorCluster> =>
	unwrap(await axios.put(`/collectors/clusters/${id}`, input));

export const rotateClusterToken = async (
	id: string,
): Promise<CollectorClusterWithToken> =>
	unwrap(await axios.post(`/collectors/clusters/${id}/token`));

export const deleteCluster = async (id: string): Promise<void> => {
	await axios.delete(`/collectors/clusters/${id}`);
};

export const listSources = async (): Promise<CollectorSource[]> =>
	unwrap(await axios.get('/collectors/sources'));

export const createSource = async (
	input: CreateSourceInput,
): Promise<CollectorSource> =>
	unwrap(await axios.post('/collectors/sources', input));

export const updateSource = async (
	id: string,
	input: UpdateSourceInput,
): Promise<CollectorSource> =>
	unwrap(await axios.put(`/collectors/sources/${id}`, input));

export const deleteSource = async (id: string): Promise<void> => {
	await axios.delete(`/collectors/sources/${id}`);
};

export const previewSource = async (input: {
	kind: 'prometheus';
	name: string;
	spec: PrometheusSourceSpec;
}): Promise<PreviewSourceResponse> =>
	unwrap(await axios.post('/collectors/sources/preview', input));

export type MetricRuleType =
	| 'drop_metric'
	| 'keep_metric'
	| 'drop_label'
	| 'keep_label'
	| 'rename_label'
	| 'set_label';

export interface MetricSample {
	name: string;
	labels?: Record<string, string>;
	value: number;
	timestamp?: string;
}

export interface MetricProcessingRule {
	type: MetricRuleType;
	match?: string;
	label?: string;
	target?: string;
	value?: string;
}

/** The pipeline that is edited. Without an ID it is a new one, which runs last. */
export interface PreviewTarget {
	id?: string;
	name?: string;
}

/** What a rule did to a sample. `rule` is 0 for what collectors do after all rules. */
export interface PreviewStep {
	pipelineId?: string;
	pipeline?: string;
	rule: number;
	text: string;
	dropped?: boolean;
}

export interface MetricPreviewRequest {
	/** Adds the other saved pipelines to the preview. */
	pipeline?: PreviewTarget;
	window?: SourceStatusWindow;
	limit?: number;
	metricName?: string;
	jobName?: string;
	clusterName?: string;
	clusterIds?: string[];
	samples?: MetricSample[];
	rules: MetricProcessingRule[];
}

export interface MetricSampleDiff {
	before: MetricSample;
	after?: MetricSample;
	dropped: boolean;
	steps?: PreviewStep[];
}

export interface MetricPreviewResponse {
	sampleSource: 'live' | 'provided';
	beforeCount: number;
	afterCount: number;
	droppedCount: number;
	uniqueSeriesBefore: number;
	uniqueSeriesAfter: number;
	reductionPercent: number;
	diffs: MetricSampleDiff[];
	generatedYaml?: string;
	notes?: string[];
	error?: string;
}

export type TraceRuleType =
	| 'drop_span'
	| 'keep_span'
	| 'set_attribute'
	| 'remove_attribute'
	| 'rename_attribute'
	| 'redact_attribute'
	| 'tail_sample';

export interface TraceSampleSpan {
	traceId: string;
	spanId: string;
	serviceName: string;
	name: string;
	kind?: string;
	durationMs: number;
	statusCode: string;
	attributes?: Record<string, unknown>;
	resource?: Record<string, string>;
	timestamp?: string;
}

/** Limits a rule to data with an attribute, on the record or on its resource. */
export interface AttributeCondition {
	attribute?: string;
	/** A regex. Any value when it is empty. */
	attributeMatch?: string;
	/** Inclusive limits. Only numbers are within them. */
	attributeMin?: number;
	attributeMax?: number;
}

export interface TraceProcessingRule extends AttributeCondition {
	type: TraceRuleType;
	service?: string;
	nameMatch?: string;
	key?: string;
	target?: string;
	value?: string;
	keepErrors?: boolean;
	minDurationMs?: number;
	samplePercent?: number;
}

export interface TracePreviewRequest {
	/** Adds the other saved pipelines to the preview. */
	pipeline?: PreviewTarget;
	window?: SourceStatusWindow;
	limit?: number;
	service?: string;
	filter?: string;
	clusterIds?: string[];
	spans?: TraceSampleSpan[];
	rules: TraceProcessingRule[];
}

export interface TraceSpanDiff {
	before: TraceSampleSpan;
	after?: TraceSampleSpan;
	dropped: boolean;
	steps?: PreviewStep[];
	/** From before the time range, because rules that already run drop new ones. */
	older?: boolean;
}

export interface TracePreviewResponse {
	sampleSource: 'live' | 'provided';
	beforeCount: number;
	afterCount: number;
	droppedCount: number;
	reductionPercent: number;
	diffs: TraceSpanDiff[];
	generatedYaml?: string;
	notes?: string[];
	error?: string;
}

export type LogRuleType =
	| 'drop_log'
	| 'keep_log'
	| 'sample_log'
	| 'hide_data'
	| 'redact_attribute'
	| 'parse_json'
	| 'parse_regex'
	| 'set_attribute'
	| 'rename_attribute'
	| 'remove_attribute';

export interface LogSample {
	timestamp: string;
	serviceName: string;
	severity: string;
	severityNumber: number;
	body: string;
	attributes?: Record<string, unknown>;
	resource?: Record<string, string>;
}

export interface LogProcessingRule extends AttributeCondition {
	type: LogRuleType;
	service?: string;
	bodyMatch?: string;
	belowSeverity?: string;
	samplePercent?: number;
	data?: string;
	pattern?: string;
	key?: string;
	target?: string;
	value?: string;
}

export interface LogPreviewRequest {
	/** Adds the other saved pipelines to the preview. */
	pipeline?: PreviewTarget;
	window?: SourceStatusWindow;
	limit?: number;
	service?: string;
	filter?: string;
	clusterIds?: string[];
	logs?: LogSample[];
	rules: LogProcessingRule[];
}

export interface LogSampleDiff {
	before: LogSample;
	after?: LogSample;
	dropped: boolean;
	steps?: PreviewStep[];
	/** From before the time range, because rules that already run drop new ones. */
	older?: boolean;
}

/** Counts all logs of the time range, not only the samples. */
export interface LogEffect {
	total: number;
	dropped: number;
	reductionPercent: number;
	/** How many of the newest logs it was estimated from, when they could not all be counted. */
	estimatedFrom?: number;
}

export interface LogPreviewResponse {
	sampleSource: 'live' | 'provided';
	beforeCount: number;
	afterCount: number;
	droppedCount: number;
	reductionPercent: number;
	effect?: LogEffect;
	diffs: LogSampleDiff[];
	generatedYaml?: string;
	notes?: string[];
	error?: string;
}

export type PipelineSignal = 'metrics' | 'traces' | 'logs';

/**
 * `not_applied` means that the cluster does not have the current rules yet, and `removing`
 * that it still has rules which were turned off or moved. `removal_failed` means that the
 * collectors refused the settings without them.
 */
export type PipelineState =
	| ConfigVersionState
	| 'not_applied'
	| 'removing'
	| 'removal_failed';

export interface PipelineClusterStatus {
	clusterId: string;
	clusterName: string;
	state: PipelineState;
	error?: string;
}

export interface UpdatePipelineInput {
	name: string;
	description?: string;
	enabled: boolean;
	metricRules?: MetricProcessingRule[];
	traceRules?: TraceProcessingRule[];
	logRules?: LogProcessingRule[];
	allClusters: boolean;
	clusterIds?: string[];
}

export interface CreatePipelineInput extends UpdatePipelineInput {
	signal: PipelineSignal;
}

export interface CollectorPipeline extends CreatePipelineInput {
	id: string;
	clusters: PipelineClusterStatus[];
	createdBy: string;
	updatedBy: string;
	createdAt: string;
	updatedAt: string;
}

export const listPipelines = async (
	signal: PipelineSignal,
): Promise<CollectorPipeline[]> =>
	unwrap(await axios.get('/collectors/pipelines', { params: { signal } }));

export const createPipeline = async (
	input: CreatePipelineInput,
): Promise<CollectorPipeline> =>
	unwrap(await axios.post('/collectors/pipelines', input));

export const updatePipeline = async (
	id: string,
	input: UpdatePipelineInput,
): Promise<CollectorPipeline> =>
	unwrap(await axios.put(`/collectors/pipelines/${id}`, input));

export const switchPipeline = async (
	id: string,
	enabled: boolean,
): Promise<CollectorPipeline> =>
	unwrap(await axios.patch(`/collectors/pipelines/${id}`, { enabled }));

export const deletePipeline = async (id: string): Promise<void> => {
	await axios.delete(`/collectors/pipelines/${id}`);
};

/** Takes every pipeline of the signal, first to run first. */
export const reorderPipelines = async (
	signal: PipelineSignal,
	ids: string[],
): Promise<void> => {
	await axios.put('/collectors/pipelines/order', { signal, ids });
};

export const applyClusterConfig = async (
	id: string,
): Promise<CollectorConfigVersion> =>
	unwrap(await axios.post(`/collectors/clusters/${id}/apply`));

export const listClusterVersions = async (
	id: string,
): Promise<CollectorConfigVersion[]> =>
	unwrap(await axios.get(`/collectors/clusters/${id}/versions`));

export const restoreClusterVersion = async (
	id: string,
	version: number,
): Promise<CollectorConfigVersion> =>
	unwrap(await axios.post(`/collectors/clusters/${id}/versions`, { version }));

export const previewMetricsRules = async (
	input: MetricPreviewRequest,
): Promise<MetricPreviewResponse> =>
	unwrap(await axios.post('/collectors/preview/metrics', input));

export const previewTracesRules = async (
	input: TracePreviewRequest,
): Promise<TracePreviewResponse> =>
	unwrap(await axios.post('/collectors/preview/traces', input));

export const getSourceStatus = async (
	id: string,
	window: SourceStatusWindow = '15m',
	cluster?: string,
): Promise<SourceStatusResponse> =>
	unwrap(
		await axios.get(`/collectors/sources/${id}/status`, {
			params: cluster ? { window, cluster } : { window },
		}),
	);

export const listSecrets = async (): Promise<CollectorSecret[]> =>
	unwrap(await axios.get('/collectors/secrets'));

export const createSecret = async (
	input: CreateSecretInput,
): Promise<CollectorSecret> =>
	unwrap(await axios.post('/collectors/secrets', input));

export const replaceSecret = async (
	id: string,
	value: string,
): Promise<CollectorSecret> =>
	unwrap(await axios.put(`/collectors/secrets/${id}`, { value }));

export const deleteSecret = async (id: string): Promise<void> => {
	await axios.delete(`/collectors/secrets/${id}`);
};

export const previewLogsRules = async (
	input: LogPreviewRequest,
): Promise<LogPreviewResponse> =>
	unwrap(await axios.post('/collectors/preview/logs', input));

export type SettingsKind =
	| 'cluster'
	| 'secret'
	| 'source'
	| 'pipeline'
	| 'order';

export interface SettingsChange {
	kind: SettingsKind;
	signal?: PipelineSignal;
	name?: string;
	action: 'add' | 'change' | 'same';
	/** What is different, when the action is `change`. */
	fields?: string[];
}

export interface MissingCluster {
	name: string;
	/** False when the file has only the name of the cluster, and not its settings. */
	canCreate: boolean;
}

export interface ImportSettingsInput {
	yaml: string;
	/** From the name of a cluster that is not here to the name of one that is. */
	clusters?: Record<string, string>;
	secretValues?: Record<string, string>;
	/** Of the dry run. The import is refused when the settings changed after it. */
	revision?: string;
	dryRun: boolean;
}

export interface ImportSettingsResult {
	saved: boolean;
	changes: SettingsChange[];
	missingClusters: MissingCluster[];
	missingSecrets: string[];
	revision: string;
}

/** Everything, or only the pipelines of a signal. */
export const exportSettings = async (
	signal?: PipelineSignal,
): Promise<{ yaml: string }> =>
	unwrap(
		await axios.get('/collectors/settings', {
			params: signal ? { signal } : {},
		}),
	);

export const importSettings = async (
	input: ImportSettingsInput,
): Promise<ImportSettingsResult> =>
	unwrap(await axios.post('/collectors/settings', input));
