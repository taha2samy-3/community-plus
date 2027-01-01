import SignalPipelines from 'pages/Settings/Collectors/components/PipelinesTab/SignalPipelines';

import styles from 'pages/Settings/Collectors/Collectors.module.scss';

function MetricsPipelines(): JSX.Element {
	return (
		<div className={styles.page}>
			<SignalPipelines signal="metrics" />
		</div>
	);
}

export default MetricsPipelines;
