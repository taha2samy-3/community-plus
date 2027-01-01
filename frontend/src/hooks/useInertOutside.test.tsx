import { useRef } from 'react';
import { render, screen } from '@testing-library/react';
import AppToaster from 'components/AppToaster/AppToaster';

import { useInertOutside } from './useInertOutside';

function Page({ isFullscreen }: { isFullscreen: boolean }): JSX.Element {
	const ref = useRef<HTMLDivElement>(null);
	useInertOutside(ref, isFullscreen);
	return (
		<>
			<nav data-testid="nav" />
			<div>
				<AppToaster />
			</div>
			<main data-testid="main">
				<div ref={ref} data-testid="view" />
				<div data-testid="covered" />
			</main>
		</>
	);
}

describe('useInertOutside', () => {
	it('leaves the toasts usable', () => {
		render(<Page isFullscreen />);

		const regions = screen.getAllByRole('region', { name: /Notifications/ });
		regions.forEach((region) => {
			// An ancestor that is inert blocks the region, and no query shows that.
			// oxlint-disable-next-line signoz/no-dom-node-access
			expect(region.closest('[inert]')).toBeNull();
		});
	});

	it('makes only the covered parts of the page inert, and restores them', () => {
		const { rerender } = render(<Page isFullscreen />);

		expect(screen.getByTestId('nav')).toHaveAttribute('inert');
		expect(screen.getByTestId('covered')).toHaveAttribute('inert');
		expect(screen.getByTestId('main')).not.toHaveAttribute('inert');
		expect(screen.getByTestId('view')).not.toHaveAttribute('inert');

		rerender(<Page isFullscreen={false} />);
		expect(screen.getByTestId('nav')).not.toHaveAttribute('inert');
		expect(screen.getByTestId('covered')).not.toHaveAttribute('inert');
	});
});
