import type { PipelineSignal, PreviewSample } from 'api/collectors';
import cx from 'classnames';

import { toSampleLine } from '../../pipelines/records';

import styles from './PipelineEditor.module.scss';

interface SampleRowProps {
	signal: PipelineSignal;
	sample: PreviewSample;
	pipelineId?: string;
	isOpen: boolean;
	onToggle: () => void;
	testId: string;
}

function goneText(
	{ dropped, merged, events }: PreviewSample,
	pipelineId?: string,
): string | null {
	if (merged) {
		return 'Added to another series';
	}
	if (!dropped) {
		return null;
	}
	const event = events?.find((item) => item.dropped);
	if (!event) {
		return 'Dropped';
	}
	return (event.pipelineId ?? '') === (pipelineId ?? '')
		? `Dropped by step ${event.step}`
		: `Dropped by ${event.pipeline ?? 'another pipeline'}`;
}

function SampleRow({
	signal,
	sample,
	pipelineId,
	isOpen,
	onToggle,
	testId,
}: SampleRowProps): JSX.Element {
	const before = toSampleLine(signal, sample.before);
	const after = sample.after && toSampleLine(signal, sample.after);
	const gone = goneText(sample, pipelineId);

	return (
		<button
			type="button"
			className={cx(styles.sample, isOpen && styles.sampleOpen)}
			aria-expanded={isOpen}
			onClick={onToggle}
			data-testid={testId}
		>
			<span className={styles.compare}>
				<span className={cx(styles.sampleText, gone && styles.sampleGone)}>
					{signal !== 'metrics' && (
						<span
							className={cx(styles.badge, styles.severity)}
							data-severity={before.badge}
						>
							{before.badge || '-'}
						</span>
					)}
					{before.text}
				</span>
				<span
					className={cx(
						styles.sampleText,
						styles.sampleAfter,
						(gone || !after) && styles.sampleGone,
					)}
				>
					{gone ?? (
						<>
							{signal !== 'metrics' && (
								<span
									className={cx(styles.badge, styles.severity)}
									data-severity={after?.badge}
								>
									{after?.badge || '-'}
								</span>
							)}
							{after?.text}
						</>
					)}
				</span>
			</span>
		</button>
	);
}

export default SampleRow;
