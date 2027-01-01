import { act, renderHook } from '@testing-library/react';
import { rest, server } from 'mocks-server/server';
import type { ReactNode } from 'react';
import type { CompletionResult } from '@codemirror/autocomplete';
import {
	AllTheProviders,
	NO_DELAY_USER_EVENT,
	render,
	screen,
	userEvent,
} from 'tests/test-utils';

import { expectationAt, fieldsOf } from '../suggest/filterContext';
import { fieldsBefore, quote, rank, unquote } from '../suggest/options';
import SuggestInput from '../suggest/SuggestInput';
import { useSuggestions } from '../suggest/useSuggestions';

const at = (text: string): ReturnType<typeof expectationAt> =>
	expectationAt(text, text.length);

describe('Filter context', () => {
	it.each([
		['', 'field', ''],
		['serv', 'field', 'serv'],
		['service.name ', 'operator', ''],
		['service.name NOT I', 'operator', 'I'],
		["service.name = 'ch", 'value', "'ch"],
		["service.name = 'checkout' ", 'joiner', ''],
		["a = 'AND' AND (b", 'field', 'b'],
		['a EXISTS ', 'joiner', ''],
	])('expects after %j a %s', (text, kind, typed) => {
		expect(at(text)).toMatchObject({ kind, text: typed });
	});

	it('knows the field and the bracket of a list', () => {
		expect(at('level IN ')).toMatchObject({
			kind: 'value',
			field: 'level',
			needsBracket: true,
		});
		expect(at("level IN ['a', ")).toMatchObject({
			kind: 'value',
			field: 'level',
			needsBracket: false,
			isInList: true,
		});
		expect(at("level IN ['a'] ")).toMatchObject({ kind: 'joiner' });
	});

	it('reads the fields of a filter, and not its values', () => {
		expect(
			fieldsOf("(a = 'b OR c') AND NOT d IN ['e', 'f'] OR g.h EXISTS"),
		).toStrictEqual(['a', 'd', 'g.h']);
	});
});

describe('Suggestions', () => {
	const wrapper = ({ children }: { children: ReactNode }): JSX.Element => (
		<AllTheProviders>{children}</AllTheProviders>
	);

	it('quotes texts and leaves numbers bare', () => {
		expect(quote('500')).toBe('500');
		expect(quote("a'b\\c")).toBe("'a\\'b\\\\c'");
		expect(unquote(quote("a'b\\c"))).toBe("a'b\\c");
	});

	it('offers only the fields that exist when a step starts', () => {
		const known = [
			{ name: 'user', step: 1, values: [] },
			{ name: 'body', step: 0, values: [] },
		];
		expect(fieldsBefore(known, 1).map(({ name }) => name)).toStrictEqual([
			'body',
		]);
		expect(fieldsBefore(known, 2)).toHaveLength(2);
	});

	it('puts names that start with the text first, and each only once', () => {
		expect(
			rank(
				[
					{ label: 'k8s.pod' },
					{ label: 'pod' },
					{ label: 'pod', detail: 'again' },
					{ label: 'x' },
				],
				'pod',
			),
		).toStrictEqual([{ label: 'pod' }, { label: 'k8s.pod' }]);
	});

	it('offers values of a field in quotes, and new fields of earlier steps', async () => {
		server.use(
			rest.get('http://localhost/api/v1/fields/values', (req, res, ctx) =>
				res(
					ctx.json({
						status: 'success',
						data: {
							values: { stringValues: [`${req.url.searchParams.get('name')}-a`] },
							complete: true,
						},
					}),
				),
			),
			rest.get('http://localhost/api/v1/fields/keys', (_req, res, ctx) =>
				res(ctx.status(500)),
			),
		);
		const { result } = renderHook(
			() =>
				useSuggestions({
					signal: 'logs',
					known: [{ name: 'app.user', values: ['42'], step: 1 }],
				}),
			{ wrapper },
		);

		await act(async () => {
			const values = await result.current.filter('team IN ', 8);
			expect(values?.options).toStrictEqual([
				{ label: 'team-a', apply: "['team-a']" },
			]);
			// The search of names fails here, and typing goes on.
			const fields = await result.current.filter('app', 3);
			expect(fields).toMatchObject({
				from: 0,
				to: 3,
				options: [{ label: 'app.user', detail: 'from step 1', apply: 'app.user ' }],
			});
		});
	});
});

describe('SuggestInput', () => {
	const user = userEvent.setup(NO_DELAY_USER_EVENT);

	it('lets the Tab key leave the field when nothing was typed', async () => {
		render(
			<>
				<SuggestInput
					label="Field"
					value=""
					onChange={jest.fn()}
					suggest={async (): Promise<CompletionResult> => ({
						from: 0,
						options: [{ label: 'service.name' }],
					})}
					testId="field"
				/>
				<button type="button" data-testid="after">
					After
				</button>
			</>,
		);

		await user.click(screen.getByTestId('field'));
		expect(await screen.findByText('service.name')).toBeInTheDocument();
		await user.tab();
		expect(screen.getByTestId('field')).toHaveTextContent('');
		expect(screen.getByTestId('after')).toHaveFocus();
	});
});
