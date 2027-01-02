import type { AuditLog } from '../types';

const FORMULA_PREFIX = /^[=+\-@\t\r]/;

/** Neutralizes spreadsheet formula injection and escapes RFC 4180 CSV cells. */
export function escapeCsvCell(value: unknown): string {
	const raw =
		value === null || value === undefined
			? ''
			: typeof value === 'object'
				? JSON.stringify(value)
				: String(value);
	const safe = FORMULA_PREFIX.test(raw) ? `'${raw}` : raw;
	return `"${safe.replace(/"/g, '""')}"`;
}

const AUDIT_CSV_HEADERS = [
	'timestamp',
	'outcome',
	'principal',
	'principal_type',
	'action_category',
	'verb',
	'status_code',
	'resource_kind',
	'resource_id',
	'body',
] as const;

function readBodyText(body: AuditLog['body']): string {
	if (typeof body === 'string') {
		return body;
	}
	if (body && typeof body === 'object' && 'message' in body) {
		return String(body.message ?? '');
	}
	return JSON.stringify(body ?? '');
}

export function buildAuditLogsCsv(logs: AuditLog[]): string {
	const lines: string[] = [AUDIT_CSV_HEADERS.join(',')];
	logs.forEach((log) => {
		const attrs = log.attributes;
		const resource = log.resource;
		lines.push(
			[
				log.date || new Date(log.timestamp).toISOString(),
				attrs['signoz.audit.outcome'],
				attrs['signoz.principal.email'],
				attrs['signoz.principal.type'],
				attrs['signoz.audit.action_category'],
				attrs['signoz.audit.verb'],
				attrs['http.response.status_code'],
				resource['signoz.resource.kind'],
				resource['signoz.resource.id'],
				readBodyText(log.body),
			]
				.map(escapeCsvCell)
				.join(','),
		);
	});
	return lines.join('\r\n');
}

export function downloadAuditLogsCsv(logs: AuditLog[]): void {
	const csv = buildAuditLogsCsv(logs);
	const blob = new Blob([csv], { type: 'text/csv;charset=utf-8;' });
	const url = URL.createObjectURL(blob);
	const link = document.createElement('a');
	link.href = url;
	link.download = `signoz-audit-logs-${new Date().toISOString().slice(0, 10)}.csv`;
	document.body.appendChild(link);
	link.click();
	document.body.removeChild(link);
	URL.revokeObjectURL(url);
}
