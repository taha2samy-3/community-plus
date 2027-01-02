package collectorfleettypes

import (
	"net"
	"net/url"
	"path"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/SigNoz/signoz/pkg/errors"
)

const (
	DestinationProtocolHTTP = "otlp_http"
	DestinationProtocolGRPC = "otlp_grpc"

	CompressionGzip = "gzip"
	CompressionZstd = "zstd"
	CompressionNone = "none"

	ExtraDestKindOTLPHTTP = "otlp_http"
	ExtraDestKindOTLPGRPC = "otlp_grpc"
	ExtraDestKindFile     = "file"
	ExtraDestKindKafka    = "kafka"

	MaxExtraDestinations   = 10
	MaxRoutingRules        = 32
	MaxDestinationHeaders  = 16
	MinQueueSizeMB         = 16
	MaxQueueSizeMB         = 16384
	DefaultQueueSizeMB     = 512
	DefaultNumConsumers    = 10
	MaxNumConsumers        = 64
	MinMemoryLimitMiB      = 128
	MaxMemoryLimitMiB      = 65536
	DefaultBatchSize       = 8192
	DefaultBatchMaxSize    = 10000
	MaxBatchSize           = 100000
	MaxBatchMaxSize        = 200000
	DefaultBatchTimeout    = "5s"
	MinBatchTimeout        = 100 * time.Millisecond
	MaxBatchTimeout        = 60 * time.Second
	MaxRoutingConditionLen = 2048
)

var (
	deliverySlugPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,47}$`)
	headerKeyPattern    = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]{0,127}$`)
	kafkaTopicPattern   = regexp.MustCompile(`^[A-Za-z0-9._-]{1,249}$`)

	credentialHeaderNames = map[string]struct{}{
		"authorization":        {},
		"proxy-authorization":  {},
		"x-api-key":            {},
		"api-key":              {},
		"apikey":               {},
		"signoz-ingestion-key": {},
		"signoz-access-token":  {},
		"x-auth-token":         {},
		"x-access-token":       {},
		"cookie":               {},
		"set-cookie":           {},
		"x-amz-security-token": {},
		"x-vault-token":        {},
	}
)

// DestinationConfig tunes how a cluster exports telemetry to its primary SigNoz endpoint,
// including protocol, compression, TLS, pause toggle, persistent queue, memory limiter, and batching.
type DestinationConfig struct {
	Protocol              string            `json:"protocol,omitempty"`
	Compression           string            `json:"compression,omitempty"`
	Paused                bool              `json:"paused,omitempty"`
	CAFile                string            `json:"caFile,omitempty"`
	CertFile              string            `json:"certFile,omitempty"`
	KeyFile               string            `json:"keyFile,omitempty"`
	TLSInsecure           bool              `json:"tlsInsecure,omitempty"`
	TLSInsecureSkipVerify bool              `json:"tlsInsecureSkipVerify,omitempty"`
	Headers               map[string]string `json:"headers,omitempty"`
	SecretName            string            `json:"secretName,omitempty"`
	SecretHeader          string            `json:"secretHeader,omitempty"`
	SecretPrefix          string            `json:"secretPrefix,omitempty"`
	QueueEnabled          *bool             `json:"queueEnabled,omitempty"`
	PersistentQueue       *bool             `json:"persistentQueue,omitempty"`
	QueueSizeMB           int               `json:"queueSizeMb,omitempty"`
	NumConsumers          int               `json:"numConsumers,omitempty"`
	MemoryLimitMiB        int               `json:"memoryLimitMib,omitempty"`
	MemorySpikeMiB        int               `json:"memorySpikeMib,omitempty"`
	BatchSize             int               `json:"batchSize,omitempty"`
	BatchMaxSize          int               `json:"batchMaxSize,omitempty"`
	BatchTimeout          string            `json:"batchTimeout,omitempty"`
}

// ExtraDestination defines an additional export target (OTLP HTTP/gRPC, File archive, or Kafka)
// for fan-out or conditional routing.
type ExtraDestination struct {
	ID                    string            `json:"id"`
	Name                  string            `json:"name"`
	Kind                  string            `json:"kind"`
	Signals               []string          `json:"signals"`
	Paused                bool              `json:"paused,omitempty"`
	Endpoint              string            `json:"endpoint,omitempty"`
	Compression           string            `json:"compression,omitempty"`
	CAFile                string            `json:"caFile,omitempty"`
	CertFile              string            `json:"certFile,omitempty"`
	KeyFile               string            `json:"keyFile,omitempty"`
	TLSInsecure           bool              `json:"tlsInsecure,omitempty"`
	TLSInsecureSkipVerify bool              `json:"tlsInsecureSkipVerify,omitempty"`
	Headers               map[string]string `json:"headers,omitempty"`
	SecretName            string            `json:"secretName,omitempty"`
	SecretHeader          string            `json:"secretHeader,omitempty"`
	SecretPrefix          string            `json:"secretPrefix,omitempty"`
	FilePath              string            `json:"filePath,omitempty"`
	Brokers               []string          `json:"brokers,omitempty"`
	Topic                 string            `json:"topic,omitempty"`
}

// RoutingRule conditionally routes telemetry matching a SigNoz Explorer filter expression
// to one or more extra destinations using the OpenTelemetry routing connector.
type RoutingRule struct {
	ID              string   `json:"id"`
	Name            string   `json:"name"`
	Signal          string   `json:"signal"`
	Condition       string   `json:"condition"`
	DestinationIDs  []string `json:"destinationIds"`
	DropFromPrimary bool     `json:"dropFromPrimary,omitempty"`
}

// ClusterDeliveryPayload updates a cluster's destination tuning, extra destinations, and routing rules.
type ClusterDeliveryPayload struct {
	DestinationConfig DestinationConfig  `json:"destinationConfig"`
	ExtraDestinations []ExtraDestination `json:"extraDestinations"`
	RoutingRules      []RoutingRule      `json:"routingRules"`
}

func boolValue(ptr *bool, fallback bool) bool {
	if ptr == nil {
		return fallback
	}
	return *ptr
}

func normalizeCompression(raw string) (string, error) {
	c := strings.ToLower(strings.TrimSpace(raw))
	switch c {
	case "", CompressionGzip:
		return CompressionGzip, nil
	case CompressionZstd, CompressionNone:
		return c, nil
	default:
		return "", errors.NewInvalidInputf(errors.CodeInvalidInput, "compression must be gzip, zstd, or none")
	}
}

func validateDeliveryHeaders(headers map[string]string) (map[string]string, error) {
	if len(headers) == 0 {
		return nil, nil
	}
	if len(headers) > MaxDestinationHeaders {
		return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "at most %d headers are allowed", MaxDestinationHeaders)
	}
	out := make(map[string]string, len(headers))
	for k, v := range headers {
		key := strings.TrimSpace(k)
		val := strings.TrimSpace(v)
		if !headerKeyPattern.MatchString(key) || containsExpansion(key) {
			return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "invalid header name %q", k)
		}
		if _, forbidden := credentialHeaderNames[strings.ToLower(key)]; forbidden {
			return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "header %q cannot be stored as a static header; use secretName and secretHeader instead", key)
		}
		if val == "" || len(val) > 1024 || containsExpansion(val) || strings.ContainsAny(val, "\r\n") {
			return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "invalid value for header %q", key)
		}
		out[key] = val
	}
	return out, nil
}

func validateDeliveryTLSAndSecret(caFile, certFile, keyFile, secretName, secretHeader, secretPrefix string) (string, string, string, string, string, string, error) {
	caFile = strings.TrimSpace(caFile)
	certFile = strings.TrimSpace(certFile)
	keyFile = strings.TrimSpace(keyFile)
	secretName = strings.TrimSpace(secretName)
	secretHeader = strings.TrimSpace(secretHeader)

	var err error
	if caFile != "" {
		if caFile, err = ValidateSecretPath(caFile); err != nil {
			return "", "", "", "", "", "", err
		}
	}
	if (certFile != "") != (keyFile != "") {
		return "", "", "", "", "", "", errors.NewInvalidInputf(errors.CodeInvalidInput, "certFile and keyFile must both be provided")
	}
	if certFile != "" {
		if certFile, err = ValidateSecretPath(certFile); err != nil {
			return "", "", "", "", "", "", err
		}
		if keyFile, err = ValidateSecretPath(keyFile); err != nil {
			return "", "", "", "", "", "", err
		}
	}
	if containsExpansion(secretName) || containsExpansion(secretHeader) || containsExpansion(secretPrefix) {
		return "", "", "", "", "", "", errors.NewInvalidInputf(errors.CodeInvalidInput, "variable expansion syntax (${...}) is not allowed")
	}
	if secretName != "" {
		if !headerKeyPattern.MatchString(secretHeader) {
			return "", "", "", "", "", "", errors.NewInvalidInputf(errors.CodeInvalidInput, "secretHeader must be a valid HTTP/gRPC header name when secretName is set")
		}
		if len(secretPrefix) > 64 || strings.ContainsAny(secretPrefix, "\r\n") {
			return "", "", "", "", "", "", errors.NewInvalidInputf(errors.CodeInvalidInput, "secretPrefix must be 64 characters or fewer without line breaks")
		}
	} else if secretHeader != "" || secretPrefix != "" {
		return "", "", "", "", "", "", errors.NewInvalidInputf(errors.CodeInvalidInput, "secretName is required when secretHeader or secretPrefix is set")
	}
	return caFile, certFile, keyFile, secretName, secretHeader, secretPrefix, nil
}

func validateOTLPEndpoint(kind, raw string) (string, error) {
	ep := strings.TrimSpace(raw)
	if ep == "" {
		return "", errors.NewInvalidInputf(errors.CodeInvalidInput, "endpoint is required for %s destination", kind)
	}
	if containsExpansion(ep) || strings.ContainsAny(ep, " \t\r\n") {
		return "", errors.NewInvalidInputf(errors.CodeInvalidInput, "endpoint %q is not valid", raw)
	}
	if strings.Contains(ep, "://") {
		parsed, err := url.Parse(ep)
		if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
			return "", errors.NewInvalidInputf(errors.CodeInvalidInput, "endpoint %q must be a valid http:// or https:// URL", raw)
		}
		if parsed.User != nil {
			return "", errors.NewInvalidInputf(errors.CodeInvalidInput, "endpoint must not contain embedded credentials; use a secret header instead")
		}
		return strings.TrimRight(ep, "/"), nil
	}
	if kind == ExtraDestKindOTLPGRPC {
		host, port, err := net.SplitHostPort(ep)
		if err != nil || host == "" || port == "" || strings.Contains(ep, "@") {
			return "", errors.NewInvalidInputf(errors.CodeInvalidInput, "gRPC endpoint %q must be host:port or an http(s):// URL", raw)
		}
		return ep, nil
	}
	return "", errors.NewInvalidInputf(errors.CodeInvalidInput, "endpoint %q must be a valid http:// or https:// URL", raw)
}

func validateFileExporterPath(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", errors.NewInvalidInputf(errors.CodeInvalidInput, "filePath is required for file destination")
	}
	if containsExpansion(trimmed) || strings.ContainsAny(trimmed, "\r\n\t ") {
		return "", errors.NewInvalidInputf(errors.CodeInvalidInput, "filePath %q is not valid", raw)
	}
	if !strings.HasPrefix(trimmed, "/") {
		return "", errors.NewInvalidInputf(errors.CodeInvalidInput, "filePath must be an absolute path under /var/lib/otelcol/ or /tmp/")
	}
	clean := path.Clean(trimmed)
	allowed := strings.HasPrefix(clean, "/var/lib/otelcol/") || strings.HasPrefix(clean, "/tmp/")
	if !allowed || clean == "/var/lib/otelcol" || clean == "/tmp" || strings.HasSuffix(trimmed, "/") {
		return "", errors.NewInvalidInputf(errors.CodeInvalidInput, "filePath must be a file path under /var/lib/otelcol/ or /tmp/")
	}
	return clean, nil
}

// ValidateDestinationConfig normalizes and validates primary destination & collector queue/resource settings.
func ValidateDestinationConfig(raw DestinationConfig) (DestinationConfig, error) {
	out := raw
	proto := strings.ToLower(strings.TrimSpace(raw.Protocol))
	switch proto {
	case "", DestinationProtocolHTTP:
		out.Protocol = DestinationProtocolHTTP
	case DestinationProtocolGRPC:
		out.Protocol = DestinationProtocolGRPC
	default:
		return DestinationConfig{}, errors.NewInvalidInputf(errors.CodeInvalidInput, "protocol must be otlp_http or otlp_grpc")
	}

	var err error
	if out.Compression, err = normalizeCompression(raw.Compression); err != nil {
		return DestinationConfig{}, err
	}
	if out.CAFile, out.CertFile, out.KeyFile, out.SecretName, out.SecretHeader, out.SecretPrefix, err = validateDeliveryTLSAndSecret(
		raw.CAFile, raw.CertFile, raw.KeyFile, raw.SecretName, raw.SecretHeader, raw.SecretPrefix,
	); err != nil {
		return DestinationConfig{}, err
	}
	if out.Headers, err = validateDeliveryHeaders(raw.Headers); err != nil {
		return DestinationConfig{}, err
	}

	if out.QueueSizeMB != 0 && (out.QueueSizeMB < MinQueueSizeMB || out.QueueSizeMB > MaxQueueSizeMB) {
		return DestinationConfig{}, errors.NewInvalidInputf(errors.CodeInvalidInput, "queueSizeMb must be between %d and %d", MinQueueSizeMB, MaxQueueSizeMB)
	}
	if out.NumConsumers != 0 && (out.NumConsumers < 1 || out.NumConsumers > MaxNumConsumers) {
		return DestinationConfig{}, errors.NewInvalidInputf(errors.CodeInvalidInput, "numConsumers must be between 1 and %d", MaxNumConsumers)
	}
	if out.MemoryLimitMiB != 0 {
		if out.MemoryLimitMiB < MinMemoryLimitMiB || out.MemoryLimitMiB > MaxMemoryLimitMiB {
			return DestinationConfig{}, errors.NewInvalidInputf(errors.CodeInvalidInput, "memoryLimitMib must be between %d and %d", MinMemoryLimitMiB, MaxMemoryLimitMiB)
		}
		if out.MemorySpikeMiB != 0 && (out.MemorySpikeMiB < 16 || out.MemorySpikeMiB >= out.MemoryLimitMiB) {
			return DestinationConfig{}, errors.NewInvalidInputf(errors.CodeInvalidInput, "memorySpikeMib must be at least 16 and less than memoryLimitMib")
		}
	} else if out.MemorySpikeMiB != 0 {
		return DestinationConfig{}, errors.NewInvalidInputf(errors.CodeInvalidInput, "memorySpikeMib requires memoryLimitMib to be set")
	}

	effBatch := DefaultBatchSize
	if out.BatchSize != 0 {
		if out.BatchSize < 1 || out.BatchSize > MaxBatchSize {
			return DestinationConfig{}, errors.NewInvalidInputf(errors.CodeInvalidInput, "batchSize must be between 1 and %d", MaxBatchSize)
		}
		effBatch = out.BatchSize
	}
	if out.BatchMaxSize != 0 {
		if out.BatchMaxSize < effBatch || out.BatchMaxSize > MaxBatchMaxSize {
			return DestinationConfig{}, errors.NewInvalidInputf(errors.CodeInvalidInput, "batchMaxSize must be between %d and %d", effBatch, MaxBatchMaxSize)
		}
	}
	out.BatchTimeout = strings.TrimSpace(raw.BatchTimeout)
	if out.BatchTimeout != "" {
		if containsExpansion(out.BatchTimeout) {
			return DestinationConfig{}, errors.NewInvalidInputf(errors.CodeInvalidInput, "variable expansion syntax (${...}) is not allowed")
		}
		dur, err := time.ParseDuration(out.BatchTimeout)
		if err != nil || dur < MinBatchTimeout || dur > MaxBatchTimeout {
			return DestinationConfig{}, errors.NewInvalidInputf(errors.CodeInvalidInput, "batchTimeout must be a duration between 100ms and 60s")
		}
	}
	return out, nil
}

// ValidateExtraDestinations normalizes and validates additional destinations.
func ValidateExtraDestinations(raw []ExtraDestination) ([]ExtraDestination, error) {
	if len(raw) == 0 {
		return []ExtraDestination{}, nil
	}
	if len(raw) > MaxExtraDestinations {
		return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "a cluster can have at most %d extra destinations", MaxExtraDestinations)
	}
	out := make([]ExtraDestination, 0, len(raw))
	seenIDs := map[string]struct{}{}
	seenNames := map[string]struct{}{}
	for _, item := range raw {
		id := strings.ToLower(strings.TrimSpace(item.ID))
		if !deliverySlugPattern.MatchString(id) {
			return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "destination id %q must match %s", item.ID, deliverySlugPattern.String())
		}
		if _, dup := seenIDs[id]; dup {
			return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "duplicate destination id %q", id)
		}
		seenIDs[id] = struct{}{}

		name := strings.TrimSpace(item.Name)
		if name == "" || len(name) > 128 || containsExpansion(name) {
			return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "destination name must have 1 to 128 characters without ${...}")
		}
		lowerName := strings.ToLower(name)
		if _, dup := seenNames[lowerName]; dup {
			return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "duplicate destination name %q", name)
		}
		seenNames[lowerName] = struct{}{}

		signals := make([]string, 0, len(item.Signals))
		for _, s := range item.Signals {
			sig := strings.ToLower(strings.TrimSpace(s))
			if err := ValidatePipelineSignal(sig); err != nil {
				return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "destination %q: %v", name, err)
			}
			if !slices.Contains(signals, sig) {
				signals = append(signals, sig)
			}
		}
		if len(signals) == 0 {
			return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "destination %q must enable at least one signal", name)
		}

		kind := strings.ToLower(strings.TrimSpace(item.Kind))
		clean := ExtraDestination{
			ID:      id,
			Name:    name,
			Kind:    kind,
			Signals: signals,
			Paused:  item.Paused,
		}
		switch kind {
		case ExtraDestKindOTLPHTTP, ExtraDestKindOTLPGRPC:
			ep, err := validateOTLPEndpoint(kind, item.Endpoint)
			if err != nil {
				return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "destination %q: %v", name, err)
			}
			comp, err := normalizeCompression(item.Compression)
			if err != nil {
				return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "destination %q: %v", name, err)
			}
			ca, cert, key, secName, secHeader, secPrefix, err := validateDeliveryTLSAndSecret(
				item.CAFile, item.CertFile, item.KeyFile, item.SecretName, item.SecretHeader, item.SecretPrefix,
			)
			if err != nil {
				return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "destination %q: %v", name, err)
			}
			headers, err := validateDeliveryHeaders(item.Headers)
			if err != nil {
				return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "destination %q: %v", name, err)
			}
			clean.Endpoint = ep
			clean.Compression = comp
			clean.CAFile = ca
			clean.CertFile = cert
			clean.KeyFile = key
			clean.TLSInsecure = item.TLSInsecure
			clean.TLSInsecureSkipVerify = item.TLSInsecureSkipVerify
			clean.Headers = headers
			clean.SecretName = secName
			clean.SecretHeader = secHeader
			clean.SecretPrefix = secPrefix
		case ExtraDestKindFile:
			fp, err := validateFileExporterPath(item.FilePath)
			if err != nil {
				return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "destination %q: %v", name, err)
			}
			clean.FilePath = fp
		case ExtraDestKindKafka:
			if len(item.Brokers) == 0 || len(item.Brokers) > 32 {
				return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "destination %q: provide 1 to 32 Kafka brokers", name)
			}
			brokers := make([]string, 0, len(item.Brokers))
			for _, rawBroker := range item.Brokers {
				b := strings.TrimSpace(rawBroker)
				if b == "" {
					continue
				}
				if containsExpansion(b) || strings.Contains(b, "://") || strings.Contains(b, "@") || strings.ContainsAny(b, " \t\r\n/") {
					return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "destination %q: broker %q must be host:port", name, rawBroker)
				}
				if _, _, err := net.SplitHostPort(b); err != nil {
					return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "destination %q: broker %q must be host:port", name, rawBroker)
				}
				if !slices.Contains(brokers, b) {
					brokers = append(brokers, b)
				}
			}
			if len(brokers) == 0 {
				return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "destination %q: at least one Kafka broker is required", name)
			}
			topic := strings.TrimSpace(item.Topic)
			if !kafkaTopicPattern.MatchString(topic) || containsExpansion(topic) {
				return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "destination %q: topic %q is not valid", name, item.Topic)
			}
			clean.Brokers = brokers
			clean.Topic = topic
		default:
			return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "destination %q: unsupported kind %q (must be otlp_http, otlp_grpc, file, or kafka)", name, item.Kind)
		}
		out = append(out, clean)
	}
	return out, nil
}

// CompileRoutingCondition parses a SigNoz Explorer filter expression into a validated OTTL routing context and condition.
func CompileRoutingCondition(signal, rawCondition string) (contextName, ottlExpr string, err error) {
	if err := ValidatePipelineSignal(signal); err != nil {
		return "", "", err
	}
	cond := strings.TrimSpace(rawCondition)
	if cond == "" {
		return "", "", errors.NewInvalidInputf(errors.CodeInvalidInput, "routing condition is required")
	}
	if len(cond) > MaxRoutingConditionLen {
		return "", "", errors.NewInvalidInputf(errors.CodeInvalidInput, "routing condition must be %d characters or fewer", MaxRoutingConditionLen)
	}
	if containsExpansion(cond) {
		return "", "", errors.NewInvalidInputf(errors.CodeInvalidInput, "variable expansion syntax (${...}) is not allowed")
	}
	filter, err := ParseFilter(signal, cond)
	if err != nil {
		return "", "", err
	}
	if filter == nil {
		return "", "", errors.NewInvalidInputf(errors.CodeInvalidInput, "routing condition is required")
	}
	if signal == PipelineSignalLogs && filter.readsBody() {
		return "", "", errors.NewInvalidInputf(errors.CodeInvalidInput, "routing conditions cannot read nested JSON body fields; match body text or a parsed attribute instead")
	}
	if signal == PipelineSignalTraces {
		for _, f := range filter.fields() {
			if f.Place == placeTop && f.Name == TraceDurationField {
				return "", "", errors.NewInvalidInputf(errors.CodeInvalidInput, "trace_duration_ms is only supported in tail sampling, not routing rules")
			}
		}
	}
	expr := filter.ottl(signal, "")
	if expr == "" {
		return "", "", errors.NewInvalidInputf(errors.CodeInvalidInput, "routing condition could not be compiled to OTTL")
	}
	switch signal {
	case PipelineSignalLogs:
		return "log", expr, nil
	case PipelineSignalTraces:
		return "span", expr, nil
	default:
		return "datapoint", expr, nil
	}
}

// ValidateRoutingRules validates routing rules against the configured extra destinations.
func ValidateRoutingRules(raw []RoutingRule, extras []ExtraDestination) ([]RoutingRule, error) {
	if len(raw) == 0 {
		return []RoutingRule{}, nil
	}
	if len(raw) > MaxRoutingRules {
		return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "a cluster can have at most %d routing rules", MaxRoutingRules)
	}
	destByID := make(map[string]ExtraDestination, len(extras))
	for _, d := range extras {
		destByID[d.ID] = d
	}
	seenIDs := map[string]struct{}{}
	out := make([]RoutingRule, 0, len(raw))
	for _, rule := range raw {
		id := strings.ToLower(strings.TrimSpace(rule.ID))
		if !deliverySlugPattern.MatchString(id) {
			return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "routing rule id %q must match %s", rule.ID, deliverySlugPattern.String())
		}
		if _, dup := seenIDs[id]; dup {
			return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "duplicate routing rule id %q", id)
		}
		seenIDs[id] = struct{}{}

		name := strings.TrimSpace(rule.Name)
		if name == "" || len(name) > 128 || containsExpansion(name) {
			return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "routing rule name must have 1 to 128 characters without ${...}")
		}
		signal := strings.ToLower(strings.TrimSpace(rule.Signal))
		if _, _, err := CompileRoutingCondition(signal, rule.Condition); err != nil {
			return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "routing rule %q: %v", name, err)
		}
		destIDs := make([]string, 0, len(rule.DestinationIDs))
		for _, rawDestID := range rule.DestinationIDs {
			did := strings.ToLower(strings.TrimSpace(rawDestID))
			dest, ok := destByID[did]
			if !ok {
				return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "routing rule %q references unknown destination %q", name, rawDestID)
			}
			if !slices.Contains(dest.Signals, signal) {
				return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "routing rule %q targets destination %q which does not accept %s", name, dest.Name, signal)
			}
			if !slices.Contains(destIDs, did) {
				destIDs = append(destIDs, did)
			}
		}
		if len(destIDs) == 0 {
			return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "routing rule %q must select at least one destination", name)
		}
		out = append(out, RoutingRule{
			ID:              id,
			Name:            name,
			Signal:          signal,
			Condition:       strings.TrimSpace(rule.Condition),
			DestinationIDs:  destIDs,
			DropFromPrimary: rule.DropFromPrimary,
		})
	}
	return out, nil
}

// ValidateClusterDeliveryPayload validates and normalizes the full delivery configuration for a cluster.
func ValidateClusterDeliveryPayload(req ClusterDeliveryPayload) (ClusterDeliveryPayload, error) {
	cfg, err := ValidateDestinationConfig(req.DestinationConfig)
	if err != nil {
		return ClusterDeliveryPayload{}, err
	}
	extras, err := ValidateExtraDestinations(req.ExtraDestinations)
	if err != nil {
		return ClusterDeliveryPayload{}, err
	}
	rules, err := ValidateRoutingRules(req.RoutingRules, extras)
	if err != nil {
		return ClusterDeliveryPayload{}, err
	}
	return ClusterDeliveryPayload{
		DestinationConfig: cfg,
		ExtraDestinations: extras,
		RoutingRules:      rules,
	}, nil
}

// DeliverySecretNames returns all secret names referenced by primary and extra destination configs.
func DeliverySecretNames(cfg *DestinationConfig, extras []ExtraDestination) []string {
	var names []string
	if cfg != nil && cfg.SecretName != "" {
		names = append(names, cfg.SecretName)
	}
	for _, extra := range extras {
		if extra.SecretName != "" && !slices.Contains(names, extra.SecretName) {
			names = append(names, extra.SecretName)
		}
	}
	return names
}

// DeliverySecretFiles returns all secret file basenames referenced by a cluster's destination configs
// (both secret headers and TLS cert/key/CA files).
func DeliverySecretFiles(cfg *DestinationConfig, extras []ExtraDestination, secretFiles map[string]string) []string {
	var paths []string
	if cfg != nil {
		if cfg.SecretName != "" {
			paths = append(paths, secretFiles[cfg.SecretName])
		}
		paths = append(paths, cfg.CAFile, cfg.CertFile, cfg.KeyFile)
	}
	for _, extra := range extras {
		if extra.SecretName != "" {
			paths = append(paths, secretFiles[extra.SecretName])
		}
		paths = append(paths, extra.CAFile, extra.CertFile, extra.KeyFile)
	}
	return secretFileNames(paths)
}

func (d ExtraDestination) exporterName() string {
	return d.Kind + "/dest_" + d.ID
}

// RedactDeliveryHeaders removes static header maps from a cluster view for callers without YAML visibility.
func RedactDeliveryHeaders(cluster *GettableCluster) {
	if cluster == nil {
		return
	}
	cluster.DestinationConfig.Headers = nil
	if len(cluster.ExtraDestinations) > 0 {
		redacted := make([]ExtraDestination, len(cluster.ExtraDestinations))
		for i, extra := range cluster.ExtraDestinations {
			extra.Headers = nil
			redacted[i] = extra
		}
		cluster.ExtraDestinations = redacted
	}
}
