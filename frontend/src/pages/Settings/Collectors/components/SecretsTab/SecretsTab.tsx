import { useCallback, useState } from 'react';
import { Plus, Trash2 } from '@signozhq/icons';
import { Button } from '@signozhq/ui/button';
import { Skeleton } from '@signozhq/ui/skeleton';
import { CollectorSecret, deleteSecret } from 'api/collectors';

import { useCollectorMutation } from '../../hooks/useCollectors';
import { formatRelativeTime } from '../../utils';
import ConfirmDialog from '../ConfirmDialog';
import EmptyState from '../EmptyState';
import Text from '../Text';
import SecretFormDialog from './SecretFormDialog';

import styles from '../../Collectors.module.scss';

interface SecretsTabProps {
	secrets?: CollectorSecret[];
}

function SecretsTab({ secrets }: SecretsTabProps): JSX.Element {
	const [isAdding, setIsAdding] = useState(false);
	const [replacing, setReplacing] = useState<CollectorSecret | null>(null);
	const [deleting, setDeleting] = useState<CollectorSecret | null>(null);
	const { mutateAsync: remove } = useCollectorMutation(deleteSecret);
	const openAdd = useCallback((): void => setIsAdding(true), []);
	const closeForm = useCallback((): void => {
		setIsAdding(false);
		setReplacing(null);
	}, []);

	if (!secrets) {
		return (
			<div className={styles.tab}>
				<Skeleton active paragraph={{ rows: 4 }} />
			</div>
		);
	}

	const addButton = (
		<Button
			variant="solid"
			color="primary"
			size="sm"
			prefix={<Plus size={14} />}
			onClick={openAdd}
			testId="add-secret"
		>
			Add secret
		</Button>
	);

	return (
		<section className={styles.tab}>
			{secrets.length === 0 ? (
				<EmptyState
					title="No secrets yet"
					description="Passwords, tokens and certificates that the collectors need to read protected targets."
					action={addButton}
				/>
			) : (
				<>
					<div className={styles.toolbar}>
						<Text>
							Values are encrypted and never shown again. A cluster gets only the
							secrets that its sources use.
						</Text>
						{addButton}
					</div>
					<div className={styles.tableWrap}>
						<table className={styles.table} data-testid="secrets-table">
							<thead>
								<tr>
									<th>Name</th>
									<th>Kept in</th>
									<th>File in the collector</th>
									<th>Used by</th>
									<th>Changed</th>
									<th aria-label="Actions" />
								</tr>
							</thead>
							<tbody>
								{secrets.map((secret) => (
									<tr key={secret.id}>
										<td>{secret.name}</td>
										<td>{secret.kind === 'ui' ? 'SigNoz' : 'The cluster'}</td>
										<td className={styles.code}>{secret.filePath}</td>
										<td>
											<div className={styles.lines}>
												<span>{secret.usedBy.join(', ') || '-'}</span>
												{secret.deployedBy && secret.deployedBy.length > 0 && (
													<Text testId={`secret-deployed-${secret.name}`}>
														{`Deployed on: ${secret.deployedBy.join(', ')}`}
													</Text>
												)}
											</div>
										</td>
										<td className={styles.numeric}>
											{formatRelativeTime(secret.updatedAt)}
										</td>
										<td>
											<div className={styles.actionsEnd}>
												{secret.kind === 'ui' && (
													<Button
														variant="ghost"
														color="secondary"
														size="sm"
														onClick={(): void => setReplacing(secret)}
														testId={`replace-secret-${secret.name}`}
													>
														Replace value
													</Button>
												)}
												<Button
													variant="ghost"
													color="secondary"
													size="sm"
													icon
													aria-label={`Delete ${secret.name}`}
													disabled={secret.usedBy.length > 0}
													disabledTooltip="Used by a source"
													onClick={(): void => setDeleting(secret)}
													testId={`delete-secret-${secret.name}`}
												>
													<Trash2 size={14} />
												</Button>
											</div>
										</td>
									</tr>
								))}
							</tbody>
						</table>
					</div>
				</>
			)}

			{(isAdding || replacing) && (
				<SecretFormDialog secret={replacing} onClose={closeForm} />
			)}
			{deleting && (
				<ConfirmDialog
					title={`Delete ${deleting.name}`}
					description="The value cannot be recovered."
					confirmText="Delete secret"
					onConfirm={(): Promise<void> => remove(deleting.id)}
					onClose={(): void => setDeleting(null)}
					testId="delete-secret"
				/>
			)}
		</section>
	);
}

export default SecretsTab;
