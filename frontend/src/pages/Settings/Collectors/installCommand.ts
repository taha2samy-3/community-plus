const SUPERVISOR_VERSION = '0.167.0';

interface InstallCommandArgs {
	clusterName: string;
	signozUrl: string;
	token: string;
}

/**
 * A Docker Compose project with the OpenTelemetry supervisor. The supervisor gets
 * the settings from SigNoz, runs the collector with them, and keeps the last good
 * ones on disk. `$$` is an escaped dollar for Compose.
 */
export function buildInstallCommand({
	clusterName,
	signozUrl,
	token,
}: InstallCommandArgs): string {
	const url = signozUrl.trim().replace(/\/+$/, '');
	const slug =
		clusterName
			.toLowerCase()
			.replace(/[^a-z0-9]+/g, '-')
			.replace(/^-+|-+$/g, '') || 'cluster';
	const project = `signoz-collector-${slug}`;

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
        USER 10001:10001
    restart: unless-stopped
    env_file: .env
    entrypoint: [/bin/sh, -c]
    command:
      - |
        fetch_secrets() {
          wget -qO /tmp/secrets.tar --header "Authorization: Bearer $$SIGNOZ_CLUSTER_TOKEN" \\
            "$$SIGNOZ_URL/api/v1/collectors/opamp/secrets?format=tar" &&
            tar -xf /tmp/secrets.tar -C /etc/signoz-secrets
          rm -f /tmp/secrets.tar
        }
        fetch_secrets
        while sleep 30; do fetch_secrets; done &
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
        executable: /usr/local/bin/otelcol-contrib
        automatic_config_rollback: true
      storage:
        directory: /var/lib/otelcol/supervisor
EOF
docker compose up -d --build`;
}
