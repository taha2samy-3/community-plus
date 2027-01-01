package otlphttpauditor

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/SigNoz/signoz/pkg/auditor"
	"github.com/SigNoz/signoz/pkg/auditor/auditorserver"
	"github.com/SigNoz/signoz/pkg/errors"
	"github.com/SigNoz/signoz/pkg/factory"
	"github.com/SigNoz/signoz/pkg/types/audittypes"
	"github.com/SigNoz/signoz/pkg/version"
	"go.opentelemetry.io/collector/pdata/plog"
)

const (
	serviceName    = "signoz"
	auditScopeName = "signoz.audit"
)

type provider struct {
	endpoint       string
	headers        map[string]string
	retry          auditor.RetryConfig
	client         *http.Client
	serviceVersion string
	server         *auditorserver.Server
}

// NewFactory returns a provider factory that exports audit logs over OTLP/HTTP protobuf.
func NewFactory() factory.ProviderFactory[auditor.Auditor, auditor.Config] {
	return factory.NewProviderFactory(factory.MustNewName("otlphttp"), New)
}

// New constructs an OTLP/HTTP auditor compatible with standard OTel collectors and SIEMs.
func New(_ context.Context, providerSettings factory.ProviderSettings, config auditor.Config) (auditor.Auditor, error) {
	if config.OTLPHTTP.Endpoint == nil {
		return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "auditor::otlphttp::endpoint must be set")
	}

	endpoint := buildEndpoint(config.OTLPHTTP.Endpoint, config.OTLPHTTP.Insecure)
	timeout := config.OTLPHTTP.Timeout
	if timeout <= 0 {
		timeout = 10 * time.Second
	}

	headers := make(map[string]string, len(config.OTLPHTTP.Headers))
	for k, v := range config.OTLPHTTP.Headers {
		headers[k] = v
	}

	scoped := factory.NewScopedProviderSettings(providerSettings, "github.com/SigNoz/signoz/pkg/auditor/otlphttpauditor")
	p := &provider{
		endpoint:       endpoint,
		headers:        headers,
		retry:          config.OTLPHTTP.Retry,
		client:         &http.Client{Timeout: timeout},
		serviceVersion: version.Info.Version(),
	}

	server, err := auditorserver.New(scoped, auditorserver.Config{
		BufferSize:    config.BufferSize,
		BatchSize:     config.BatchSize,
		FlushInterval: config.FlushInterval,
	}, p.export)
	if err != nil {
		return nil, err
	}
	p.server = server
	return p, nil
}

func (p *provider) Start(ctx context.Context) error {
	return p.server.Start(ctx)
}

func (p *provider) Stop(ctx context.Context) error {
	return p.server.Stop(ctx)
}

func (p *provider) Healthy() <-chan struct{} {
	return p.server.Healthy()
}

func (p *provider) Audit(ctx context.Context, event audittypes.AuditEvent) {
	p.server.Add(ctx, event)
}

func (p *provider) export(ctx context.Context, events []audittypes.AuditEvent) error {
	if len(events) == 0 {
		return nil
	}

	logs := audittypes.NewPLogsFromAuditEvents(events, serviceName, p.serviceVersion, auditScopeName)
	var marshaler plog.ProtoMarshaler
	payload, err := marshaler.MarshalLogs(logs)
	if err != nil {
		return errors.WrapInternalf(err, auditor.ErrCodeAuditExportFailed, "failed to marshal OTLP audit logs")
	}

	start := time.Now()
	backoff := p.retry.InitialInterval
	if backoff <= 0 {
		backoff = time.Second
	}
	maxInterval := p.retry.MaxInterval
	if maxInterval <= 0 {
		maxInterval = 30 * time.Second
	}

	for {
		retryable, err := p.sendOnce(ctx, payload)
		if err == nil {
			return nil
		}
		if !retryable || !p.retry.Enabled {
			return err
		}
		if p.retry.MaxElapsedTime > 0 && time.Since(start) >= p.retry.MaxElapsedTime {
			return err
		}

		timer := time.NewTimer(backoff)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}

		backoff *= 2
		if backoff > maxInterval {
			backoff = maxInterval
		}
	}
}

func (p *provider) sendOnce(ctx context.Context, payload []byte) (bool, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.endpoint, bytes.NewReader(payload))
	if err != nil {
		return false, errors.WrapInternalf(err, auditor.ErrCodeAuditExportFailed, "failed to build OTLP request")
	}
	req.Header.Set("Content-Type", "application/x-protobuf")
	for k, v := range p.headers {
		req.Header.Set(k, v)
	}

	resp, err := p.client.Do(req)
	if err != nil {
		return true, errors.WrapInternalf(err, auditor.ErrCodeAuditExportFailed, "failed to send OTLP audit batch")
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return false, nil
	}
	retryable := resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500
	return retryable, errors.NewInternalf(auditor.ErrCodeAuditExportFailed, "OTLP audit endpoint returned status %d", resp.StatusCode)
}

func buildEndpoint(u *url.URL, insecure bool) string {
	cloned := *u
	if cloned.Scheme == "" {
		if insecure {
			cloned.Scheme = "http"
		} else {
			cloned.Scheme = "https"
		}
	} else if insecure && cloned.Scheme == "https" {
		cloned.Scheme = "http"
	}
	if cloned.Path == "" || cloned.Path == "/" {
		cloned.Path = "/v1/logs"
	}
	return cloned.String()
}
