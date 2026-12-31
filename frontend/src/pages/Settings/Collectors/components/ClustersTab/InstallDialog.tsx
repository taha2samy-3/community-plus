import { useMemo, useState } from 'react';
import { Check, Loader, TriangleAlert } from '@signozhq/icons';
import { Button } from '@signozhq/ui/button';
import { Callout } from '@signozhq/ui/callout';
import { Dialog } from '@signozhq/ui/dialog';
import { InputField } from '@signozhq/ui/input';
import type {
	CollectorCluster,
	CollectorClusterWithToken,
} from 'api/collectors';
import CodeBlock from 'components/CodeBlock/CodeBlock';
import { getBaseUrl } from 'utils/basePath';

import { buildInstallCommand } from '../../installCommand';
import { isLocalAddress } from '../../utils';
import Text from '../Text';

import styles from '../../Collectors.module.scss';

interface InstallDialogProps {
	issued: CollectorClusterWithToken;
	/** The live state, which shows when the first collector connects. */
	cluster?: CollectorCluster;
	onClose: () => void;
}

function InstallDialog({
	issued,
	cluster,
	onClose,
}: InstallDialogProps): JSX.Element {
	const [signozUrl, setSignozUrl] = useState(getBaseUrl);
	const isConnected = (cluster?.connectedCount ?? 0) > 0;
	const command = useMemo(
		() =>
			buildInstallCommand({
				clusterName: issued.name,
				signozUrl,
				token: issued.token,
			}),
		[issued.name, issued.token, signozUrl],
	);

	return (
		<Dialog
			open
			title={`Install the collector in ${issued.name}`}
			description="Run this on a machine of the cluster that has Docker Compose."
			width="wide"
			onClose={(reason): void => {
				// The token cannot be shown again, so a stray click must not lose it.
				if (reason !== 'outside-press') {
					onClose();
				}
			}}
			testId="install-dialog"
			footerSuffix={
				<Button
					size="sm"
					variant="solid"
					color="primary"
					onClick={onClose}
					testId="install-done"
				>
					Done
				</Button>
			}
		>
			<div className={styles.form}>
				<Callout
					color="warning"
					size="sm"
					icon={<TriangleAlert />}
					testId="install-token-warning"
				>
					The command holds the token of this cluster. It is shown only now, so copy
					it before you close this window.
				</Callout>
				<InputField
					label="SigNoz address"
					description={
						isLocalAddress(signozUrl)
							? 'Other machines cannot reach this address. Enter the one they use.'
							: 'The address that the cluster uses to reach SigNoz.'
					}
					value={signozUrl}
					onChange={(e): void => setSignozUrl(e.target.value)}
					testId="install-signoz-url"
				/>
				<CodeBlock code={command} language="bash" />
				<div className={styles.actions} data-testid="install-state">
					{isConnected ? <Check size={14} /> : <Loader size={14} />}
					<Text color={isConnected ? 'main' : 'secondary'}>
						{isConnected
							? 'The collector is connected.'
							: 'Waiting for the first collector to connect.'}
					</Text>
				</div>
			</div>
		</Dialog>
	);
}

export default InstallDialog;
