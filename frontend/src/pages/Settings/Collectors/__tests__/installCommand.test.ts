import { buildInstallCommand } from '../installCommand';

const args = {
	clusterId: '019a0000-0000-7000-8000-0000deadbeef',
	signozUrl: 'https://signoz.example.com/base/',
	token: 'sgz_col_tok',
	otlpAccess: 'machine' as const,
	grpcPort: 4317,
	httpPort: 14318,
};

describe('buildInstallCommand', () => {
	const command = buildInstallCommand(args);

	it('connects over WebSocket under the base path', () => {
		expect(command).toContain('SIGNOZ_URL=https://signoz.example.com/base\n');
		expect(command).toContain(
			'SIGNOZ_OPAMP_URL=wss://signoz.example.com/base/api/v1/collectors/opamp\n',
		);
	});

	it('names the project after the cluster ID and keeps the token in one file', () => {
		expect(command).toContain('name: signoz-collector-deadbeef\n');
		expect(command.split('sgz_col_tok')).toHaveLength(2);
	});

	it('opens the ports only as far as asked', () => {
		expect(command).toContain('- "127.0.0.1:4317:4317"\n');
		expect(command).toContain('- "127.0.0.1:14318:4318"\n');
		expect(buildInstallCommand({ ...args, otlpAccess: 'network' })).toContain(
			'- "14318:4318"\n',
		);
		expect(
			buildInstallCommand({ ...args, otlpAccess: 'containers' }),
		).not.toContain('ports:');
	});

	it('fetches the secrets before every start of the collector', () => {
		expect(command).toContain('executable: /usr/local/bin/collector\n');
		expect(command).toMatch(/secrets\?format=tar[^]*exec otelcol-contrib/);
	});
});
