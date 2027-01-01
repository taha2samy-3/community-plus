import { useState } from 'react';
import { InputField } from '@signozhq/ui/input';
import type { CollectorInstance } from 'api/collectors';
import { Checkbox } from '@signozhq/ui/checkbox';
import CodeBlock from 'components/CodeBlock/CodeBlock';
import { getBaseUrl } from 'utils/basePath';

import type { Access, Platform, Role } from '../../install/command';
import {
	ACCESS_ITEMS,
	buildInstallCommand,
	PLATFORMS,
	ROLE_ITEMS,
	suggestRole,
} from '../../install/command';
import { isLocalAddress, isValidPort, toContainerAddress } from '../../utils';
import Choice from '../Choice';
import Text from '../Text';

import styles from '../../Collectors.module.scss';

const PORT_ERROR = 'Enter a port from 1 to 65535.';

interface InstallPanelProps {
	platform: Platform;
	token: string;
	collectors: CollectorInstance[];
}

/** The command for a platform, with what can be chosen about it. */
function InstallPanel({
	platform,
	token,
	collectors,
}: InstallPanelProps): JSX.Element {
	const [signozUrl, setSignozUrl] = useState(getBaseUrl);
	// Kept from the start, so that the command does not change once its collector connects.
	const [role, setRole] = useState<Role>(() => suggestRole(collectors));
	const [access, setAccess] = useState<Access>('machine');
	const [readsHost, setReadsHost] = useState(true);
	// SigNoz itself listens on the usual ports of this machine.
	const isBesideSigNoz = isLocalAddress(signozUrl);
	const [ports, setPorts] = useState<{ grpc?: string; http?: string }>({});
	const grpcPort = ports.grpc ?? (isBesideSigNoz ? '14317' : '4317');
	const httpPort = ports.http ?? (isBesideSigNoz ? '14318' : '4318');
	const isMachine = platform !== 'kubernetes' && platform !== 'own';
	const hasPorts = isMachine && access !== 'containers';

	let httpError = isValidPort(httpPort) ? undefined : PORT_ERROR;
	if (!httpError && httpPort === grpcPort) {
		httpError = 'Use two different ports.';
	}
	const isReady = !hasPorts || (isValidPort(grpcPort) && !httpError);
	const accessItems = ACCESS_ITEMS.filter(
		({ value }) => value !== 'containers' || platform === 'docker',
	);

	return (
		<>
			<InputField
				label="SigNoz address"
				description={
					isBesideSigNoz
						? 'This works only on this same machine. For others, enter the address that they use.'
						: 'As seen from the collectors.'
				}
				value={signozUrl}
				onChange={(e): void => setSignozUrl(e.target.value)}
				testId="install-signoz-url"
			/>
			{isMachine && (
				<div className={styles.formRow}>
					<div className={styles.lines}>
						<Text color="main">What it reads</Text>
						<Choice
							label="What it reads"
							items={ROLE_ITEMS}
							value={role}
							onChange={(next): void =>
								setRole(next === 'machine' ? 'machine' : 'standalone')
							}
							testId="install-role"
						/>
						<Text>
							{role === 'machine'
								? 'Another collector of the cluster reads the Prometheus endpoints and databases.'
								: 'Only one collector of a cluster should read the addresses, or each value is stored twice.'}
						</Text>
					</div>
					<div className={styles.lines}>
						<Text color="main">Who sends data to it</Text>
						<Choice
							label="Who sends data to it"
							items={accessItems}
							value={access}
							onChange={(next): void =>
								setAccess(
									ACCESS_ITEMS.find(({ value }) => value === next)?.value ?? 'machine',
								)
							}
							testId="install-access"
						/>
						{access === 'network' && (
							<Text>
								Anyone who can reach its ports can send data, so protect them with a
								firewall.
							</Text>
						)}
					</div>
				</div>
			)}
			{hasPorts && (
				<div className={styles.formRow}>
					<InputField
						label="OTLP gRPC port"
						value={grpcPort}
						error={isValidPort(grpcPort) ? undefined : PORT_ERROR}
						onChange={(e): void =>
							setPorts((prev) => ({ ...prev, grpc: e.target.value.trim() }))
						}
						testId="install-grpc-port"
					/>
					<InputField
						label="OTLP HTTP port"
						value={httpPort}
						error={httpError}
						onChange={(e): void =>
							setPorts((prev) => ({ ...prev, http: e.target.value.trim() }))
						}
						testId="install-http-port"
					/>
				</div>
			)}
			{platform === 'docker' && (
				<Checkbox
					color="primary"
					value={readsHost}
					onChange={(isOn): void => setReadsHost(isOn === true)}
					testId="install-reads-host"
				>
					Let it read the files and numbers of the machine
				</Checkbox>
			)}
			<Text strong color="main">
				{PLATFORMS.find(({ value }) => value === platform)?.where}
			</Text>
			{isReady && (
				<div data-testid="install-command">
					<CodeBlock
						code={buildInstallCommand({
							platform,
							signozUrl,
							collectorUrl: toContainerAddress(signozUrl),
							token: token || '<token of the cluster>',
							role,
							access,
							grpcPort,
							httpPort,
							readsHost,
						})}
						language={platform === 'windows' ? 'powershell' : 'bash'}
					/>
				</div>
			)}
		</>
	);
}

export default InstallPanel;
