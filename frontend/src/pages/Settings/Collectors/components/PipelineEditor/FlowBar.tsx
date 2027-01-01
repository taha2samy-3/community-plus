import styles from './PipelineEditor.module.scss';

interface FlowBarProps {
	total: number;
	left: number;
	/** Shown next to what is left, hatched. */
	dropped?: number;
}

/** How much of the data is left, as wide as its share. */
function FlowBar({ total, left, dropped = 0 }: FlowBarProps): JSX.Element {
	const share = (count: number): string =>
		`${total > 0 ? Math.min(100, (count / total) * 100) : 0}%`;
	return (
		<div className={styles.flow} aria-hidden>
			{/* oxlint-disable-next-line react/forbid-dom-props -- the width is data */}
			<div className={styles.flowLeft} style={{ width: share(left) }} />
			{dropped > 0 && (
				<div
					className={styles.flowDropped}
					// oxlint-disable-next-line react/forbid-dom-props -- the width is data
					style={{ left: share(left), width: share(dropped) }}
				/>
			)}
		</div>
	);
}

export default FlowBar;
