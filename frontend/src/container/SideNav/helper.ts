import { routeConfig } from './config';

export const getQueryString = (
	availableParams: string[],
	params: URLSearchParams,
): string[] =>
	availableParams.map((param) => {
		if (params.has(param)) {
			return `${param}=${params.get(param)}`;
		}
		return '';
	});

/**
 * @deprecated This should be removed after https://github.com/SigNoz/engineering-pod/issues/5322 is done
 */
export const buildNavUrl = (key: string, queryString: string[]): string => {
	if (key.includes('?')) {
		const extra = queryString.filter(Boolean).join('&');
		return extra ? `${key}&${extra}` : key;
	}
	return `${key}?${queryString.join('&')}`;
};

export interface NavItemHrefOptions {
	/** Search of the current page. Shared filters are carried over from it. */
	search?: string;
	settingsKey?: string;
	settingsRoute?: string;
	aiAssistantKey?: string;
	aiAssistantRouteTemplate?: string;
	aiAssistantConversationId?: string | null;
}

export const getNavItemHref = (
	key: unknown,
	options: NavItemHrefOptions = {},
): string | undefined => {
	if (typeof key !== 'string') {
		return undefined;
	}
	if (
		options.settingsKey &&
		options.settingsRoute &&
		key === options.settingsKey
	) {
		return options.settingsRoute;
	}
	if (
		options.aiAssistantKey &&
		key === options.aiAssistantKey &&
		options.aiAssistantConversationId &&
		options.aiAssistantRouteTemplate
	) {
		return options.aiAssistantRouteTemplate.replace(
			':conversationId',
			options.aiAssistantConversationId,
		);
	}
	if (!key.startsWith('/')) {
		return undefined;
	}
	const sharedFilters = getQueryString(
		routeConfig[key] ?? [],
		new URLSearchParams(options.search),
	).filter(Boolean);
	return sharedFilters.length ? buildNavUrl(key, sharedFilters) : key;
};
