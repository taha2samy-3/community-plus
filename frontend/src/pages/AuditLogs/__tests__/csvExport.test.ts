import { buildAuditLogsCsv, escapeCsvCell } from '../csvExport';
import { AuditLog, AuditOutcome, AuditPrincipalType } from '../types';

describe('AuditLogs CSV export', () => {
	it('neutralizes spreadsheet formula injection prefixes and escapes quotes', () => {
		expect(escapeCsvCell('=CMD|"/c calc"!A0')).toBe('"\'=CMD|""/c calc""!A0"');
		expect(escapeCsvCell('+1+1')).toBe('"\'+1+1"');
		expect(escapeCsvCell('-100')).toBe('"\'-100"');
		expect(escapeCsvCell('@SUM(A1:A2)')).toBe('"\'@SUM(A1:A2)"');
		expect(escapeCsvCell('\tfoo')).toBe('"\'\tfoo"');
		expect(escapeCsvCell('\rbar')).toBe('"\'\rbar"');
		expect(escapeCsvCell('normal "text"')).toBe('"normal ""text"""');
	});

	it('builds an RFC 4180 CSV with expected columns and neutralized values', () => {
		const sample: AuditLog = {
			id: 'log-1',
			timestamp: 1700000000000,
			date: '2027-01-01T00:00:00.000Z',
			body: '=HYPERLINK("https://evil.example")',
			event_name: 'audit',
			severity_number: 9,
			severity_text: 'INFO',
			trace_id: '',
			span_id: '',
			trace_flags: 0,
			attributes: {
				'signoz.audit.action_category': 'configuration_change',
				'signoz.audit.outcome': AuditOutcome.SUCCESS,
				'signoz.audit.verb': 'create',
				'signoz.organization.id': 'org-1',
				'signoz.principal.email': 'admin@example.com',
				'signoz.principal.type': AuditPrincipalType.USER,
				'http.response.status_code': 201,
			},
			resource: {
				'service.name': 'signoz',
				'signoz.resource.kind': 'collector_cluster',
				'signoz.resource.id': 'c-1',
			},
			scope: { name: 'audit', version: '1' },
		};

		const csv = buildAuditLogsCsv([sample]);
		const [header, row] = csv.split('\r\n');
		expect(header).toBe(
			'timestamp,outcome,principal,principal_type,action_category,verb,status_code,resource_kind,resource_id,body',
		);
		expect(row).toContain('"admin@example.com"');
		expect(row).toContain('"\'=HYPERLINK(""https://evil.example"")"');
	});
});
