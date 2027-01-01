import { RefObject, useEffect } from 'react';

/**
 * Makes the page outside of an element inert while it covers the page, so that Tab
 * stays inside. Direct children of the body keep working: menus, dialogs and toasts open there.
 */
export function useInertOutside(
	ref: RefObject<HTMLElement>,
	isActive: boolean,
): void {
	useEffect(() => {
		const changed: Element[] = [];
		let element: HTMLElement | null = isActive ? ref.current : null;
		while (element?.parentElement && element.parentElement !== document.body) {
			for (const sibling of element.parentElement.children) {
				if (sibling !== element && !sibling.hasAttribute('inert')) {
					sibling.setAttribute('inert', '');
					changed.push(sibling);
				}
			}
			element = element.parentElement;
		}
		return (): void => changed.forEach((el) => el.removeAttribute('inert'));
	}, [ref, isActive]);
}
