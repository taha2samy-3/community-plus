import { useRef, useState } from 'react';

import type { RuleDraft, UseRuleDraftsReturn } from '../types';

export function useRuleDrafts<TType extends string>(
	initial: Omit<RuleDraft<TType>, 'id'>[],
): UseRuleDraftsReturn<TType> {
	const nextId = useRef(initial.length);
	const [rules, setRules] = useState<RuleDraft<TType>[]>(() =>
		initial.map((rule, id) => ({ ...rule, id })),
	);

	const add = (type: TType): void => {
		const id = nextId.current;
		nextId.current += 1;
		setRules((prev) => [...prev, { id, type, values: {} }]);
	};
	const change = (rule: RuleDraft<TType>): void =>
		setRules((prev) => prev.map((item) => (item.id === rule.id ? rule : item)));
	const remove = (id: number): void =>
		setRules((prev) => prev.filter((item) => item.id !== id));

	const move = (index: number, by: number): void =>
		setRules((prev) => {
			const next = [...prev];
			[next[index], next[index + by]] = [next[index + by], next[index]];
			return next;
		});

	const replace = (next: Omit<RuleDraft<TType>, 'id'>[]): void => {
		const first = nextId.current;
		nextId.current += next.length;
		setRules(next.map((rule, index) => ({ ...rule, id: first + index })));
	};

	return { rules, add, change, remove, move, replace };
}
