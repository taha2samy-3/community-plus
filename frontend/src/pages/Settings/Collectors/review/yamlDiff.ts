export interface YamlDiffLine {
	sign: '' | '+' | '−';
	text: string;
	beforeLine?: number;
	afterLine?: number;
}

/** Line-by-line LCS diff for collector YAML versions. */
export function diffYamlLines(before: string, after: string): YamlDiffLine[] {
	const oldLines = before ? before.replace(/\r\n/g, '\n').split('\n') : [];
	const newLines = after ? after.replace(/\r\n/g, '\n').split('\n') : [];

	const m = oldLines.length;
	const n = newLines.length;
	const dp: number[][] = Array.from({ length: m + 1 }, () =>
		new Array<number>(n + 1).fill(0),
	);

	for (let i = m - 1; i >= 0; i -= 1) {
		for (let j = n - 1; j >= 0; j -= 1) {
			dp[i][j] =
				oldLines[i] === newLines[j]
					? dp[i + 1][j + 1] + 1
					: Math.max(dp[i + 1][j], dp[i][j + 1]);
		}
	}

	const lines: YamlDiffLine[] = [];
	let i = 0;
	let j = 0;
	while (i < m || j < n) {
		if (i < m && j < n && oldLines[i] === newLines[j]) {
			lines.push({
				sign: '',
				text: newLines[j],
				beforeLine: i + 1,
				afterLine: j + 1,
			});
			i += 1;
			j += 1;
		} else if (i < m && (j === n || dp[i + 1][j] >= dp[i][j + 1])) {
			lines.push({ sign: '−', text: oldLines[i], beforeLine: i + 1 });
			i += 1;
		} else {
			lines.push({ sign: '+', text: newLines[j], afterLine: j + 1 });
			j += 1;
		}
	}

	return lines;
}

export function countYamlDiffChanges(lines: YamlDiffLine[]): {
	added: number;
	removed: number;
} {
	let added = 0;
	let removed = 0;
	lines.forEach(({ sign }) => {
		if (sign === '+') {
			added += 1;
		} else if (sign === '−') {
			removed += 1;
		}
	});
	return { added, removed };
}
