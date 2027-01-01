import { render, screen, userEvent, within } from 'tests/test-utils';

import PrettyView from '../PrettyView';

jest.mock('react-use', () => ({
	...jest.requireActual('react-use'),
	useCopyToClipboard: (): [unknown, jest.Mock] => [{}, jest.fn()],
}));

jest.mock('@signozhq/ui/toast', () => ({
	...jest.requireActual('@signozhq/ui/toast'),
	toast: { success: jest.fn(), danger: jest.fn() },
}));

describe('PrettyView', () => {
	it('keeps a nested node expanded when one of its menu actions is picked', async () => {
		const user = userEvent.setup();
		render(
			<PrettyView
				data={{ resource: { 'service.name': 'checkout' } }}
				searchable={false}
			/>,
		);
		expect(screen.getByText(/checkout/)).toBeInTheDocument();

		await user.click(screen.getByTestId('pretty-view-actions-resource'));
		await user.click(await screen.findByRole('menuitem', { name: 'Copy Value' }));

		expect(screen.getByText(/checkout/)).toBeInTheDocument();
	});

	it('keeps fields apart that look the same', async () => {
		const user = userEvent.setup({ pointerEventsCheck: 0 });
		const onClick = jest.fn();
		render(
			<PrettyView
				data={{ 'a.b': 'literal', a: { b: 'nested' }, constructor: 'own' }}
				searchable={false}
				showPinned
				pinnedFieldsValue={['["a.b"]', '["a","b"]']}
				onPinnedFieldsChange={jest.fn()}
				actions={[{ key: 'custom', label: 'Custom', onClick }]}
			/>,
		);

		const pinned = screen.getByTestId('pretty-view-pinned');
		expect(pinned).toHaveTextContent('literal');
		expect(pinned).toHaveTextContent('nested');

		const buttons = screen.getAllByTestId('pretty-view-actions-a.b');
		expect(buttons).toHaveLength(4);
		for (const button of buttons) {
			await user.click(button);
			await user.click(await screen.findByRole('menuitem', { name: 'Custom' }));
		}
		expect(
			onClick.mock.calls.map(([context]) => context.fieldValue),
		).toStrictEqual(
			onClick.mock.calls.map(([context]) =>
				context.fieldKeyPath.length === 1 ? 'literal' : 'nested',
			),
		);
	});

	it('keeps every pinned field, whatever its name, and its own path on objects', async () => {
		const user = userEvent.setup({ pointerEventsCheck: 0 });
		const onClick = jest.fn();
		render(
			<PrettyView
				data={{
					'a.b': 'literal',
					'a.b (2)': 'numbered',
					'["a","b"]': 'serialized',
					a: { b: { c: 'nested' } },
				}}
				searchable={false}
				showPinned
				pinnedFieldsValue={[
					'["a.b"]',
					'["a","b"]',
					'["a.b (2)"]',
					'["[\\"a\\",\\"b\\"]"]',
				]}
				onPinnedFieldsChange={jest.fn()}
				actions={[{ key: 'custom', label: 'Custom', onClick }]}
			/>,
		);

		const pinned = screen.getByTestId('pretty-view-pinned');
		['literal', 'numbered', 'serialized', 'nested'].forEach((text) =>
			expect(pinned).toHaveTextContent(text),
		);

		const actions = within(pinned).getAllByTestId('pretty-view-actions-a.b');
		for (const button of actions) {
			await user.click(button);
			await user.click(await screen.findByRole('menuitem', { name: 'Custom' }));
		}
		expect(
			onClick.mock.calls.map(([context]) => context.fieldKeyPath),
		).toStrictEqual([['a.b'], ['a', 'b']]);
	});
});
