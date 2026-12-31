import { useState } from 'react';
import { InputField } from '@signozhq/ui/input';
import { SelectField } from '@signozhq/ui/select';
import type { CollectorClusterWithToken } from 'api/collectors';
import CodeBlock from 'components/CodeBlock/CodeBlock';

import { OTLP_ACCESS_OPTIONS } from '../../constants';
import {
	buildInstallCommand,
	getProjectName,
	OtlpAccess,
} from '../../installCommand';
import { isValidPort } from '../../utils';

import styles from '../../Collectors.module.scss';

const ACCESS_ITEMS = OTLP_ACCESS_OPTIONS.map((option) => ({
	type: 'item' as const,
	...option,
}));
const PORT_ERROR = 'Enter a port from 1 to 65535.';

interface InstallCommandProps {
	issued: CollectorClusterWithToken;
	signozUrl: string;
	/** SigNoz runs on the same machine, where it listens on 4317 and 4318. */
	isBesideSigNoz: boolean;
}

function InstallCommand({
	issued,
	signozUrl,
	isBesideSigNoz,
}: InstallCommandProps): JSX.Element {
	const [otlpAccess, setOtlpAccess] = useState<OtlpAccess>('machine');
	const [ports, setPorts] = useState<{ grpc?: string; http?: string }>({});

	const grpcPort = ports.grpc ?? (isBesideSigNoz ? '14317' : '4317');
	const httpPort = ports.http ?? (isBesideSigNoz ? '14318' : '4318');

	const hasPorts = otlpAccess !== 'containers';
	const isSamePort = grpcPort === httpPort;
	const isReady =
		!hasPorts || (isValidPort(grpcPort) && isValidPort(httpPort) && !isSamePort);

	let httpPortError = isValidPort(httpPort) ? undefined : PORT_ERROR;
	if (!httpPortError && isSamePort) {
		httpPortError = 'Use two different ports.';
	}

	const containersHint = `Containers reach it at collector:4317 and collector:4318 on the Docker network ${getProjectName(issued.id)}_default.`;

	return (
		<>
			<SelectField
				label="Who sends data to this collector"
				placeholder="Choose who"
				description={
					otlpAccess === 'network'
						? `Anyone who can reach these ports can send data, so protect them with a firewall. ${containersHint}`
						: containersHint
				}
				items={ACCESS_ITEMS}
				value={otlpAccess}
				onChange={(next): void =>
					setOtlpAccess(
						OTLP_ACCESS_OPTIONS.find((option) => option.value === next)?.value ??
							'machine',
					)
				}
				testId="install-otlp-access"
			/>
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
						error={httpPortError}
						onChange={(e): void =>
							setPorts((prev) => ({ ...prev, http: e.target.value.trim() }))
						}
						testId="install-http-port"
					/>
				</div>
			)}
			{isReady && (
				<CodeBlock
					code={buildInstallCommand({
						clusterId: issued.id,
						signozUrl,
						token: issued.token,
						otlpAccess,
						grpcPort: Number(grpcPort),
						httpPort: Number(httpPort),
					})}
					language="bash"
				/>
			)}
		</>
	);
}

export default InstallCommand;
