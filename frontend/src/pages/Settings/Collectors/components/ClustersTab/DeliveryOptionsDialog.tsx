import { useMemo, useRef, useState } from 'react';
import { Plus, Trash2 } from '@signozhq/icons';
import { Button } from '@signozhq/ui/button';
import { Checkbox } from '@signozhq/ui/checkbox';
import { Dialog } from '@signozhq/ui/dialog';
import { InputField } from '@signozhq/ui/input';
import { SelectField } from '@signozhq/ui/select';
import { Switch } from '@signozhq/ui/switch';
import { toast } from '@signozhq/ui/toast';
import {
	ClusterDeliveryPayload,
	CollectorCluster,
	DestinationCompression,
	DestinationConfig,
	DestinationProtocol,
	ExtraDestination,
	ExtraDestinationKind,
	PipelineSignal,
	RoutingRule,
	updateClusterDelivery,
} from 'api/collectors';
import cx from 'classnames';

import { useCollectorMutation, useSecrets } from '../../hooks/useCollectors';
import { parseList } from '../../sources/form';
import {
	getErrorMessage,
	parseKeyValueList,
	toKeyValueList,
} from '../../utils';
import ErrorCallout from '../ErrorCallout';
import FormFooter from '../FormFooter';
import Text from '../Text';

import styles from '../../Collectors.module.scss';

type DeliveryTab = 'primary' | 'extras' | 'routing';

const DEFAULT_BATCH_SIZE = 8192;
const MAX_BATCH_SIZE = 100000;
const MAX_BATCH_MAX_SIZE = 200000;

const PROTOCOL_ITEMS = [
	{ type: 'item' as const, value: 'otlp_http', label: 'OTLP/HTTP (default)' },
	{ type: 'item' as const, value: 'otlp_grpc', label: 'OTLP/gRPC' },
];

const COMPRESSION_ITEMS = [
	{ type: 'item' as const, value: 'gzip', label: 'gzip (default)' },
	{ type: 'item' as const, value: 'zstd', label: 'zstd (higher ratio)' },
	{ type: 'item' as const, value: 'none', label: 'none' },
];

const EXTRA_KIND_ITEMS = [
	{ type: 'item' as const, value: 'otlp_http', label: 'OTLP/HTTP' },
	{ type: 'item' as const, value: 'otlp_grpc', label: 'OTLP/gRPC' },
	{ type: 'item' as const, value: 'file', label: 'File archive (JSON)' },
	{ type: 'item' as const, value: 'kafka', label: 'Kafka' },
];

const SIGNAL_ITEMS: { value: PipelineSignal; label: string }[] = [
	{ value: 'logs', label: 'Logs' },
	{ value: 'metrics', label: 'Metrics' },
	{ value: 'traces', label: 'Traces' },
];

const SIGNAL_SELECT_ITEMS = SIGNAL_ITEMS.map(({ value, label }) => ({
	type: 'item' as const,
	value,
	label,
}));

interface ExtraDraft {
	/** Stable internal React/reference key independent of the user-editable id slug. */
	draftKey: string;
	id: string;
	idCustomized: boolean;
	name: string;
	kind: ExtraDestinationKind;
	signals: PipelineSignal[];
	paused: boolean;
	endpoint: string;
	compression: DestinationCompression;
	caFile: string;
	certFile: string;
	keyFile: string;
	tlsInsecure: boolean;
	tlsInsecureSkipVerify: boolean;
	headers?: Record<string, string>;
	secretName: string;
	secretHeader: string;
	secretPrefix: string;
	filePath: string;
	brokersText: string;
	topic: string;
}

interface RuleDraft {
	draftKey: string;
	id: string;
	name: string;
	signal: PipelineSignal;
	condition: string;
	/** References ExtraDraft.draftKey values so renaming/clearing destination IDs never orphans rules. */
	destinationKeys: string[];
	dropFromPrimary: boolean;
}

interface DeliveryOptionsDialogProps {
	cluster: CollectorCluster;
	onClose: () => void;
}

function slugify(text: string, fallback: string): string {
	const clean = text
		.toLowerCase()
		.replace(/[^a-z0-9_-]+/g, '-')
		.replace(/^-+|-+$/g, '')
		.slice(0, 40);
	return clean || fallback;
}

function nextUnusedSlug(prefix: string, existing: Iterable<string>): string {
	const used = new Set(existing);
	let n = 1;
	while (used.has(`${prefix}-${n}`)) {
		n += 1;
	}
	return `${prefix}-${n}`;
}

function toExtraDraft(d: ExtraDestination, seq: number): ExtraDraft {
	return {
		draftKey: `extra-${seq}`,
		id: d.id,
		idCustomized: true,
		name: d.name,
		kind: d.kind,
		signals: d.signals.length > 0 ? [...d.signals] : ['logs'],
		paused: Boolean(d.paused),
		endpoint: d.endpoint ?? '',
		compression: d.compression ?? 'gzip',
		caFile: d.caFile ?? '',
		certFile: d.certFile ?? '',
		keyFile: d.keyFile ?? '',
		tlsInsecure: Boolean(d.tlsInsecure),
		tlsInsecureSkipVerify: Boolean(d.tlsInsecureSkipVerify),
		headers: d.headers ? { ...d.headers } : undefined,
		secretName: d.secretName ?? '',
		secretHeader: d.secretHeader ?? '',
		secretPrefix: d.secretPrefix ?? '',
		filePath: d.filePath ?? '',
		brokersText: (d.brokers ?? []).join(', '),
		topic: d.topic ?? '',
	};
}

function parseOptionalInt(raw: string): number | undefined {
	const trimmed = raw.trim();
	if (!trimmed) {
		return undefined;
	}
	if (!/^-?\d+$/.test(trimmed)) {
		return Number.NaN;
	}
	return Number.parseInt(trimmed, 10);
}

function formatQueueEstimate(sizeMb: number): string {
	if (!Number.isFinite(sizeMb) || sizeMb <= 0) {
		return '';
	}
	const kbPerSecFor1h = Math.round((sizeMb * 1024) / 3600);
	return `Buffers ~${sizeMb} MiB on disk (~${kbPerSecFor1h} KiB/s sustained for 1h outage).`;
}

function DeliveryOptionsDialog({
	cluster,
	onClose,
}: DeliveryOptionsDialogProps): JSX.Element {
	const initCfg = cluster.destinationConfig ?? {};
	const seqRef = useRef(0);
	const nextKey = (prefix: string): string => {
		seqRef.current += 1;
		return `${prefix}-${seqRef.current}`;
	};

	const [initialDrafts] = useState(() => {
		const initialExtras = (cluster.extraDestinations ?? []).map((d, i) =>
			toExtraDraft(d, i + 1),
		);
		seqRef.current = initialExtras.length;
		const idToKey = new Map(initialExtras.map((d) => [d.id, d.draftKey]));
		const initialRules: RuleDraft[] = (cluster.routingRules ?? []).map((r, i) => {
			seqRef.current = initialExtras.length + i + 1;
			return {
				draftKey: `rule-${seqRef.current}`,
				id: r.id,
				name: r.name,
				signal: r.signal,
				condition: r.condition,
				destinationKeys: r.destinationIds
					.map((id) => idToKey.get(id))
					.filter((k): k is string => Boolean(k)),
				dropFromPrimary: Boolean(r.dropFromPrimary),
			};
		});
		return { initialExtras, initialRules };
	});

	const [tab, setTab] = useState<DeliveryTab>('primary');
	const [protocol, setProtocol] = useState<DestinationProtocol>(
		initCfg.protocol ?? 'otlp_http',
	);
	const [compression, setCompression] = useState<DestinationCompression>(
		initCfg.compression ?? 'gzip',
	);
	const [paused, setPaused] = useState(Boolean(initCfg.paused));
	const [caFile, setCaFile] = useState(initCfg.caFile ?? '');
	const [certFile, setCertFile] = useState(initCfg.certFile ?? '');
	const [keyFile, setKeyFile] = useState(initCfg.keyFile ?? '');
	const [tlsInsecure, setTlsInsecure] = useState(Boolean(initCfg.tlsInsecure));
	const [tlsSkipVerify, setTlsSkipVerify] = useState(
		Boolean(initCfg.tlsInsecureSkipVerify),
	);
	const [headersText, setHeadersText] = useState(() =>
		toKeyValueList(initCfg.headers),
	);
	const [secretName, setSecretName] = useState(initCfg.secretName ?? '');
	const [secretHeader, setSecretHeader] = useState(initCfg.secretHeader ?? '');
	const [secretPrefix, setSecretPrefix] = useState(initCfg.secretPrefix ?? '');
	const [queueEnabled, setQueueEnabled] = useState(initCfg.queueEnabled ?? true);
	const [persistentQueue, setPersistentQueue] = useState(
		initCfg.persistentQueue ?? true,
	);
	const [queueSizeMb, setQueueSizeMb] = useState(
		initCfg.queueSizeMb ? String(initCfg.queueSizeMb) : '512',
	);
	const [numConsumers, setNumConsumers] = useState(
		initCfg.numConsumers ? String(initCfg.numConsumers) : '',
	);
	const [memoryLimitMib, setMemoryLimitMib] = useState(
		initCfg.memoryLimitMib ? String(initCfg.memoryLimitMib) : '',
	);
	const [memorySpikeMib, setMemorySpikeMib] = useState(
		initCfg.memorySpikeMib ? String(initCfg.memorySpikeMib) : '',
	);
	const [batchSize, setBatchSize] = useState(
		initCfg.batchSize ? String(initCfg.batchSize) : '',
	);
	const [batchMaxSize, setBatchMaxSize] = useState(
		initCfg.batchMaxSize ? String(initCfg.batchMaxSize) : '',
	);
	const [batchTimeout, setBatchTimeout] = useState(initCfg.batchTimeout ?? '');

	const [extras, setExtras] = useState<ExtraDraft[]>(
		initialDrafts.initialExtras,
	);
	const [rules, setRules] = useState<RuleDraft[]>(initialDrafts.initialRules);
	const [localError, setLocalError] = useState<string | null>(null);

	const { data: secrets = [] } = useSecrets(true);
	const secretItems = useMemo(
		() => [
			{ type: 'item' as const, value: '', label: 'None' },
			...secrets.map((s) => ({
				type: 'item' as const,
				value: s.name,
				label: s.name,
			})),
		],
		[secrets],
	);

	const save = useCollectorMutation((payload: ClusterDeliveryPayload) =>
		updateClusterDelivery(cluster.id, payload),
	);

	const addExtra = (): void => {
		const slug = nextUnusedSlug(
			'dest',
			extras.map((e) => e.id),
		);
		const num = slug.slice('dest-'.length);
		setExtras((prev) => [
			...prev,
			{
				draftKey: nextKey('extra'),
				id: slug,
				idCustomized: false,
				name: `Destination ${num}`,
				kind: 'otlp_http',
				signals: ['logs'],
				paused: false,
				endpoint: '',
				compression: 'gzip',
				caFile: '',
				certFile: '',
				keyFile: '',
				tlsInsecure: false,
				tlsInsecureSkipVerify: false,
				headers: undefined,
				secretName: '',
				secretHeader: '',
				secretPrefix: '',
				filePath: '/var/lib/otelcol/archive.json',
				brokersText: '',
				topic: '',
			},
		]);
	};

	const updateExtra = (draftKey: string, patch: Partial<ExtraDraft>): void => {
		setExtras((prev) =>
			prev.map((item) =>
				item.draftKey === draftKey ? { ...item, ...patch } : item,
			),
		);
	};

	const removeExtra = (draftKey: string): void => {
		setExtras((prev) => prev.filter((item) => item.draftKey !== draftKey));
		setRules((prev) =>
			prev.map((r) => ({
				...r,
				destinationKeys: r.destinationKeys.filter((k) => k !== draftKey),
			})),
		);
	};

	const addRule = (): void => {
		const slug = nextUnusedSlug(
			'rule',
			rules.map((r) => r.id),
		);
		const num = slug.slice('rule-'.length);
		const defaultSignal: PipelineSignal = extras[0]?.signals[0] ?? 'logs';
		const firstTarget = extras.find((d) => d.signals.includes(defaultSignal));
		setRules((prev) => [
			...prev,
			{
				draftKey: nextKey('rule'),
				id: slug,
				name: `Rule ${num}`,
				signal: defaultSignal,
				condition: '',
				destinationKeys: firstTarget ? [firstTarget.draftKey] : [],
				dropFromPrimary: false,
			},
		]);
	};

	const updateRule = (draftKey: string, patch: Partial<RuleDraft>): void => {
		setRules((prev) =>
			prev.map((item) =>
				item.draftKey === draftKey ? { ...item, ...patch } : item,
			),
		);
	};

	const removeRule = (draftKey: string): void => {
		setRules((prev) => prev.filter((item) => item.draftKey !== draftKey));
	};

	const handleSubmit = async (): Promise<void> => {
		setLocalError(null);
		const qSize = parseOptionalInt(queueSizeMb);
		const consumers = parseOptionalInt(numConsumers);
		const memLimit = parseOptionalInt(memoryLimitMib);
		const memSpike = parseOptionalInt(memorySpikeMib);
		const bSize = parseOptionalInt(batchSize);
		const bMax = parseOptionalInt(batchMaxSize);

		if (
			qSize !== undefined &&
			(Number.isNaN(qSize) || qSize < 16 || qSize > 16384)
		) {
			setLocalError('Queue size must be a whole number between 16 and 16384 MiB.');
			return;
		}
		if (
			consumers !== undefined &&
			(Number.isNaN(consumers) || consumers < 1 || consumers > 64)
		) {
			setLocalError('Sending workers must be between 1 and 64.');
			return;
		}
		if (
			memLimit !== undefined &&
			(Number.isNaN(memLimit) || memLimit < 128 || memLimit > 65536)
		) {
			setLocalError('Memory limit must be between 128 and 65536 MiB.');
			return;
		}
		if (memSpike !== undefined) {
			if (memLimit === undefined) {
				setLocalError('Memory spike limit requires Memory limit to be set.');
				return;
			}
			if (Number.isNaN(memSpike) || memSpike < 16 || memSpike >= memLimit) {
				setLocalError(
					'Memory spike limit must be at least 16 MiB and less than Memory limit.',
				);
				return;
			}
		}
		if (
			bSize !== undefined &&
			(Number.isNaN(bSize) || bSize < 1 || bSize > MAX_BATCH_SIZE)
		) {
			setLocalError(`Batch size must be between 1 and ${MAX_BATCH_SIZE}.`);
			return;
		}
		const effectiveBatchSize = bSize ?? DEFAULT_BATCH_SIZE;
		if (
			bMax !== undefined &&
			(Number.isNaN(bMax) ||
				bMax < effectiveBatchSize ||
				bMax > MAX_BATCH_MAX_SIZE)
		) {
			setLocalError(
				`Batch max size must be between ${effectiveBatchSize} and ${MAX_BATCH_MAX_SIZE}.`,
			);
			return;
		}

		let headers: Record<string, string>;
		try {
			headers = parseKeyValueList(headersText);
		} catch (err) {
			setLocalError(
				err instanceof Error
					? err.message
					: 'Static headers must be comma- or newline-separated key=value pairs.',
			);
			return;
		}

		// Normalize destination IDs and check collisions before mapping routing rule references.
		const keyToCleanId = new Map<string, string>();
		const usedDestIds = new Set<string>();
		const extraDestinations: ExtraDestination[] = [];
		for (let idx = 0; idx < extras.length; idx += 1) {
			const d = extras[idx];
			const cleanId = slugify(d.id || d.name, `dest-${idx + 1}`);
			if (usedDestIds.has(cleanId)) {
				setLocalError(
					`Duplicate destination ID "${cleanId}". Give each extra destination a unique ID.`,
				);
				return;
			}
			usedDestIds.add(cleanId);
			keyToCleanId.set(d.draftKey, cleanId);

			const base: ExtraDestination = {
				id: cleanId,
				name: d.name.trim(),
				kind: d.kind,
				signals: d.signals,
				paused: d.paused || undefined,
			};
			if (d.kind === 'otlp_http' || d.kind === 'otlp_grpc') {
				extraDestinations.push({
					...base,
					endpoint: d.endpoint.trim(),
					compression: d.compression,
					caFile: d.caFile.trim() || undefined,
					certFile: d.certFile.trim() || undefined,
					keyFile: d.keyFile.trim() || undefined,
					tlsInsecure: d.tlsInsecure || undefined,
					tlsInsecureSkipVerify: d.tlsInsecureSkipVerify || undefined,
					headers:
						d.headers && Object.keys(d.headers).length > 0 ? d.headers : undefined,
					secretName: d.secretName.trim() || undefined,
					secretHeader: d.secretName.trim() ? d.secretHeader.trim() : undefined,
					secretPrefix: d.secretName.trim() ? d.secretPrefix : undefined,
				});
			} else if (d.kind === 'file') {
				extraDestinations.push({ ...base, filePath: d.filePath.trim() });
			} else {
				extraDestinations.push({
					...base,
					brokers: parseList(d.brokersText),
					topic: d.topic.trim(),
				});
			}
		}

		const usedRuleIds = new Set<string>();
		const routingRules: RoutingRule[] = [];
		for (let idx = 0; idx < rules.length; idx += 1) {
			const r = rules[idx];
			const cleanRuleId = slugify(r.id || r.name, `rule-${idx + 1}`);
			if (usedRuleIds.has(cleanRuleId)) {
				setLocalError(
					`Duplicate routing rule ID "${cleanRuleId}". Give each routing rule a unique name.`,
				);
				return;
			}
			usedRuleIds.add(cleanRuleId);
			routingRules.push({
				id: cleanRuleId,
				name: r.name.trim(),
				signal: r.signal,
				condition: r.condition.trim(),
				destinationIds: r.destinationKeys
					.map((k) => keyToCleanId.get(k))
					.filter((id): id is string => Boolean(id)),
				dropFromPrimary: r.dropFromPrimary || undefined,
			});
		}

		const destinationConfig: DestinationConfig = {
			protocol,
			compression,
			paused,
			caFile: caFile.trim() || undefined,
			certFile: certFile.trim() || undefined,
			keyFile: keyFile.trim() || undefined,
			tlsInsecure: tlsInsecure || undefined,
			tlsInsecureSkipVerify: tlsSkipVerify || undefined,
			headers: Object.keys(headers).length > 0 ? headers : undefined,
			secretName: secretName.trim() || undefined,
			secretHeader: secretName.trim() ? secretHeader.trim() : undefined,
			secretPrefix: secretName.trim() ? secretPrefix : undefined,
			queueEnabled,
			persistentQueue,
			queueSizeMb: qSize,
			numConsumers: consumers,
			memoryLimitMib: memLimit,
			memorySpikeMib: memSpike,
			batchSize: bSize,
			batchMaxSize: bMax,
			batchTimeout: batchTimeout.trim() || undefined,
		};

		try {
			await save.mutateAsync({
				destinationConfig,
				extraDestinations,
				routingRules,
			});
			toast.success(
				'Saved delivery settings. Review and apply to push to collectors.',
			);
			onClose();
		} catch (err) {
			setLocalError(getErrorMessage(err, 'Delivery settings could not be saved.'));
		}
	};

	const parsedQueueMb = Number.parseInt(queueSizeMb, 10);

	return (
		<Dialog
			open
			title={`Destinations & routing · ${cluster.name}`}
			width="wide"
			onClose={onClose}
			testId="delivery-options-dialog"
			footerSuffix={
				<FormFooter
					submitText="Save delivery settings"
					isSaving={save.isLoading}
					missing={null}
					onCancel={onClose}
					onSubmit={handleSubmit}
				/>
			}
		>
			<div className={styles.form}>
				<ErrorCallout message={localError} testId="delivery-options-error" />

				<div
					className={styles.deliveryTabs}
					role="tablist"
					aria-label="Delivery configuration sections"
				>
					<button
						type="button"
						role="tab"
						aria-selected={tab === 'primary'}
						className={cx(
							styles.deliveryTab,
							tab === 'primary' && styles.deliveryTabActive,
						)}
						onClick={(): void => setTab('primary')}
						data-testid="delivery-tab-primary"
					>
						Primary & Queue
					</button>
					<button
						type="button"
						role="tab"
						aria-selected={tab === 'extras'}
						className={cx(
							styles.deliveryTab,
							tab === 'extras' && styles.deliveryTabActive,
						)}
						onClick={(): void => setTab('extras')}
						data-testid="delivery-tab-extras"
					>
						{`Extra destinations (${extras.length})`}
					</button>
					<button
						type="button"
						role="tab"
						aria-selected={tab === 'routing'}
						className={cx(
							styles.deliveryTab,
							tab === 'routing' && styles.deliveryTabActive,
						)}
						onClick={(): void => setTab('routing')}
						data-testid="delivery-tab-routing"
					>
						{`Routing rules (${rules.length})`}
					</button>
				</div>

				{tab === 'primary' && (
					<div
						className={styles.deliverySection}
						data-testid="delivery-panel-primary"
					>
						<div className={styles.deliveryCard}>
							<div className={styles.healthCardHead}>
								<div className={styles.lines}>
									<Text strong color="main">
										Pause primary destination
									</Text>
									<Text>
										Drops logs, metrics, and traces destined for{' '}
										{cluster.dataEndpoint || 'SigNoz'} while keeping collectors connected
										and reporting health.
									</Text>
								</div>
								<Switch
									color="primary"
									textPlacement="right"
									aria-label="Pause primary destination"
									value={paused}
									onChange={setPaused}
									testId="delivery-primary-paused"
								/>
							</div>
						</div>

						<div className={styles.formRow}>
							<SelectField
								label="Transport protocol"
								placeholder="Select protocol"
								items={PROTOCOL_ITEMS}
								value={protocol}
								onChange={(v): void =>
									setProtocol(v === 'otlp_grpc' ? 'otlp_grpc' : 'otlp_http')
								}
								testId="delivery-protocol"
							/>
							<SelectField
								label="Compression"
								placeholder="Select compression"
								items={COMPRESSION_ITEMS}
								value={compression}
								onChange={(v): void => {
									if (v === 'zstd' || v === 'none' || v === 'gzip') {
										setCompression(v);
									}
								}}
								testId="delivery-compression"
							/>
						</div>

						<div className={styles.section}>
							<Text strong color="main">
								Sending queue & resource limits
							</Text>
							<div className={styles.checks}>
								<Checkbox
									color="primary"
									value={queueEnabled}
									onChange={(v): void => setQueueEnabled(v === true)}
									testId="delivery-queue-enabled"
								>
									Enable sending queue
								</Checkbox>
								{queueEnabled && (
									<Checkbox
										color="primary"
										value={persistentQueue}
										onChange={(v): void => setPersistentQueue(v === true)}
										testId="delivery-persistent-queue"
									>
										Persist queue to disk (file_storage)
									</Checkbox>
								)}
							</div>
							{queueEnabled && (
								<div className={styles.formRow}>
									<InputField
										label="Queue size (MiB)"
										description={formatQueueEstimate(parsedQueueMb)}
										value={queueSizeMb}
										placeholder="512"
										onChange={(e): void => setQueueSizeMb(e.target.value)}
										testId="delivery-queue-size"
									/>
									<InputField
										label="Sending workers"
										description="Concurrent export workers (default 10, max 64)."
										value={numConsumers}
										placeholder="10"
										onChange={(e): void => setNumConsumers(e.target.value)}
										testId="delivery-consumers"
									/>
								</div>
							)}
							<div className={styles.formRow}>
								<InputField
									label="Memory limit (MiB)"
									description="Leave blank for 80% / 20% automatic percentage mode."
									value={memoryLimitMib}
									placeholder="Auto (80%)"
									onChange={(e): void => setMemoryLimitMib(e.target.value)}
									testId="delivery-memory-limit"
								/>
								<InputField
									label="Memory spike limit (MiB)"
									description="Requires Memory limit above; defaults to 25% of it."
									value={memorySpikeMib}
									placeholder="Auto"
									onChange={(e): void => setMemorySpikeMib(e.target.value)}
									testId="delivery-memory-spike"
								/>
							</div>
							<div className={styles.formRow}>
								<InputField
									label="Batch size"
									description="Default 8192 items."
									value={batchSize}
									placeholder="8192"
									onChange={(e): void => setBatchSize(e.target.value)}
									testId="delivery-batch-size"
								/>
								<InputField
									label="Batch max size"
									description="Default 10000 items (must be >= Batch size)."
									value={batchMaxSize}
									placeholder="10000"
									onChange={(e): void => setBatchMaxSize(e.target.value)}
									testId="delivery-batch-max"
								/>
								<InputField
									label="Batch timeout"
									description="Default 5s (100ms–60s)."
									value={batchTimeout}
									placeholder="5s"
									onChange={(e): void => setBatchTimeout(e.target.value)}
									testId="delivery-batch-timeout"
								/>
							</div>
						</div>

						<div className={styles.section}>
							<Text strong color="main">
								TLS & authentication headers
							</Text>
							<div className={styles.formRow}>
								<InputField
									label="CA certificate file"
									placeholder="/etc/signoz-secrets/ca.crt"
									value={caFile}
									onChange={(e): void => setCaFile(e.target.value)}
									testId="delivery-ca-file"
								/>
								<InputField
									label="Client cert file (mTLS)"
									placeholder="/etc/signoz-secrets/client.crt"
									value={certFile}
									onChange={(e): void => setCertFile(e.target.value)}
									testId="delivery-cert-file"
								/>
								<InputField
									label="Client key file (mTLS)"
									placeholder="/etc/signoz-secrets/client.key"
									value={keyFile}
									onChange={(e): void => setKeyFile(e.target.value)}
									testId="delivery-key-file"
								/>
							</div>
							<div className={styles.checks}>
								<Checkbox
									color="primary"
									value={tlsInsecure}
									onChange={(v): void => setTlsInsecure(v === true)}
									testId="delivery-tls-insecure"
								>
									Disable TLS (plaintext gRPC)
								</Checkbox>
								<Checkbox
									color="primary"
									value={tlsSkipVerify}
									onChange={(v): void => setTlsSkipVerify(v === true)}
									testId="delivery-tls-skip-verify"
								>
									Skip TLS certificate verification
								</Checkbox>
							</div>
							<div className={styles.formRow}>
								<SelectField
									label="Secret header source"
									placeholder="None"
									items={secretItems}
									value={secretName}
									onChange={(v): void => setSecretName(String(v ?? ''))}
									testId="delivery-secret-name"
								/>
								{secretName && (
									<>
										<InputField
											label="Header name"
											required
											placeholder="signoz-ingestion-key"
											value={secretHeader}
											onChange={(e): void => setSecretHeader(e.target.value)}
											testId="delivery-secret-header"
										/>
										<InputField
											label="Value prefix"
											placeholder="Bearer "
											value={secretPrefix}
											onChange={(e): void => setSecretPrefix(e.target.value)}
											testId="delivery-secret-prefix"
										/>
									</>
								)}
							</div>
							<InputField
								label="Static headers"
								description="Non-secret metadata only (comma- or newline-separated key=value). Use Secret header source above for API keys or tokens."
								placeholder="x-env=prod, x-team=platform"
								value={headersText}
								onChange={(e): void => setHeadersText(e.target.value)}
								testId="delivery-headers"
							/>
						</div>
					</div>
				)}

				{tab === 'extras' && (
					<div
						className={styles.deliverySection}
						data-testid="delivery-panel-extras"
					>
						<div className={styles.toolbar}>
							<Text>
								Send telemetry to additional OTLP endpoints, local JSON archive files,
								or Kafka topics (fan-out or via Routing rules).
							</Text>
							<Button
								variant="outlined"
								color="secondary"
								size="sm"
								prefix={<Plus size={14} />}
								disabled={extras.length >= 10}
								disabledTooltip="At most 10 extra destinations per cluster"
								onClick={addExtra}
								testId="add-extra-destination"
							>
								Add destination
							</Button>
						</div>

						{extras.length === 0 ? (
							<div className={styles.deliveryCard}>
								<Text>
									No extra destinations configured. Click &ldquo;Add destination&rdquo;
									to archive logs to disk, stream to Kafka, or mirror to another OTLP
									backend.
								</Text>
							</div>
						) : (
							extras.map((dest, idx) => (
								<div
									key={dest.draftKey}
									className={styles.deliveryCard}
									data-testid={`extra-dest-${idx}`}
								>
									<div className={styles.healthCardHead}>
										<Text strong color="main">
											{dest.name || `Destination ${idx + 1}`}
										</Text>
										<div className={styles.actions}>
											<Checkbox
												color="primary"
												value={dest.paused}
												onChange={(v): void =>
													updateExtra(dest.draftKey, { paused: v === true })
												}
												testId={`extra-dest-paused-${idx}`}
											>
												Paused
											</Checkbox>
											<Button
												variant="ghost"
												color="secondary"
												size="sm"
												icon
												aria-label={`Remove destination ${idx + 1}`}
												onClick={(): void => removeExtra(dest.draftKey)}
												testId={`extra-dest-remove-${idx}`}
											>
												<Trash2 size={14} />
											</Button>
										</div>
									</div>

									<div className={styles.formRow}>
										<InputField
											label="Name"
											required
											value={dest.name}
											placeholder="Compliance archive"
											onChange={(e): void => {
												const nextName = e.target.value;
												updateExtra(dest.draftKey, {
													name: nextName,
													...(dest.idCustomized
														? {}
														: { id: slugify(nextName, `dest-${idx + 1}`) }),
												});
											}}
											testId={`extra-dest-name-${idx}`}
										/>
										<InputField
											label="ID slug"
											required
											value={dest.id}
											placeholder="compliance-archive"
											onChange={(e): void =>
												updateExtra(dest.draftKey, {
													id: e.target.value,
													idCustomized: true,
												})
											}
											testId={`extra-dest-id-${idx}`}
										/>
										<SelectField
											label="Exporter type"
											placeholder="Select exporter"
											items={EXTRA_KIND_ITEMS}
											value={dest.kind}
											onChange={(v): void => {
												if (
													v === 'otlp_http' ||
													v === 'otlp_grpc' ||
													v === 'file' ||
													v === 'kafka'
												) {
													updateExtra(dest.draftKey, { kind: v });
												}
											}}
											testId={`extra-dest-kind-${idx}`}
										/>
									</div>

									<div className={styles.checks}>
										{SIGNAL_ITEMS.map(({ value, label }) => (
											<Checkbox
												key={value}
												color="primary"
												value={dest.signals.includes(value)}
												onChange={(checked): void => {
													const nextSignals = checked
														? [...dest.signals, value]
														: dest.signals.filter((s) => s !== value);
													if (nextSignals.length > 0) {
														updateExtra(dest.draftKey, { signals: nextSignals });
													}
												}}
												testId={`extra-dest-signal-${idx}-${value}`}
											>
												{label}
											</Checkbox>
										))}
									</div>

									{(dest.kind === 'otlp_http' || dest.kind === 'otlp_grpc') && (
										<div className={styles.formRow}>
											<InputField
												label="Endpoint"
												required
												placeholder={
													dest.kind === 'otlp_grpc'
														? 'https://otlp.backup.internal:4317'
														: 'https://otlp.backup.internal:4318'
												}
												value={dest.endpoint}
												onChange={(e): void =>
													updateExtra(dest.draftKey, { endpoint: e.target.value })
												}
												testId={`extra-dest-endpoint-${idx}`}
											/>
											<SelectField
												label="Compression"
												placeholder="Select compression"
												items={COMPRESSION_ITEMS}
												value={dest.compression}
												onChange={(v): void => {
													if (v === 'gzip' || v === 'zstd' || v === 'none') {
														updateExtra(dest.draftKey, { compression: v });
													}
												}}
												testId={`extra-dest-compression-${idx}`}
											/>
										</div>
									)}

									{dest.kind === 'file' && (
										<InputField
											label="File path"
											description="Must be under /var/lib/otelcol/ or /tmp/ (auto-rotates at 100 MB, 7 days)."
											required
											placeholder="/var/lib/otelcol/archive/logs.json"
											value={dest.filePath}
											onChange={(e): void =>
												updateExtra(dest.draftKey, { filePath: e.target.value })
											}
											testId={`extra-dest-filepath-${idx}`}
										/>
									)}

									{dest.kind === 'kafka' && (
										<div className={styles.formRow}>
											<InputField
												label="Kafka brokers"
												required
												placeholder="kafka-1.internal:9092, kafka-2.internal:9092"
												value={dest.brokersText}
												onChange={(e): void =>
													updateExtra(dest.draftKey, { brokersText: e.target.value })
												}
												testId={`extra-dest-brokers-${idx}`}
											/>
											<InputField
												label="Topic"
												required
												placeholder="otel-audit-logs"
												value={dest.topic}
												onChange={(e): void =>
													updateExtra(dest.draftKey, { topic: e.target.value })
												}
												testId={`extra-dest-topic-${idx}`}
											/>
										</div>
									)}
								</div>
							))
						)}
					</div>
				)}

				{tab === 'routing' && (
					<div
						className={styles.deliverySection}
						data-testid="delivery-panel-routing"
					>
						<div className={styles.toolbar}>
							<Text>
								Conditionally route matching records to extra destinations using SigNoz
								Explorer filter syntax (compiled to the OpenTelemetry routing
								connector). Copy rules evaluate independently; move rules stop further
								evaluation for matched records.
							</Text>
							<Button
								variant="outlined"
								color="secondary"
								size="sm"
								prefix={<Plus size={14} />}
								disabled={extras.length === 0 || rules.length >= 32}
								disabledTooltip={
									extras.length === 0
										? 'Add an extra destination first'
										: 'At most 32 routing rules per cluster'
								}
								onClick={addRule}
								testId="add-routing-rule"
							>
								Add rule
							</Button>
						</div>

						{extras.length === 0 ? (
							<div className={styles.deliveryCard}>
								<Text>
									Add at least one extra destination in the &ldquo;Extra
									destinations&rdquo; tab before defining conditional routing rules.
								</Text>
							</div>
						) : rules.length === 0 ? (
							<div className={styles.deliveryCard}>
								<Text>
									No routing rules configured. All enabled extra destinations receive
									copies of their enabled signals directly.
								</Text>
							</div>
						) : (
							rules.map((rule, idx) => {
								const matchingDests = extras.filter((d) =>
									d.signals.includes(rule.signal),
								);
								return (
									<div
										key={rule.draftKey}
										className={styles.deliveryCard}
										data-testid={`routing-rule-${idx}`}
									>
										<div className={styles.healthCardHead}>
											<Text strong color="main">
												{rule.name || `Rule ${idx + 1}`}
											</Text>
											<Button
												variant="ghost"
												color="secondary"
												size="sm"
												icon
												aria-label={`Remove routing rule ${idx + 1}`}
												onClick={(): void => removeRule(rule.draftKey)}
												testId={`routing-rule-remove-${idx}`}
											>
												<Trash2 size={14} />
											</Button>
										</div>

										<div className={styles.formRow}>
											<InputField
												label="Rule name"
												required
												value={rule.name}
												placeholder="Archive ERROR logs"
												onChange={(e): void =>
													updateRule(rule.draftKey, { name: e.target.value })
												}
												testId={`routing-rule-name-${idx}`}
											/>
											<SelectField
												label="Signal"
												placeholder="Select signal"
												items={SIGNAL_SELECT_ITEMS}
												value={rule.signal}
												onChange={(v): void => {
													if (v === 'logs' || v === 'metrics' || v === 'traces') {
														const validKeys = new Set(
															extras
																.filter((d) => d.signals.includes(v))
																.map((d) => d.draftKey),
														);
														updateRule(rule.draftKey, {
															signal: v,
															destinationKeys: rule.destinationKeys.filter((k) =>
																validKeys.has(k),
															),
														});
													}
												}}
												testId={`routing-rule-signal-${idx}`}
											/>
										</div>

										<InputField
											label="Match condition"
											required
											placeholder={
												rule.signal === 'logs'
													? "severity_text = 'ERROR' AND service.name = 'payments'"
													: rule.signal === 'traces'
														? 'has_error = true OR duration_ms > 1000'
														: "metric_name = 'http.server.duration'"
											}
											value={rule.condition}
											onChange={(e): void =>
												updateRule(rule.draftKey, { condition: e.target.value })
											}
											testId={`routing-rule-condition-${idx}`}
										/>

										<div className={styles.section}>
											<Text>Route matching records to:</Text>
											{matchingDests.length === 0 ? (
												<Text>{`No extra destinations accept ${rule.signal}.`}</Text>
											) : (
												<div className={styles.checks}>
													{matchingDests.map((dest) => (
														<Checkbox
															key={dest.draftKey}
															color="primary"
															value={rule.destinationKeys.includes(dest.draftKey)}
															onChange={(checked): void =>
																updateRule(rule.draftKey, {
																	destinationKeys: checked
																		? [...rule.destinationKeys, dest.draftKey]
																		: rule.destinationKeys.filter((k) => k !== dest.draftKey),
																})
															}
															testId={`routing-rule-dest-${idx}-${dest.id}`}
														>
															{dest.name || dest.id}
														</Checkbox>
													))}
												</div>
											)}
										</div>

										<Checkbox
											color="primary"
											value={rule.dropFromPrimary}
											onChange={(v): void =>
												updateRule(rule.draftKey, { dropFromPrimary: v === true })
											}
											testId={`routing-rule-drop-primary-${idx}`}
										>
											Move instead of copy (do not send matched records to primary SigNoz
											destination)
										</Checkbox>
									</div>
								);
							})
						)}
					</div>
				)}
			</div>
		</Dialog>
	);
}

export default DeliveryOptionsDialog;
