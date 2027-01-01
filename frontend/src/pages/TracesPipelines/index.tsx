import SignalPipelines from 'pages/Settings/Collectors/components/PipelinesTab/SignalPipelines';

import styles from 'pages/Settings/Collectors/Collectors.module.scss';

function TracesPipelines(): JSX.Element {
	return (
		<div className={styles.page}>
			<SignalPipelines signal="traces" />
		</div>
	);
}

export default TracesPipelines;
