import { useState } from 'react';
import { Button } from '@signozhq/ui/button';
import { Dialog } from '@signozhq/ui/dialog';
import type { CollectorCluster } from 'api/collectors';
import { rotateClusterToken } from 'api/collectors';
import CodeBlock from 'components/CodeBlock/CodeBlock';
import { AppLink } from 'lib/router/AppLink';

import { useCollectorMutation } from '../../hooks/useCollectors';
import { addCollectorsLink } from '../../links';
import { getErrorMessage } from '../../utils';
import ErrorCallout from '../ErrorCallout';
import Text from '../Text';

import styles from '../../Collectors.module.scss';

interface RotateTokenDialogProps {
	cluster: CollectorCluster;
	onClose: () => void;
}

function RotateTokenDialog({
	cluster,
	onClose,
}: RotateTokenDialogProps): JSX.Element {
	const [token, setToken] = useState<string | null>(null);
	const rotate = useCollectorMutation(() => rotateClusterToken(cluster.id));

	const handleRotate = (): void => {
		rotate.mutate(undefined, {
			onSuccess: (res) => setToken(res.token),
		});
	};

	return (
		<Dialog
			open
			title={`New token for ${cluster.name}`}
			width="base"
			onClose={onClose}
			testId="rotate-token-dialog"
			footerSuffix={
				token ? (
					<Button
						size="sm"
						variant="solid"
						color="primary"
						onClick={onClose}
						testId="rotate-token-done"
					>
						Done
					</Button>
				) : (
					<div className={styles.actions}>
						<Button
							size="sm"
							variant="ghost"
							color="secondary"
							onClick={onClose}
							testId="rotate-token-cancel"
						>
							Cancel
						</Button>
						<Button
							size="sm"
							variant="solid"
							color="danger"
							loading={rotate.isLoading}
							onClick={handleRotate}
							testId="rotate-token-confirm"
						>
							Create new token
						</Button>
					</div>
				)
			}
		>
			<div className={styles.form}>
				<ErrorCallout
					message={
						rotate.error
							? getErrorMessage(rotate.error, 'The token could not be rotated.')
							: null
					}
					testId="rotate-token-error"
				/>
				{token ? (
					<>
						<Text color="main">
							Save this token now. It will not be shown again. Update the token on the
							collectors of {cluster.name} so they reconnect.
						</Text>
						<CodeBlock code={token} language="bash" />
						<AppLink
							to={addCollectorsLink(cluster.id)}
							className={styles.link}
							data-testid="rotate-token-install-link"
						>
							Open install commands for {cluster.name}
						</AppLink>
					</>
				) : (
					<Text>
						This invalidates the current OpAMP token immediately and disconnects
						active collectors in {cluster.name} until they are restarted with the new
						token.
					</Text>
				)}
			</div>
		</Dialog>
	);
}

export default RotateTokenDialog;
