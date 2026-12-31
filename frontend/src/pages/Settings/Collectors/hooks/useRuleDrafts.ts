import { useRef, useState } from 'react';

import type { RuleDraft, UseRuleDraftsReturn } from '../types';

export function useRuleDrafts<TType extends string>(
	first: Omit<RuleDraft<TType>, 'id'>,
): UseRuleDraftsReturn<TType> {
	const nextId = useRef(1);
	const [rules, setRules] = useState<RuleDraft<TType>[]>([{ ...first, id: 0 }]);

	const add = (type: TType): void => {
		const id = nextId.current;
		nextId.current += 1;
		setRules((prev) => [...prev, { id, type, values: {} }]);
	};
	const change = (rule: RuleDraft<TType>): void =>
		setRules((prev) => prev.map((item) => (item.id === rule.id ? rule : item)));
	const remove = (id: number): void =>
		setRules((prev) => prev.filter((item) => item.id !== id));

	return { rules, add, change, remove };
}
