import { useRef } from 'react';
import { render, screen } from '@testing-library/react';

import { useInertOutside } from './useInertOutside';

function Page({ isFullscreen }: { isFullscreen: boolean }): JSX.Element {
	const ref = useRef<HTMLDivElement>(null);
	useInertOutside(ref, isFullscreen);
	return (
		<>
			<nav data-testid="nav" />
			<main data-testid="main">
				<div ref={ref} data-testid="view" />
				<div data-testid="covered" />
			</main>
		</>
	);
}

describe('useInertOutside', () => {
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
