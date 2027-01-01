import { useState } from 'react';
import { ArrowRightLeft } from '@signozhq/icons';
import { Button } from '@signozhq/ui/button';
import type { CollectorCluster, CollectorPipeline } from 'api/collectors';

import MoveDialog from './MoveDialog';

interface MovePipelinesProps {
	clusters: CollectorCluster[];
	/** The pipelines that collectors already have. */
	here: CollectorPipeline[];
}

function MovePipelines({ clusters, here }: MovePipelinesProps): JSX.Element {
	const [isOpen, setIsOpen] = useState(false);

	return (
		<>
			<Button
				variant="outlined"
				color="secondary"
				size="sm"
				prefix={<ArrowRightLeft size={14} />}
				onClick={(): void => setIsOpen(true)}
				testId="move-pipelines"
			>
				Move from SigNoz
			</Button>
			{isOpen && (
				<MoveDialog
					clusters={clusters}
					here={here}
					onClose={(): void => setIsOpen(false)}
				/>
			)}
		</>
	);
}

export default MovePipelines;
