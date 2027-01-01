import { useAppContext } from 'providers/App/App';
import { USER_ROLES } from 'types/roles';

export const useIsAuditLogsAvailable = (): boolean => {
	const { user } = useAppContext();
	return user?.role === USER_ROLES.ADMIN;
};
