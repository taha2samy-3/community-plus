import { ReactNode, useEffect, useRef } from 'react';
import cx from 'classnames';
import { useInertOutside } from 'hooks/useInertOutside';

import TraceStoreSync from '../stores/TraceStoreSync';
import { useTraceStore } from '../stores/traceStore';

import styles from './TraceDetailsWrapper.module.scss';

interface TraceDetailsWrapperProps {
	children: ReactNode;
}

function TraceDetailsWrapper({
	children,
}: TraceDetailsWrapperProps): JSX.Element {
	const isFullscreen = useTraceStore((s) => s.isFullscreen);
	const setIsFullscreen = useTraceStore((s) => s.setIsFullscreen);
	const rootRef = useRef<HTMLDivElement>(null);
	useInertOutside(rootRef, isFullscreen);

	useEffect(() => {
		if (!isFullscreen) {
			return undefined;
		}
		const handleKeyDown = (event: KeyboardEvent): void => {
			// An open menu or dialog closes first, and marks the event as handled.
			if (event.key === 'Escape' && !event.defaultPrevented) {
				setIsFullscreen(false);
			}
		};
		window.addEventListener('keydown', handleKeyDown);
		return (): void => window.removeEventListener('keydown', handleKeyDown);
	}, [isFullscreen, setIsFullscreen]);

	useEffect(() => (): void => setIsFullscreen(false), [setIsFullscreen]);

	return (
		<TraceStoreSync>
			<div
				ref={rootRef}
				className={cx(styles.root, isFullscreen && styles.fullscreen)}
				data-testid="trace-details-wrapper"
				data-fullscreen={isFullscreen ? 'true' : 'false'}
			>
				{children}
			</div>
		</TraceStoreSync>
	);
}

export default TraceDetailsWrapper;
