import { buildInstallCommand } from '../installCommand';

describe('buildInstallCommand', () => {
	const command = buildInstallCommand({
		clusterName: 'Prod EU!',
		signozUrl: 'https://signoz.example.com/base/',
		token: 'sgz_col_tok',
	});

	it('connects over WebSocket under the base path', () => {
		expect(command).toContain('SIGNOZ_URL=https://signoz.example.com/base\n');
		expect(command).toContain(
			'SIGNOZ_OPAMP_URL=wss://signoz.example.com/base/api/v1/collectors/opamp\n',
		);
	});

	it('makes a valid project name and keeps the token in one file', () => {
		expect(command).toContain('name: signoz-collector-prod-eu\n');
		expect(command.split('sgz_col_tok')).toHaveLength(2);
	});

	it('fetches the secrets before every start of the collector', () => {
		expect(command).toContain('executable: /usr/local/bin/collector\n');
		expect(command).toMatch(/secrets\?format=tar[^]*exec otelcol-contrib/);
	});
});
