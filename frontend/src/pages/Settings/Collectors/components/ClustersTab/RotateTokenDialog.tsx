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
import Choice from '../Choice';
import ErrorCallout from '../ErrorCallout';
import Text from '../Text';

import styles from '../../Collectors.module.scss';

const GRACE_OPTIONS = [
	{ value: '0', label: 'Revoke immediately (0h)' },
	{ value: '1', label: 'Keep old token valid for 1 hour' },
	{ value: '24', label: 'Keep old token valid for 24 hours' },
	{ value: '72', label: 'Keep old token valid for 72 hours' },
];

interface RotateTokenDialogProps {
	cluster: CollectorCluster;
	onClose: () => void;
}

function RotateTokenDialog({
	cluster,
	onClose,
}: RotateTokenDialogProps): JSX.Element {
	const [token, setToken] = useState<string | null>(null);
	const [graceHours, setGraceHours] = useState('24');
	const rotate = useCollectorMutation((hours: number) =>
		rotateClusterToken(cluster.id, hours),
	);

	const handleRotate = (): void => {
		rotate.mutate(Number(graceHours), {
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
							Save this token now. It will not be shown again.{' '}
							{Number(graceHours) > 0
								? `The previous token remains accepted for ${graceHours}h while you update collectors in ${cluster.name}.`
								: `Update the token on the collectors of ${cluster.name} so they reconnect.`}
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
					<>
						<Text>
							Choose whether active collectors in {cluster.name} should keep connecting
							with the current token during rollout of the new one.
						</Text>
						<Choice
							label="Token overlap window"
							items={GRACE_OPTIONS}
							value={graceHours}
							onChange={setGraceHours}
							placeholder="Keep old token valid for 24 hours"
							testId="rotate-token-grace"
						/>
						<Text>
							{Number(graceHours) === 0
								? 'The current OpAMP token will be revoked immediately and active collectors will disconnect until restarted.'
								: `The current OpAMP token stays valid for ${graceHours} hour(s), letting you roll out the new token without disconnecting collectors.`}
						</Text>
					</>
				)}
			</div>
		</Dialog>
	);
}

export default RotateTokenDialog;
