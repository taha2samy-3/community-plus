import type { VersionChange } from 'api/collectors';
import cx from 'classnames';

import { describeChange, diffPipeline } from '../../review/diff';
import Text from '../Text';
import PipelineEffect from './PipelineEffect';

import styles from './ReviewPage.module.scss';

interface VersionChangesProps {
	changes: VersionChange[];
	clusterId: string;
}

function VersionChanges({
	changes,
	clusterId,
}: VersionChangesProps): JSX.Element {
	return (
		<div data-testid="version-changes">
			{changes.map((change) => {
				const { kind, signal, action, before, after } = change;
				const { title, action: what } = describeChange(change);
				const lines =
					kind === 'pipeline' && signal && action !== 'moved'
						? diffPipeline(signal, before, after)
						: [];
				return (
					<div key={`${title} ${what}`} className={styles.change}>
						<span>
							<Text strong color="main">
								{title}
							</Text>{' '}
							<Text>{what}</Text>
						</span>
						{lines.length > 0 && (
							<ul className={styles.lines}>
								{lines.map((line, index) => (
									<li
										// Steps can be equal, and the list never changes in place.
										// oxlint-disable-next-line react/no-array-index-key -- see above
										key={index}
										className={cx(
											styles.line,
											line.sign === '+' && styles.isAdded,
											line.sign === '−' && styles.isRemoved,
										)}
									>
										<span>{line.sign}</span>
										<span>{line.title}</span>
										<span className={styles.lineText}>{line.text}</span>
									</li>
								))}
							</ul>
						)}
						{signal && lines.length > 0 && (
							<PipelineEffect change={change} signal={signal} clusterId={clusterId} />
						)}
					</div>
				);
			})}
		</div>
	);
}

export default VersionChanges;
