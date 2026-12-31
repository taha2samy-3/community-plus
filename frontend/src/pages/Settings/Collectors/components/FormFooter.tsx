import type { ReactNode } from 'react';
import { Button } from '@signozhq/ui/button';

import styles from '../Collectors.module.scss';

interface FormFooterProps {
	submitText: string;
	isSaving: boolean;
	missing: string | null;
	onCancel: () => void;
	onSubmit: () => void;
	extra?: ReactNode;
}

function FormFooter({
	submitText,
	isSaving,
	missing,
	onCancel,
	onSubmit,
	extra,
}: FormFooterProps): JSX.Element {
	return (
		<div className={styles.actions}>
			{extra}
			<Button
				size="sm"
				variant="outlined"
				color="secondary"
				onClick={onCancel}
				testId="collectors-form-cancel"
			>
				Cancel
			</Button>
			<Button
				size="sm"
				variant="solid"
				color="primary"
				loading={isSaving}
				disabled={missing !== null}
				disabledTooltip={missing}
				onClick={onSubmit}
				testId="collectors-form-submit"
			>
				{submitText}
			</Button>
		</div>
	);
}

export default FormFooter;
