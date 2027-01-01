import Loadable from 'components/Loadable';
import { TabRoutes } from 'components/RouteTab/types';
import { matchRoute } from 'lib/router/matchRoute';
import ROUTES from 'constants/routes';
import { Compass, Cone, Workflow } from '@signozhq/icons';

const TracesExplorer = Loadable(() => import('pages/TracesExplorer'));
const TracesFunnelDetails = Loadable(() => import('pages/TracesFunnelDetails'));
const TracesFunnels = Loadable(() => import('pages/TracesFunnels'));

const TracesPipelines = Loadable(() => import('pages/TracesPipelines'));

export const tracesExplorer: TabRoutes = {
	Component: TracesExplorer,
	name: (
		<div className="tab-item">
			<Compass size={16} /> Explorer
		</div>
	),
	route: ROUTES.TRACES_EXPLORER,
	key: ROUTES.TRACES_EXPLORER,
};

export const tracesPipelines: TabRoutes = {
	Component: TracesPipelines,
	name: (
		<div className="tab-item">
			<Workflow size={16} /> Pipelines
		</div>
	),
	route: ROUTES.TRACES_PIPELINES,
	key: ROUTES.TRACES_PIPELINES,
};

export const tracesFunnel = (pathname: string): TabRoutes => ({
	Component: (): JSX.Element => {
		const isFunnelDetails = matchRoute(pathname, ROUTES.TRACES_FUNNELS_DETAIL);

		return isFunnelDetails ? <TracesFunnelDetails /> : <TracesFunnels />;
	},
	name: (
		<div className="tab-item">
			<Cone className="funnel-icon" size={16} /> Funnels
		</div>
	),
	route: ROUTES.TRACES_FUNNELS,
	key: ROUTES.TRACES_FUNNELS,
});
