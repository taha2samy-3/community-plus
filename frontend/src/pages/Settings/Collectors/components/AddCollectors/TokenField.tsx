import { useState } from 'react';
import { Button } from '@signozhq/ui/button';
import { InputField } from '@signozhq/ui/input';
import { CollectorCluster, rotateClusterToken } from 'api/collectors';

import { useCollectorMutation } from '../../hooks/useCollectors';
import ConfirmDialog from '../ConfirmDialog';

import styles from '../../Collectors.module.scss';

interface TokenFieldProps {
	cluster: CollectorCluster;
	token: string;
	onChange: (token: string) => void;
}

/** SigNoz keeps no readable copy of a token, so an old one is typed or replaced. */
function TokenField({
	cluster,
	token,
	onChange,
}: TokenFieldProps): JSX.Element {
	const [isRotating, setIsRotating] = useState(false);
	const { mutateAsync: rotate } = useCollectorMutation(rotateClusterToken);

	return (
		<>
			<div className={styles.formRow}>
				<InputField
					label={`Token of ${cluster.name}`}
					description="From the command that you ran first. SigNoz cannot show it again."
					value={token}
					placeholder="Paste it here"
					autoComplete="off"
					onChange={(e): void => onChange(e.target.value.trim())}
					testId="cluster-token"
				/>
			</div>
			<div className={styles.actions}>
				<Button
					variant="outlined"
					color="secondary"
					size="sm"
					onClick={(): void => setIsRotating(true)}
					testId="new-token"
				>
					Create a new token
				</Button>
			</div>
			{isRotating && (
				<ConfirmDialog
					title={`New token for ${cluster.name}`}
					description="The current token stops working at once. Collectors that are connected keep running with their last settings, but they cannot reach SigNoz until you run the new command on them too."
					confirmText="Create new token"
					onConfirm={async (): Promise<void> =>
						onChange((await rotate(cluster.id)).token)
					}
					onClose={(): void => setIsRotating(false)}
					testId="rotate-token"
				/>
			)}
		</>
	);
}

export default TokenField;
