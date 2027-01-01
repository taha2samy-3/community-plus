/** Returns a copy with one row changed. */
export function withRow<T>(rows: T[], index: number, patch: Partial<T>): T[] {
	return rows.map((row, at) => (at === index ? { ...row, ...patch } : row));
}

export function withoutRow<T>(rows: T[], index: number): T[] {
	return rows.filter((_, at) => at !== index);
}

/** Words in a text field, with a comma between them. */
export function toWords(text: string): string[] {
	return text
		.split(',')
		.map((word) => word.trim())
		.filter(Boolean);
}
