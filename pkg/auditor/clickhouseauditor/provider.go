package clickhouseauditor

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"log/slog"
	"sync"
	"time"

	"github.com/SigNoz/signoz/pkg/auditor"
	"github.com/SigNoz/signoz/pkg/auditor/auditorserver"
	"github.com/SigNoz/signoz/pkg/errors"
	"github.com/SigNoz/signoz/pkg/factory"
	"github.com/SigNoz/signoz/pkg/querybuilder"
	"github.com/SigNoz/signoz/pkg/telemetryschema/audittelemetryschema"
	"github.com/SigNoz/signoz/pkg/telemetrystore"
	"github.com/SigNoz/signoz/pkg/types/audittypes"
	"github.com/SigNoz/signoz/pkg/valuer"
	"github.com/SigNoz/signoz/pkg/version"
	"go.opentelemetry.io/collector/pdata/pcommon"
	"go.opentelemetry.io/collector/pdata/plog"
	semconv "go.opentelemetry.io/otel/semconv/v1.26.0"
)

const (
	serviceName          = "signoz"
	auditScopeName       = "signoz.audit"
	maxSeenResourceCache = 4096
)

const (
	insertAuditLogsSQL = "INSERT INTO " +
		audittelemetryschema.DBName + "." + audittelemetryschema.AuditLogsTableName +
		" (ts_bucket_start, resource_fingerprint, timestamp, observed_timestamp, id, trace_id, span_id, trace_flags, severity_text, severity_number, body, scope, attributes, resource, event_name)"

	insertAuditResourceSQL = "INSERT INTO " +
		audittelemetryschema.DBName + "." + audittelemetryschema.LogsResourceTableName +
		" (labels, fingerprint, seen_at_ts_bucket_start)"
)

type provider struct {
	settings       factory.ScopedProviderSettings
	config         auditor.Config
	telemetryStore telemetrystore.TelemetryStore
	serviceVersion string
	server         *auditorserver.Server

	seenMu        sync.Mutex
	seenResources map[resourceBucketKey]struct{}
}

type resourceBucketKey struct {
	fingerprint string
	bucketStart uint64
}

type resourceRow struct {
	labels      string
	fingerprint string
	bucketStart uint64
}

type logRow struct {
	tsBucketStart     uint64
	resourceFP        string
	timestamp         uint64
	observedTimestamp uint64
	id                string
	traceID           string
	spanID            string
	traceFlags        uint32
	severityText      string
	severityNumber    uint8
	bodyJSON          string
	scopeJSON         string
	attributesJSON    string
	resourceJSON      string
	eventName         string
}

// NewFactory returns a provider factory that exports audit events directly to ClickHouse.
func NewFactory(telemetryStore telemetrystore.TelemetryStore) factory.ProviderFactory[auditor.Auditor, auditor.Config] {
	return factory.NewProviderFactory(
		factory.MustNewName("clickhouse"),
		func(ctx context.Context, settings factory.ProviderSettings, config auditor.Config) (auditor.Auditor, error) {
			return New(ctx, settings, config, telemetryStore)
		},
	)
}

// New constructs a ClickHouse-backed auditor using auditorserver for asynchronous batching.
func New(_ context.Context, providerSettings factory.ProviderSettings, config auditor.Config, telemetryStore telemetrystore.TelemetryStore) (auditor.Auditor, error) {
	if telemetryStore == nil {
		return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "clickhouse auditor requires a telemetry store")
	}

	scoped := factory.NewScopedProviderSettings(providerSettings, "github.com/SigNoz/signoz/pkg/auditor/clickhouseauditor")
	p := &provider{
		settings:       scoped,
		config:         config,
		telemetryStore: telemetryStore,
		serviceVersion: version.Info.Version(),
		seenResources:  make(map[resourceBucketKey]struct{}),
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
	if p.config.ClickHouse.RetentionDays > 0 {
		p.applyRetentionTTL(ctx, p.config.ClickHouse.RetentionDays)
	}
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

func (p *provider) applyRetentionTTL(ctx context.Context, days int) {
	clusterClause := ""
	if cluster := p.telemetryStore.Cluster(); cluster != "" {
		clusterClause = fmt.Sprintf(" ON CLUSTER `%s`", cluster)
	}

	logsSQL := fmt.Sprintf(
		"ALTER TABLE %s.%s%s MODIFY TTL toDateTime(timestamp / 1000000000) + INTERVAL %d DAY DELETE SETTINGS materialize_ttl_after_modify=0",
		audittelemetryschema.DBName,
		audittelemetryschema.AuditLogsLocalTableName,
		clusterClause,
		days,
	)
	if err := p.telemetryStore.ClickhouseDB().Exec(ctx, logsSQL); err != nil {
		p.settings.Logger().WarnContext(ctx, "failed to apply audit logs TTL", errors.Attr(err), slog.Int("retention_days", days))
	}

	resourceSQL := fmt.Sprintf(
		"ALTER TABLE %s.logs_resource%s MODIFY TTL toDateTime(seen_at_ts_bucket_start) + toIntervalSecond(%d) + INTERVAL %d DAY DELETE SETTINGS materialize_ttl_after_modify=0",
		audittelemetryschema.DBName,
		clusterClause,
		querybuilder.BucketAdjustment,
		days,
	)
	if err := p.telemetryStore.ClickhouseDB().Exec(ctx, resourceSQL); err != nil {
		p.settings.Logger().WarnContext(ctx, "failed to apply audit resource TTL", errors.Attr(err), slog.Int("retention_days", days))
	}
}

func (p *provider) export(ctx context.Context, events []audittypes.AuditEvent) error {
	if len(events) == 0 {
		return nil
	}

	logRows := make([]logRow, 0, len(events))
	newResources := make([]resourceRow, 0, len(events))
	batchSeen := make(map[resourceBucketKey]struct{}, len(events))

	scopeJSON, err := marshalJSON(map[string]any{
		"name":       auditScopeName,
		"version":    p.serviceVersion,
		"attributes": map[string]any{},
	})
	if err != nil {
		return errors.WrapInternalf(err, auditor.ErrCodeAuditExportFailed, "failed to marshal audit scope")
	}

	for _, event := range events {
		row, res, err := p.encodeEvent(event, scopeJSON)
		if err != nil {
			return err
		}
		logRows = append(logRows, row)

		key := resourceBucketKey{fingerprint: res.fingerprint, bucketStart: res.bucketStart}
		if _, inBatch := batchSeen[key]; inBatch {
			continue
		}
		if !p.isResourceSeen(key) {
			batchSeen[key] = struct{}{}
			newResources = append(newResources, res)
		}
	}

	if len(newResources) > 0 {
		if err := p.writeResources(ctx, newResources); err != nil {
			return err
		}
		p.markResourcesSeen(newResources)
	}

	return p.writeLogs(ctx, logRows)
}

func (p *provider) encodeEvent(event audittypes.AuditEvent, scopeJSON string) (logRow, resourceRow, error) {
	ts := event.Timestamp
	if ts.IsZero() {
		ts = time.Now().UTC()
	}
	tsNs := uint64(ts.UnixNano())
	tsSec := uint64(ts.Unix())
	bucketStart := tsSec - (tsSec % querybuilder.BucketAdjustment)

	resAttrs := pcommon.NewMap()
	resAttrs.PutStr(string(semconv.ServiceNameKey), serviceName)
	if p.serviceVersion != "" {
		resAttrs.PutStr(string(semconv.ServiceVersionKey), p.serviceVersion)
	}
	if event.ResourceAttributes.Resource != nil {
		event.ResourceAttributes.Put(event.PrincipalAttributes.PrincipalOrgID, resAttrs)
	}
	resMap := resAttrs.AsRaw()

	labelsJSON, err := marshalJSON(resMap)
	if err != nil {
		return logRow{}, resourceRow{}, errors.WrapInternalf(err, auditor.ErrCodeAuditExportFailed, "failed to marshal audit resource labels")
	}
	fp := fingerprint(labelsJSON)

	resourceJSON, err := marshalJSON(map[string]any{
		"attributes": resMap,
	})
	if err != nil {
		return logRow{}, resourceRow{}, errors.WrapInternalf(err, auditor.ErrCodeAuditExportFailed, "failed to marshal audit resource")
	}

	bodyJSON, err := marshalJSON(map[string]any{
		"message": event.Body,
	})
	if err != nil {
		return logRow{}, resourceRow{}, errors.WrapInternalf(err, auditor.ErrCodeAuditExportFailed, "failed to marshal audit body")
	}

	lr := plog.NewLogRecord()
	event.ToLogRecord(lr)
	attrsJSON, err := marshalJSON(lr.Attributes().AsRaw())
	if err != nil {
		return logRow{}, resourceRow{}, errors.WrapInternalf(err, auditor.ErrCodeAuditExportFailed, "failed to marshal audit attributes")
	}

	severityText := lr.SeverityText()
	severityNum := uint8(lr.SeverityNumber())
	if severityText == "" {
		severityText = audittypes.OutcomeSuccess.SeverityText()
		severityNum = uint8(audittypes.OutcomeSuccess.Severity())
	}

	traceID := ""
	if event.TraceID.IsValid() {
		traceID = event.TraceID.String()
	}
	spanID := ""
	if event.SpanID.IsValid() {
		spanID = event.SpanID.String()
	}

	return logRow{
		tsBucketStart:     bucketStart,
		resourceFP:        fp,
		timestamp:         tsNs,
		observedTimestamp: tsNs,
		id:                valuer.GenerateUUID().StringValue(),
		traceID:           traceID,
		spanID:            spanID,
		traceFlags:        0,
		severityText:      severityText,
		severityNumber:    severityNum,
		bodyJSON:          bodyJSON,
		scopeJSON:         scopeJSON,
		attributesJSON:    attrsJSON,
		resourceJSON:      resourceJSON,
		eventName:         event.EventName.String(),
	}, resourceRow{
		labels:      labelsJSON,
		fingerprint: fp,
		bucketStart: bucketStart,
	}, nil
}

func (p *provider) writeResources(ctx context.Context, resources []resourceRow) error {
	batch, err := p.telemetryStore.ClickhouseDB().PrepareBatch(ctx, insertAuditResourceSQL)
	if err != nil {
		return errors.WrapInternalf(err, auditor.ErrCodeAuditExportFailed, "failed to prepare audit resource batch")
	}
	defer batch.Abort() //nolint:errcheck

	useUint64Bucket := false
	if cols := batch.Columns(); len(cols) > 2 && string(cols[2].Type()) == "UInt64" {
		useUint64Bucket = true
	}

	for _, res := range resources {
		var bucketVal any = int64(res.bucketStart)
		if useUint64Bucket {
			bucketVal = res.bucketStart
		}
		if err := batch.Append(res.labels, res.fingerprint, bucketVal); err != nil {
			return errors.WrapInternalf(err, auditor.ErrCodeAuditExportFailed, "failed to append audit resource row")
		}
	}

	if err := batch.Send(); err != nil {
		return errors.WrapInternalf(err, auditor.ErrCodeAuditExportFailed, "failed to send audit resource batch")
	}
	return nil
}

func (p *provider) writeLogs(ctx context.Context, rows []logRow) error {
	batch, err := p.telemetryStore.ClickhouseDB().PrepareBatch(ctx, insertAuditLogsSQL)
	if err != nil {
		return errors.WrapInternalf(err, auditor.ErrCodeAuditExportFailed, "failed to prepare audit logs batch")
	}
	defer batch.Abort() //nolint:errcheck

	for _, row := range rows {
		if err := batch.Append(
			row.tsBucketStart,
			row.resourceFP,
			row.timestamp,
			row.observedTimestamp,
			row.id,
			row.traceID,
			row.spanID,
			row.traceFlags,
			row.severityText,
			row.severityNumber,
			row.bodyJSON,
			row.scopeJSON,
			row.attributesJSON,
			row.resourceJSON,
			row.eventName,
		); err != nil {
			return errors.WrapInternalf(err, auditor.ErrCodeAuditExportFailed, "failed to append audit log row")
		}
	}

	if err := batch.Send(); err != nil {
		return errors.WrapInternalf(err, auditor.ErrCodeAuditExportFailed, "failed to send audit logs batch")
	}
	return nil
}

func (p *provider) isResourceSeen(key resourceBucketKey) bool {
	p.seenMu.Lock()
	defer p.seenMu.Unlock()
	_, ok := p.seenResources[key]
	return ok
}

func (p *provider) markResourcesSeen(resources []resourceRow) {
	p.seenMu.Lock()
	defer p.seenMu.Unlock()
	if len(p.seenResources)+len(resources) > maxSeenResourceCache {
		clear(p.seenResources)
	}
	for _, res := range resources {
		p.seenResources[resourceBucketKey{fingerprint: res.fingerprint, bucketStart: res.bucketStart}] = struct{}{}
	}
}

func marshalJSON(v any) (string, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

func fingerprint(labelsJSON string) string {
	h := fnv.New64a()
	_, _ = h.Write([]byte(labelsJSON))
	return hex.EncodeToString(h.Sum(nil))
}
