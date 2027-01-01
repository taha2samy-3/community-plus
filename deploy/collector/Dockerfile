# The unmodified OpenTelemetry supervisor and collector in one image, for the install commands.
ARG VERSION=0.167.0
FROM otel/opentelemetry-collector-contrib:${VERSION} AS collector

FROM otel/opentelemetry-collector-opampsupervisor:${VERSION}
COPY --from=collector /otelcol-contrib /usr/local/bin/otelcol-contrib
COPY --chmod=755 collector start /usr/local/bin/
COPY supervisor.yaml /etc/signoz-collector/supervisor.yaml
USER root
RUN apk add --no-cache curl \
  && mkdir -p /var/lib/otelcol/supervisor /etc/signoz-secrets \
  && chown -R 10001:10001 /var/lib/otelcol /etc/signoz-secrets
USER 10001:10001
ENTRYPOINT ["/usr/local/bin/start"]
