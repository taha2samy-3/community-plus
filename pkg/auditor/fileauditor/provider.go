package fileauditor

import (
	"context"
	"os"
	"path/filepath"
	"sync"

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
	path           string
	serviceVersion string
	server         *auditorserver.Server

	mu   sync.Mutex
	file *os.File
}

// NewFactory returns a provider factory that appends OTLP JSON audit batches to a local file.
func NewFactory() factory.ProviderFactory[auditor.Auditor, auditor.Config] {
	return factory.NewProviderFactory(factory.MustNewName("file"), New)
}

// New constructs a file-backed auditor writing one OTLP JSON batch per line.
func New(_ context.Context, providerSettings factory.ProviderSettings, config auditor.Config) (auditor.Auditor, error) {
	if config.File.Path == "" {
		return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "auditor::file::path must be set")
	}

	if err := os.MkdirAll(filepath.Dir(config.File.Path), 0o750); err != nil {
		return nil, errors.WrapInternalf(err, auditor.ErrCodeAuditExportFailed, "failed to create audit log directory")
	}

	file, err := os.OpenFile(config.File.Path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return nil, errors.WrapInternalf(err, auditor.ErrCodeAuditExportFailed, "failed to open audit log file")
	}

	scoped := factory.NewScopedProviderSettings(providerSettings, "github.com/SigNoz/signoz/pkg/auditor/fileauditor")
	p := &provider{
		path:           config.File.Path,
		serviceVersion: version.Info.Version(),
		file:           file,
	}

	server, err := auditorserver.New(scoped, auditorserver.Config{
		BufferSize:    config.BufferSize,
		BatchSize:     config.BatchSize,
		FlushInterval: config.FlushInterval,
	}, p.export)
	if err != nil {
		_ = file.Close()
		return nil, err
	}
	p.server = server
	return p, nil
}

func (p *provider) Start(ctx context.Context) error {
	return p.server.Start(ctx)
}

func (p *provider) Stop(ctx context.Context) error {
	stopErr := p.server.Stop(ctx)
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.file != nil {
		closeErr := p.file.Close()
		p.file = nil
		if stopErr == nil {
			return closeErr
		}
	}
	return stopErr
}

func (p *provider) Healthy() <-chan struct{} {
	return p.server.Healthy()
}

func (p *provider) Audit(ctx context.Context, event audittypes.AuditEvent) {
	p.server.Add(ctx, event)
}

func (p *provider) export(_ context.Context, events []audittypes.AuditEvent) error {
	if len(events) == 0 {
		return nil
	}

	logs := audittypes.NewPLogsFromAuditEvents(events, serviceName, p.serviceVersion, auditScopeName)
	var marshaler plog.JSONMarshaler
	line, err := marshaler.MarshalLogs(logs)
	if err != nil {
		return errors.WrapInternalf(err, auditor.ErrCodeAuditExportFailed, "failed to marshal OTLP JSON audit batch")
	}
	line = append(line, '\n')

	p.mu.Lock()
	defer p.mu.Unlock()
	if p.file == nil {
		return errors.NewInternalf(auditor.ErrCodeAuditExportFailed, "audit log file is closed")
	}
	if _, err := p.file.Write(line); err != nil {
		return errors.WrapInternalf(err, auditor.ErrCodeAuditExportFailed, "failed to write audit records")
	}
	return nil
}
