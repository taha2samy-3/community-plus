import type { PipelineSignal, PipelineStep } from 'api/collectors';

import type { Suggestions } from '../../../suggest/types';

export interface StepFormProps {
	signal: PipelineSignal;
	step: PipelineStep;
	change: (patch: Partial<PipelineStep>) => void;
	suggestions: Suggestions;
	/** Starts the test IDs of the fields. */
	testId: string;
}
