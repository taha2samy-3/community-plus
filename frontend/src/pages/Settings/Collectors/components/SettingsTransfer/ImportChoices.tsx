import { InputField } from '@signozhq/ui/input';
import { SelectField } from '@signozhq/ui/select';
import type { ImportSettingsResult } from 'api/collectors';

import { useClusters } from '../../hooks/useCollectors';
import type { UseSettingsImportReturn } from '../../types';
import Text from '../Text';

import styles from '../../Collectors.module.scss';

const CREATE = 'create';

interface ImportChoicesProps {
	form: UseSettingsImportReturn;
	result: ImportSettingsResult;
}

/** What only the user can answer: clusters and secret values that are not here. */
function ImportChoices({
	form,
	result,
}: ImportChoicesProps): JSX.Element | null {
	const { data: existing = [] } = useClusters();
	if (result.missingClusters.length + result.missingSecrets.length === 0) {
		return null;
	}

	return (
		<>
			{result.missingClusters.length > 0 && (
				<div className={styles.section}>
					<Text strong color="main">
						Clusters that are not here
					</Text>
					<div className={styles.formRow}>
						{result.missingClusters.map(({ name, canCreate }) => (
							<SelectField
								key={name}
								label={name}
								placeholder="Choose a cluster"
								description={
									canCreate && !form.clusters[name]
										? 'Replace its token after the import to get the install command.'
										: undefined
								}
								items={[
									...(canCreate
										? [
												{
													type: 'item' as const,
													value: CREATE,
													label: 'Create it',
												},
											]
										: []),
									...existing.map((cluster) => ({
										type: 'item' as const,
										value: cluster.id,
										label: `Use ${cluster.name}`,
									})),
								]}
								value={
									existing.find((cluster) => cluster.name === form.clusters[name])?.id ??
									(canCreate ? CREATE : undefined)
								}
								onChange={(id): void =>
									form.chooseCluster(
										name,
										existing.find((cluster) => cluster.id === id)?.name ?? '',
									)
								}
								testId={`import-cluster-${name}`}
							/>
						))}
					</div>
				</div>
			)}
			{result.missingSecrets.length > 0 && !form.isOutdated && (
				<div className={styles.section}>
					<Text strong color="main">
						Secret values, which are never in the file
					</Text>
					<div className={styles.formRow}>
						{result.missingSecrets.map((name) => (
							<InputField.Password
								key={name}
								label={name}
								required
								autoComplete="new-password"
								value={form.secretValues[name] ?? ''}
								onChange={(e): void => form.setSecretValue(name, e.target.value)}
								testId={`import-secret-${name}`}
							/>
						))}
					</div>
				</div>
			)}
		</>
	);
}

export default ImportChoices;
