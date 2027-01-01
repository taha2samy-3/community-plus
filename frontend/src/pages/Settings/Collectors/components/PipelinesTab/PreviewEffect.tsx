import { Progress } from '@signozhq/ui/progress';

import Text from '../Text';

import styles from '../../Collectors.module.scss';

interface PreviewEffectProps {
	summary: string;
	reductionPercent: number;
}

/** What the rules save, as a sentence and a bar. */
function PreviewEffect({
	summary,
	reductionPercent,
}: PreviewEffectProps): JSX.Element {
	return (
		<div className={styles.effect}>
			<Text strong color="main" testId="preview-summary">
				{summary}
			</Text>
			<Progress
				percent={reductionPercent}
				color="success"
				aria-label="Saved"
				testId="preview-effect"
			/>
		</div>
	);
}

export default PreviewEffect;
