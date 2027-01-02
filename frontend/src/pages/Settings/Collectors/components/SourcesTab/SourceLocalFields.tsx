import { useMemo } from 'react';
import { Checkbox } from '@signozhq/ui/checkbox';
import { InputField } from '@signozhq/ui/input';
import { SelectField } from '@signozhq/ui/select';
import type { CollectorSecret } from 'api/collectors';

import type { SourceFormChange, SourceFormValues } from '../../types';

import styles from '../../Collectors.module.scss';

const NONE_SECRET = '__none__';

const JOURNALD_PRIORITY_ITEMS = [
	{ type: 'item' as const, value: 'emerg', label: 'emerg (0)' },
	{ type: 'item' as const, value: 'alert', label: 'alert (1)' },
	{ type: 'item' as const, value: 'crit', label: 'crit (2)' },
	{ type: 'item' as const, value: 'err', label: 'err (3)' },
	{ type: 'item' as const, value: 'warning', label: 'warning (4)' },
	{ type: 'item' as const, value: 'notice', label: 'notice (5)' },
	{ type: 'item' as const, value: 'info', label: 'info (6)' },
	{ type: 'item' as const, value: 'debug', label: 'debug (7)' },
];

const SYSLOG_TRANSPORT_ITEMS = [
	{ type: 'item' as const, value: 'udp', label: 'UDP' },
	{ type: 'item' as const, value: 'tcp', label: 'TCP (optional TLS)' },
];

const SYSLOG_PROTOCOL_ITEMS = [
	{ type: 'item' as const, value: 'rfc5424', label: 'RFC 5424 (modern)' },
	{ type: 'item' as const, value: 'rfc3164', label: 'RFC 3164 (BSD)' },
];

interface SourceLocalFieldsProps {
	values: SourceFormValues;
	change: SourceFormChange;
	secrets: CollectorSecret[];
}

/** For the kinds that read locally or listen on a port without target addresses. */
function SourceLocalFields({
	values,
	change,
	secrets,
}: SourceLocalFieldsProps): JSX.Element | null {
	const secretFileItems = useMemo(
		() => [
			{ type: 'item' as const, value: NONE_SECRET, label: 'None' },
			...secrets.map(({ name, filePath }) => ({
				type: 'item' as const,
				value: filePath,
				label: name,
			})),
		],
		[secrets],
	);

	switch (values.kind) {
		case 'log_files':
			return (
				<>
					<div className={styles.formRow}>
						<InputField.TextArea
							enterKeyHint="enter"
							label="Files"
							description="One full path on each line. * is any name, ** any folders."
							required
							rows={3}
							value={values.paths}
							placeholder={'/var/log/app/*.log\nC:\\app\\logs\\*.log'}
							onChange={(e): void => change({ paths: e.target.value })}
							testId="source-paths"
						/>
						<InputField.TextArea
							enterKeyHint="enter"
							label="Except"
							rows={3}
							value={values.excludePaths}
							placeholder="/var/log/app/*.gz"
							onChange={(e): void => change({ excludePaths: e.target.value })}
							testId="source-exclude-paths"
						/>
					</div>
					<InputField
						label="A new log starts with (regex)"
						description="For logs with several lines, such as stack traces. Empty when every line is a log."
						value={values.lineStart}
						placeholder="^\d{4}-\d{2}-\d{2}"
						onChange={(e): void => change({ lineStart: e.target.value })}
						testId="source-line-start"
					/>
					<Checkbox
						color="primary"
						value={values.fromStart}
						onChange={(isOn): void => change({ fromStart: isOn === true })}
						testId="source-from-start"
					>
						Also read what is in the files already
					</Checkbox>
				</>
			);
		case 'kubernetes_logs':
			return (
				<div className={styles.formRow}>
					<InputField
						label="Only these namespaces"
						value={values.namespaces}
						placeholder="All"
						onChange={(e): void => change({ namespaces: e.target.value })}
						testId="source-namespaces"
					/>
					<InputField
						label="Except these namespaces"
						value={values.excludeNamespaces}
						placeholder="kube-system"
						onChange={(e): void => change({ excludeNamespaces: e.target.value })}
						testId="source-exclude-namespaces"
					/>
				</div>
			);
		case 'windows_events':
			return (
				<InputField.TextArea
					enterKeyHint="enter"
					label="Event logs"
					description="One on each line. Application and System when it is empty."
					rows={3}
					value={values.channels}
					placeholder={'Application\nSystem\nSecurity'}
					onChange={(e): void => change({ channels: e.target.value })}
					testId="source-channels"
				/>
			);
		case 'journald':
			return (
				<>
					<div className={styles.formRow}>
						<InputField.TextArea
							enterKeyHint="enter"
							label="Systemd units"
							description="One unit per line (e.g. sshd, docker). Leave empty to read all units."
							rows={3}
							value={values.units}
							placeholder={'sshd\ndocker\nkubelet'}
							onChange={(e): void => change({ units: e.target.value })}
							testId="source-journald-units"
						/>
						<SelectField
							label="Minimum priority"
							description="Runs on native Linux systemd hosts with journalctl (skipped on Windows and Kubernetes containers)."
							placeholder="Choose priority"
							items={JOURNALD_PRIORITY_ITEMS}
							value={values.priority || 'info'}
							onChange={(priority): void => change({ priority })}
							testId="source-journald-priority"
						/>
					</div>
					<Checkbox
						color="primary"
						value={values.fromStart}
						onChange={(isOn): void => change({ fromStart: isOn === true })}
						testId="source-from-start"
					>
						Also read older journal entries from the beginning
					</Checkbox>
				</>
			);
		case 'syslog':
			return (
				<>
					<div className={styles.formRow}>
						<InputField
							label="Listen address"
							description="Host and port the collector binds to. Pass &syslogPort=<port>&syslogProtocol=udp|tcp to the Docker or Kubernetes installer to publish this port explicitly."
							required
							value={values.listenAddress}
							placeholder="0.0.0.0:54526"
							onChange={(e): void => change({ listenAddress: e.target.value })}
							testId="source-syslog-address"
						/>
						<SelectField
							label="Transport"
							placeholder="Choose transport"
							items={SYSLOG_TRANSPORT_ITEMS}
							value={values.transport}
							onChange={(transport): void =>
								change(
									transport === 'tcp'
										? { transport: 'tcp' }
										: { transport: 'udp', certFile: '', keyFile: '', caFile: '' },
								)
							}
							testId="source-syslog-transport"
						/>
						<SelectField
							label="Protocol"
							placeholder="Choose protocol"
							items={SYSLOG_PROTOCOL_ITEMS}
							value={values.syslogProtocol}
							onChange={(syslogProtocol): void =>
								change({
									syslogProtocol: syslogProtocol === 'rfc3164' ? 'rfc3164' : 'rfc5424',
								})
							}
							testId="source-syslog-protocol"
						/>
					</div>
					{values.transport === 'tcp' && (
						<div className={styles.formRow}>
							<SelectField
								label="Server certificate (optional TLS)"
								description="From Secrets tab."
								placeholder="None"
								items={secretFileItems}
								value={values.certFile || NONE_SECRET}
								onChange={(v): void => change({ certFile: v === NONE_SECRET ? '' : v })}
								testId="source-syslog-cert"
							/>
							<SelectField
								label="Server key"
								description="Required with server cert."
								placeholder="None"
								items={secretFileItems}
								value={values.keyFile || NONE_SECRET}
								onChange={(v): void => change({ keyFile: v === NONE_SECRET ? '' : v })}
								testId="source-syslog-key"
							/>
							<SelectField
								label="Client CA (optional mTLS)"
								description="Emitted as client_ca_file."
								placeholder="None"
								items={secretFileItems}
								value={values.caFile || NONE_SECRET}
								onChange={(v): void => change({ caFile: v === NONE_SECRET ? '' : v })}
								testId="source-syslog-ca"
							/>
						</div>
					)}
					<InputField.TextArea
						enterKeyHint="enter"
						label="Labels"
						description="Added to every syslog record. One name=value on each line."
						rows={2}
						value={values.labels}
						placeholder="source.kind=firewall"
						onChange={(e): void => change({ labels: e.target.value })}
						testId="source-labels"
					/>
				</>
			);
		case 'docker_stats':
			return (
				<div className={styles.formRow}>
					<InputField
						label="Docker endpoint"
						description="Default uses $SIGNOZ_HOST_ROOT/var/run/docker.sock (requires Docker daemon and host access)."
						value={values.dockerEndpoint}
						placeholder="unix:///var/run/docker.sock"
						onChange={(e): void => change({ dockerEndpoint: e.target.value })}
						testId="source-docker-endpoint"
					/>
					<InputField.TextArea
						enterKeyHint="enter"
						label="Excluded images"
						description="Optional glob patterns, one per line."
						rows={2}
						value={values.excludedImages}
						placeholder="*pause*"
						onChange={(e): void => change({ excludedImages: e.target.value })}
						testId="source-docker-excluded"
					/>
				</div>
			);
		default:
			return null;
	}
}

export default SourceLocalFields;
