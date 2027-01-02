import type { StepType } from 'api/collectors';

import CumulativeToDeltaForm from './forms/CumulativeToDeltaForm';
import DedupForm from './forms/DedupForm';
import DeleteEmptyForm from './forms/DeleteEmptyForm';
import LogsToMetricsForm from './forms/LogsToMetricsForm';
import MapForm from './forms/MapForm';
import MaskForm from './forms/MaskForm';
import ParseForm from './forms/ParseForm';
import RemoveForm from './forms/RemoveForm';
import RenameForm from './forms/RenameForm';
import SampleForm from './forms/SampleForm';
import SetForm from './forms/SetForm';
import SeverityFilterForm from './forms/SeverityFilterForm';
import SeverityForm from './forms/SeverityForm';
import TimeForm from './forms/TimeForm';
import TraceForm from './forms/TraceForm';
import type { StepFormProps } from './forms/types';
import WhereField from './forms/WhereField';

const FORMS: Partial<Record<StepType, (props: StepFormProps) => JSX.Element>> =
	{
		parse: ParseForm,
		severity: SeverityForm,
		severity_filter: SeverityFilterForm,
		time: TimeForm,
		trace: TraceForm,
		set: SetForm,
		map: MapForm,
		rename: RenameForm,
		rename_metric: RenameForm,
		remove: RemoveForm,
		delete_empty: DeleteEmptyForm,
		mask: MaskForm,
		dedup: DedupForm,
		sample: SampleForm,
		cumulative_to_delta: CumulativeToDeltaForm,
		logs_to_metrics: LogsToMetricsForm,
	};

function StepForm(props: StepFormProps): JSX.Element {
	const { type } = props.step;
	const Form = FORMS[type];
	return (
		<>
			{Form && <Form {...props} />}
			{type !== 'sample' && type !== 'cumulative_to_delta' && (
				<WhereField {...props} />
			)}
		</>
	);
}

export default StepForm;
