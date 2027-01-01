const SUPERVISOR_VERSION = '0.167.0';

/** Who can send OTLP data to the collector: this machine, other machines too, or only containers. */
export type OtlpAccess = 'machine' | 'network' | 'containers';

interface InstallCommandArgs {
	clusterId: string;
	signozUrl: string;
	token: string;
	otlpAccess: OtlpAccess;
	grpcPort: number;
	httpPort: number;
}

/** The end of the ID is random. The start is a time, which clusters can share. */
export function getProjectName(clusterId: string): string {
	return `signoz-collector-${clusterId.slice(-8)}`;
}

/**
 * A Docker Compose project with the OpenTelemetry supervisor. The supervisor gets
 * the settings from SigNoz, runs the collector with them, and keeps the last good
 * ones on disk. Secrets are fetched before every start, because new settings may
 * need them. `$$` is an escaped dollar for Compose.
 */
export function buildInstallCommand({
	clusterId,
	signozUrl,
	token,
	otlpAccess,
	grpcPort,
	httpPort,
}: InstallCommandArgs): string {
	const url = signozUrl.trim().replace(/\/+$/, '');
	const project = getProjectName(clusterId);
	const host = otlpAccess === 'machine' ? '127.0.0.1:' : '';
	const ports =
		otlpAccess === 'containers'
			? ''
			: `
    ports:
      - "${host}${grpcPort}:4317"
      - "${host}${httpPort}:4318"`;

	return `mkdir -p ${project} && cd ${project}
cat > .env <<'EOF'
SIGNOZ_URL=${url}
SIGNOZ_OPAMP_URL=${url.replace(/^http/, 'ws')}/api/v1/collectors/opamp
SIGNOZ_CLUSTER_TOKEN=${token}
EOF
chmod 600 .env
cat > compose.yaml <<'EOF'
name: ${project}
services:
  collector:
    build:
      context: .
      dockerfile_inline: |
        FROM otel/opentelemetry-collector-opampsupervisor:${SUPERVISOR_VERSION}
        COPY --from=otel/opentelemetry-collector-contrib:${SUPERVISOR_VERSION} /otelcol-contrib /usr/local/bin/otelcol-contrib
        USER root
        RUN mkdir -p /var/lib/otelcol/supervisor && chown -R 10001:10001 /var/lib/otelcol
        COPY --chmod=755 <<'SCRIPT' /usr/local/bin/collector
        #!/bin/sh
        wget -qO- --header "Authorization: Bearer $$SIGNOZ_CLUSTER_TOKEN" \\
          "$$SIGNOZ_URL/api/v1/collectors/opamp/secrets?format=tar" | tar -xf - -C /etc/signoz-secrets
        [ "$$1" = refresh-secrets ] || exec otelcol-contrib "$$@"
        SCRIPT
        USER 10001:10001
    restart: unless-stopped
    env_file: .env
    extra_hosts: ["host.docker.internal:host-gateway"]${ports}
    entrypoint: [/bin/sh, -c]
    command:
      - |
        while sleep 30; do collector refresh-secrets; done &
        exec opampsupervisor --config /etc/supervisor.yaml
    tmpfs:
      - /etc/signoz-secrets:uid=10001,gid=10001,mode=0700
      - /tmp:mode=1777
    volumes:
      - state:/var/lib/otelcol/supervisor
    configs:
      - source: supervisor
        target: /etc/supervisor.yaml
volumes:
  state:
configs:
  supervisor:
    content: |
      server:
        endpoint: $\${env:SIGNOZ_OPAMP_URL}
        headers:
          Authorization: Bearer $\${env:SIGNOZ_CLUSTER_TOKEN}
      capabilities:
        accepts_remote_config: true
        reports_effective_config: true
        reports_health: true
      agent:
        executable: /usr/local/bin/collector
        automatic_config_rollback: true
        config_apply_timeout: 30s
        collector_crash_log_snippet_kib: 1
      storage:
        directory: /var/lib/otelcol/supervisor
EOF
docker compose up -d --build`;
}
