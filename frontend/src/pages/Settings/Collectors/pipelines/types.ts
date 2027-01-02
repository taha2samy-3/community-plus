import type { PipelineStep, StepType } from 'api/collectors';

/** A step with a key that stays when steps move. */
export interface StepDraft {
	id: number;
	step: PipelineStep;
}

export interface StepDefinition {
	type: StepType;
	label: string;
	/** What it is for, in the list of steps to add. */
	help: string;
	create: () => PipelineStep;
}

/** A field of a sample before and after the steps. */
export interface FieldChange {
	field: string;
	before: string;
	after: string;
	/** The last step of the edited pipeline that changed it, or 0. */
	step: number;
	/** Another pipeline that changed it. */
	pipeline?: string;
}

export interface SampleLine {
	badge: string;
	text: string;
}

export type SampleView = 'all' | 'changed' | 'dropped';

/** What a click on a field of a sample can add to the pipeline. */
export interface FieldAction {
	kind:
		| 'mask'
		| 'rename'
		| 'copy'
		| 'remove'
		| 'map'
		| 'drop'
		| 'keep'
		| 'filter';
	field: string;
	value: string;
}

export type TemplateCategory = 'hygiene' | 'k8s' | 'security' | 'parsing';

export interface PipelineTemplate {
	name: string;
	description: string;
	category?: TemplateCategory;
	steps: PipelineStep[];
}
