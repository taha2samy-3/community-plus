package collectorfleettypes

import (
	"fmt"
	"maps"
	"net/url"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/SigNoz/signoz/pkg/errors"
	"github.com/SigNoz/signoz/pkg/valuer"
	"gopkg.in/yaml.v3"
)

const (
	SourceKindPrometheus = "prometheus"

	SecretKindK8s = "k8s"
	SecretKindUI  = "ui"

	AuthKindNone   = "none"
	AuthKindBearer = "bearer"
	AuthKindBasic  = "basic"
	AuthKindOAuth2 = "oauth2"
	AuthKindMTLS   = "mtls"

	SecretBaseDir = "/etc/signoz-secrets/"

	TargetStateUp     = "up"
	TargetStateDown   = "down"
	TargetStateNoData = "no_data"
)

var (
	jobNamePattern  = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]{0,127}$`)
	labelKeyPattern = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_.-]{0,127}$`)
	fileNamePattern = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]{0,127}$`)
	k8sSelectorRe   = regexp.MustCompile(`^[A-Za-z0-9_./,=!\s()-]{1,256}$`)
	k8sPortNameRe   = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,13}[a-z0-9])?$`)
)

// KubernetesPodDiscovery discovers Prometheus scrape targets from Kubernetes pods.
type KubernetesPodDiscovery struct {
	Namespaces    []string `json:"namespaces,omitempty"`
	LabelSelector string   `json:"labelSelector,omitempty"`
	Port          string   `json:"port,omitempty"`
}

// SourceSpec is what a source collects. Its kind tells which fields it uses.
type SourceSpec struct {
	// Targets are host:port addresses, or URLs for the kinds that read a web page.
	Targets        []string                     `json:"targets,omitempty"`
	MetricsPath    string                       `json:"metricsPath,omitempty"`
	Scheme         string                       `json:"scheme,omitempty"`
	ScrapeInterval string                       `json:"scrapeInterval,omitempty"`
	ScrapeTimeout  string                       `json:"scrapeTimeout,omitempty"`
	AuthKind       string                       `json:"authKind,omitempty"`
	SecretName     string                       `json:"secretName,omitempty"`
	Username       string                       `json:"username,omitempty"`
	ClientID       string                       `json:"clientId,omitempty"`
	TokenURL       string                       `json:"tokenUrl,omitempty"`
	CAFile         string                       `json:"caFile,omitempty"`
	CertFile       string                       `json:"certFile,omitempty"`
	KeyFile        string                       `json:"keyFile,omitempty"`
	Labels         map[string]string            `json:"labels,omitempty"`
	TargetLabels   map[string]map[string]string `json:"targetLabels,omitempty"`
	// TLS encrypts the connection to a database.
	TLS bool `json:"tls,omitempty"`
	// InsecureSkipVerify skips TLS server certificate verification when TLS is used.
	InsecureSkipVerify bool `json:"insecureSkipVerify,omitempty"`
	// Databases limits PostgreSQL scraping to matching databases (supports * wildcards). All when empty.
	Databases        []string `json:"databases,omitempty"`
	ExcludeDatabases []string `json:"excludeDatabases,omitempty"`
	// KubernetesPods enables Kubernetes pod discovery for Prometheus sources.
	KubernetesPods *KubernetesPodDiscovery `json:"kubernetesPods,omitempty"`
	// Paths of log files, with * for any name and ** for any folders.
	Paths        []string `json:"paths,omitempty"`
	ExcludePaths []string `json:"excludePaths,omitempty"`
	// LineStart is a regex for the first line of a log that has several lines.
	LineStart string `json:"lineStart,omitempty"`
	// FromStart also reads what is in the files already.
	FromStart bool `json:"fromStart,omitempty"`
	// Namespaces limits pod logs to some Kubernetes namespaces. All when it is empty.
	Namespaces        []string `json:"namespaces,omitempty"`
	ExcludeNamespaces []string `json:"excludeNamespaces,omitempty"`
	// Channels are Windows event logs, such as System.
	Channels []string `json:"channels,omitempty"`
}

// SourceClusterOverride adjusts or pauses a source for one specific cluster without duplicating the source.
type SourceClusterOverride struct {
	Paused         bool              `json:"paused,omitempty"`
	ScrapeInterval string            `json:"scrapeInterval,omitempty"`
	ScrapeTimeout  string            `json:"scrapeTimeout,omitempty"`
	Targets        []string          `json:"targets,omitempty"`
	Labels         map[string]string `json:"labels,omitempty"`
}

func (o SourceClusterOverride) IsEmpty() bool {
	return !o.Paused &&
		strings.TrimSpace(o.ScrapeInterval) == "" &&
		strings.TrimSpace(o.ScrapeTimeout) == "" &&
		len(o.Targets) == 0 &&
		len(o.Labels) == 0
}

// ApplyClusterOverride merges a per-cluster override onto a cloned base SourceSpec.
func ApplyClusterOverride(base SourceSpec, override SourceClusterOverride) SourceSpec {
	out := base
	out.Targets = slices.Clone(base.Targets)
	out.Labels = maps.Clone(base.Labels)
	if len(base.TargetLabels) > 0 {
		out.TargetLabels = make(map[string]map[string]string, len(base.TargetLabels))
		for t, lbls := range base.TargetLabels {
			out.TargetLabels[t] = maps.Clone(lbls)
		}
	}
	if v := strings.TrimSpace(override.ScrapeInterval); v != "" {
		out.ScrapeInterval = v
	}
	if v := strings.TrimSpace(override.ScrapeTimeout); v != "" {
		out.ScrapeTimeout = v
	}
	if len(override.Targets) > 0 {
		out.Targets = slices.Clone(override.Targets)
		if len(out.TargetLabels) > 0 {
			kept := make(map[string]map[string]string, len(out.TargetLabels))
			for _, t := range out.Targets {
				trimmed := strings.TrimSpace(t)
				if lbls, ok := out.TargetLabels[trimmed]; ok {
					kept[trimmed] = lbls
				}
			}
			if len(kept) == 0 {
				out.TargetLabels = nil
			} else {
				out.TargetLabels = kept
			}
		}
	}
	if len(override.Labels) > 0 {
		if out.Labels == nil {
			out.Labels = make(map[string]string, len(override.Labels))
		}
		for k, v := range override.Labels {
			out.Labels[k] = v
		}
	}
	return out
}

// ValidateSourceClusterOverrides validates each per-cluster override against the assigned clusters and base source spec.
func ValidateSourceClusterOverrides(kind, name string, baseSpec SourceSpec, raw map[string]SourceClusterOverride, assignedClusterIDs []string) (map[string]SourceClusterOverride, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	assigned := make(map[string]struct{}, len(assignedClusterIDs))
	for _, cid := range assignedClusterIDs {
		assigned[cid] = struct{}{}
	}
	clean := make(map[string]SourceClusterOverride, len(raw))
	for rawCID, ov := range raw {
		cid := strings.TrimSpace(rawCID)
		if _, ok := assigned[cid]; !ok {
			return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "cluster override %q must reference one of the source's assigned clusters", rawCID)
		}
		norm := SourceClusterOverride{
			Paused:         ov.Paused,
			ScrapeInterval: strings.TrimSpace(ov.ScrapeInterval),
			ScrapeTimeout:  strings.TrimSpace(ov.ScrapeTimeout),
		}
		if len(ov.Targets) > 0 {
			targets := make([]string, 0, len(ov.Targets))
			for _, t := range ov.Targets {
				trimmed := strings.TrimSpace(t)
				if trimmed != "" && !slices.Contains(targets, trimmed) {
					targets = append(targets, trimmed)
				}
			}
			norm.Targets = targets
		}
		if len(ov.Labels) > 0 {
			lbls, err := validateLabelsMap(ov.Labels)
			if err != nil {
				return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "cluster override %q: %v", cid, err)
			}
			norm.Labels = lbls
		}
		if norm.IsEmpty() {
			continue
		}
		// Validate merged spec (even when paused, so unpausing never produces invalid config).
		if norm.ScrapeInterval != "" || norm.ScrapeTimeout != "" || len(norm.Targets) > 0 || len(norm.Labels) > 0 {
			merged := ApplyClusterOverride(baseSpec, norm)
			if _, _, err := ValidateAndNormalizeSource(kind, name, merged); err != nil {
				return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "cluster override %q: %v", cid, err)
			}
		}
		clean[cid] = norm
	}
	if len(clean) == 0 {
		return nil, nil
	}
	return clean, nil
}

type PostableSource struct {
	Kind             string                           `json:"kind"`
	Name             string                           `json:"name"`
	Enabled          *bool                            `json:"enabled,omitempty"`
	Spec             SourceSpec                       `json:"spec"`
	ClusterIDs       []string                         `json:"clusterIds"`
	ClusterOverrides map[string]SourceClusterOverride `json:"clusterOverrides,omitempty"`
}

type UpdatableSource struct {
	Name             string                           `json:"name"`
	Enabled          *bool                            `json:"enabled,omitempty"`
	Spec             SourceSpec                       `json:"spec"`
	ClusterIDs       []string                         `json:"clusterIds"`
	ClusterOverrides map[string]SourceClusterOverride `json:"clusterOverrides,omitempty"`
}

type GettableSource struct {
	ID               valuer.UUID                      `json:"id"`
	OrgID            valuer.UUID                      `json:"orgId"`
	Kind             string                           `json:"kind"`
	Name             string                           `json:"name"`
	Enabled          bool                             `json:"enabled"`
	Spec             SourceSpec                       `json:"spec"`
	ClusterIDs       []string                         `json:"clusterIds"`
	ClusterOverrides map[string]SourceClusterOverride `json:"clusterOverrides,omitempty"`
	YAML             string                           `json:"yaml"`
	CreatedAt        time.Time                        `json:"createdAt"`
	UpdatedAt        time.Time                        `json:"updatedAt"`
}

type PreviewSourceRequest struct {
	Kind string     `json:"kind"`
	Name string     `json:"name"`
	Spec SourceSpec `json:"spec"`
}

type PreviewSourceResponse struct {
	Valid  bool     `json:"valid"`
	YAML   string   `json:"yaml"`
	Errors []string `json:"errors,omitempty"`
}

type PostableSecret struct {
	Name     string `json:"name"`
	Kind     string `json:"kind"`
	FileName string `json:"fileName"`
	Value    string `json:"value,omitempty"`
}

type UpdatableSecret struct {
	Value string `json:"value"`
}

type GettableSecret struct {
	ID         valuer.UUID `json:"id"`
	OrgID      valuer.UUID `json:"orgId"`
	Name       string      `json:"name"`
	Kind       string      `json:"kind"`
	FileName   string      `json:"fileName"`
	FilePath   string      `json:"filePath"`
	HasValue   bool        `json:"hasValue"`
	UsedBy     []string    `json:"usedBy"`
	DeployedBy []string    `json:"deployedBy,omitempty"`
	CreatedAt  time.Time   `json:"createdAt"`
	UpdatedAt  time.Time   `json:"updatedAt"`
}

type ClusterSecretBundle struct {
	Secrets map[string]string `json:"secrets"`
}

type TargetScrapeStatus struct {
	Cluster               string     `json:"cluster,omitempty"`
	Instance              string     `json:"instance"`
	State                 string     `json:"state"`
	Up                    *bool      `json:"up,omitempty"`
	ScrapeDurationSeconds *float64   `json:"scrapeDurationSeconds,omitempty"`
	SamplesScraped        *float64   `json:"samplesScraped,omitempty"`
	LastScrapeAt          *time.Time `json:"lastScrapeAt,omitempty"`
}

type SampleMetricPoint struct {
	Cluster   string            `json:"cluster,omitempty"`
	Name      string            `json:"name"`
	Value     float64           `json:"value"`
	Labels    map[string]string `json:"labels,omitempty"`
	Timestamp time.Time         `json:"timestamp"`
}

type SourceStatusResponse struct {
	SourceID      valuer.UUID          `json:"sourceId"`
	JobName       string               `json:"jobName"`
	Window        string               `json:"window"`
	CheckedAt     time.Time            `json:"checkedAt"`
	ReceivingData bool                 `json:"receivingData"`
	TargetsUp     int                  `json:"targetsUp"`
	TargetsTotal  int                  `json:"targetsTotal"`
	Targets       []TargetScrapeStatus `json:"targets"`
	SampleMetrics []SampleMetricPoint  `json:"sampleMetrics"`
	Error         string               `json:"error,omitempty"`
}

func containsExpansion(s string) bool {
	return strings.Contains(s, "${")
}

func ValidateSecretFileName(name string) (string, error) {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return "", errors.NewInvalidInputf(errors.CodeInvalidInput, "secret file name is required")
	}
	if containsExpansion(trimmed) {
		return "", errors.NewInvalidInputf(errors.CodeInvalidInput, "variable expansion syntax (${...}) is not allowed")
	}
	if strings.ContainsAny(trimmed, `/\`) || strings.Contains(trimmed, "..") || !fileNamePattern.MatchString(trimmed) {
		return "", errors.NewInvalidInputf(errors.CodeInvalidInput, "secret file name must be a plain file name under %s", SecretBaseDir)
	}
	return trimmed, nil
}

func ValidateSecretPath(text string) (string, error) {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return "", errors.NewInvalidInputf(errors.CodeInvalidInput, "secret path is required")
	}
	if containsExpansion(trimmed) {
		return "", errors.NewInvalidInputf(errors.CodeInvalidInput, "variable expansion syntax (${...}) is not allowed")
	}
	if !strings.HasPrefix(trimmed, SecretBaseDir) {
		return "", errors.NewInvalidInputf(errors.CodeInvalidInput, "secret paths must live under %s", SecretBaseDir)
	}
	clean := path.Clean(trimmed)
	if !strings.HasPrefix(clean, SecretBaseDir) {
		return "", errors.NewInvalidInputf(errors.CodeInvalidInput, "secret paths must live under %s", SecretBaseDir)
	}
	rel := strings.TrimPrefix(clean, SecretBaseDir)
	if rel == "" || strings.Contains(rel, "..") || strings.ContainsRune(rel, '/') {
		return "", errors.NewInvalidInputf(errors.CodeInvalidInput, "secret path must reference a file directly under %s", SecretBaseDir)
	}
	return clean, nil
}

func ValidateAndNormalizeSource(kind, name string, spec SourceSpec) (string, SourceSpec, error) {
	name = strings.TrimSpace(name)
	if !jobNamePattern.MatchString(name) || containsExpansion(name) {
		return "", SourceSpec{}, errors.NewInvalidInputf(errors.CodeInvalidInput, "source name must match %s", jobNamePattern.String())
	}
	if kind != "" && kind != SourceKindPrometheus {
		out, err := normalizeReceiver(kind, spec)
		return name, out, err
	}

	out := spec
	if spec.KubernetesPods != nil {
		k8sPods, err := validateKubernetesPods(spec.KubernetesPods)
		if err != nil {
			return "", SourceSpec{}, err
		}
		out.KubernetesPods = k8sPods
	}

	targets := make([]string, 0, len(spec.Targets))
	for _, raw := range spec.Targets {
		t := strings.TrimSpace(raw)
		if t == "" || slices.Contains(targets, t) {
			continue
		}
		// Not with the target in the message, which would show the password.
		if strings.Contains(t, "@") {
			return "", SourceSpec{}, errors.NewInvalidInputf(errors.CodeInvalidInput, "a target cannot have a username or password, so choose an authentication instead")
		}
		if containsExpansion(t) || strings.Contains(t, "://") || strings.ContainsAny(t, " \t\n\r/") {
			return "", SourceSpec{}, errors.NewInvalidInputf(errors.CodeInvalidInput, "target %q must be host:port without scheme or path", t)
		}
		targets = append(targets, t)
	}
	if len(targets) == 0 && out.KubernetesPods == nil {
		return "", SourceSpec{}, errors.NewInvalidInputf(errors.CodeInvalidInput, "at least one target (host:port) or Kubernetes pod discovery is required")
	}
	if len(targets) > 0 && out.KubernetesPods != nil {
		return "", SourceSpec{}, errors.NewInvalidInputf(errors.CodeInvalidInput, "targets and kubernetesPods cannot be combined in one source")
	}
	out.Targets = targets

	out.MetricsPath = strings.TrimSpace(out.MetricsPath)
	if out.MetricsPath == "" {
		out.MetricsPath = "/metrics"
	}
	if containsExpansion(out.MetricsPath) || !strings.HasPrefix(out.MetricsPath, "/") {
		return "", SourceSpec{}, errors.NewInvalidInputf(errors.CodeInvalidInput, "metricsPath must start with /")
	}

	out.Scheme = strings.ToLower(strings.TrimSpace(out.Scheme))
	if out.Scheme == "" {
		out.Scheme = "http"
	}
	if out.Scheme != "http" && out.Scheme != "https" {
		return "", SourceSpec{}, errors.NewInvalidInputf(errors.CodeInvalidInput, "scheme must be http or https")
	}

	out.ScrapeInterval = strings.TrimSpace(out.ScrapeInterval)
	if out.ScrapeInterval == "" {
		out.ScrapeInterval = "30s"
	}
	interval, err := time.ParseDuration(out.ScrapeInterval)
	if err != nil || interval < 5*time.Second || interval > 24*time.Hour {
		return "", SourceSpec{}, errors.NewInvalidInputf(errors.CodeInvalidInput, "scrapeInterval must be a duration between 5s and 24h")
	}

	out.ScrapeTimeout = strings.TrimSpace(out.ScrapeTimeout)
	if out.ScrapeTimeout != "" {
		timeout, err := time.ParseDuration(out.ScrapeTimeout)
		if err != nil || timeout <= 0 || timeout > interval {
			return "", SourceSpec{}, errors.NewInvalidInputf(errors.CodeInvalidInput, "scrapeTimeout must be > 0 and <= scrapeInterval")
		}
	}

	out.AuthKind = strings.ToLower(strings.TrimSpace(out.AuthKind))
	if out.AuthKind == "" {
		out.AuthKind = AuthKindNone
	}
	out.SecretName = strings.TrimSpace(out.SecretName)
	out.Username = strings.TrimSpace(out.Username)
	out.ClientID = strings.TrimSpace(out.ClientID)
	out.TokenURL = strings.TrimSpace(out.TokenURL)
	out.CAFile = strings.TrimSpace(out.CAFile)
	out.CertFile = strings.TrimSpace(out.CertFile)
	out.KeyFile = strings.TrimSpace(out.KeyFile)

	for _, f := range []string{out.SecretName, out.Username, out.ClientID, out.TokenURL} {
		if containsExpansion(f) {
			return "", SourceSpec{}, errors.NewInvalidInputf(errors.CodeInvalidInput, "variable expansion syntax (${...}) is not allowed")
		}
	}

	if out.CAFile != "" {
		if out.CAFile, err = ValidateSecretPath(out.CAFile); err != nil {
			return "", SourceSpec{}, err
		}
	}

	switch out.AuthKind {
	case AuthKindNone:
		out.CertFile, out.KeyFile = "", ""
	case AuthKindBearer:
		out.CertFile, out.KeyFile = "", ""
		if out.SecretName == "" {
			return "", SourceSpec{}, errors.NewInvalidInputf(errors.CodeInvalidInput, "secretName is required for bearer authentication")
		}
	case AuthKindBasic:
		out.CertFile, out.KeyFile = "", ""
		if out.Username == "" || out.SecretName == "" {
			return "", SourceSpec{}, errors.NewInvalidInputf(errors.CodeInvalidInput, "username and secretName are required for basic authentication")
		}
	case AuthKindOAuth2:
		out.CertFile, out.KeyFile = "", ""
		if out.ClientID == "" || out.SecretName == "" || out.TokenURL == "" {
			return "", SourceSpec{}, errors.NewInvalidInputf(errors.CodeInvalidInput, "clientId, secretName, and tokenUrl are required for oauth2 authentication")
		}
		parsed, err := url.Parse(out.TokenURL)
		if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
			return "", SourceSpec{}, errors.NewInvalidInputf(errors.CodeInvalidInput, "tokenUrl must be a valid http:// or https:// URL")
		}
	case AuthKindMTLS:
		if out.CAFile == "" && (out.CertFile == "" || out.KeyFile == "") {
			return "", SourceSpec{}, errors.NewInvalidInputf(errors.CodeInvalidInput, "mtls requires caFile or both certFile and keyFile under %s", SecretBaseDir)
		}
		if (out.CertFile != "") != (out.KeyFile != "") {
			return "", SourceSpec{}, errors.NewInvalidInputf(errors.CodeInvalidInput, "certFile and keyFile must both be provided")
		}
		if out.CertFile != "" {
			if out.CertFile, err = ValidateSecretPath(out.CertFile); err != nil {
				return "", SourceSpec{}, err
			}
			if out.KeyFile, err = ValidateSecretPath(out.KeyFile); err != nil {
				return "", SourceSpec{}, err
			}
		}
	default:
		return "", SourceSpec{}, errors.NewInvalidInputf(errors.CodeInvalidInput, "unsupported authKind %q", out.AuthKind)
	}

	if out.Labels, err = validateLabelsMap(spec.Labels); err != nil {
		return "", SourceSpec{}, err
	}
	if out.TargetLabels, err = validateTargetLabels(spec.TargetLabels, out.Targets); err != nil {
		return "", SourceSpec{}, err
	}

	return name, out, nil
}

func validateLabelsMap(raw map[string]string) (map[string]string, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	clean := make(map[string]string, len(raw))
	for k, v := range raw {
		key := strings.TrimSpace(k)
		val := strings.TrimSpace(v)
		if !labelKeyPattern.MatchString(key) || containsExpansion(key) || containsExpansion(val) {
			return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "invalid label %q", k)
		}
		if val == "" {
			return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "label %q must have a value", key)
		}
		clean[key] = val
	}
	return clean, nil
}

func validateTargetLabels(raw map[string]map[string]string, validTargets []string) (map[string]map[string]string, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	clean := make(map[string]map[string]string, len(raw))
	for target, labels := range raw {
		t := strings.TrimSpace(target)
		if t == "" || !slices.Contains(validTargets, t) {
			return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "targetLabels entry %q must match one of the configured targets", target)
		}
		norm, err := validateLabelsMap(labels)
		if err != nil {
			return nil, err
		}
		if len(norm) > 0 {
			clean[t] = norm
		}
	}
	if len(clean) == 0 {
		return nil, nil
	}
	return clean, nil
}

func validateKubernetesPods(raw *KubernetesPodDiscovery) (*KubernetesPodDiscovery, error) {
	namespaces, err := cleanNames(raw.Namespaces, namespacePattern, "namespace")
	if err != nil {
		return nil, err
	}
	selector := strings.TrimSpace(raw.LabelSelector)
	if selector != "" {
		if containsExpansion(selector) || strings.ContainsAny(selector, "\n\r") || !k8sSelectorRe.MatchString(selector) {
			return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "kubernetesPods labelSelector %q is not valid", raw.LabelSelector)
		}
	}
	port := strings.TrimSpace(raw.Port)
	if port == "" {
		return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "kubernetesPods port is required")
	}
	if containsExpansion(port) {
		return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "variable expansion syntax (${...}) is not allowed")
	}
	if n, err := strconv.Atoi(port); err == nil {
		if n < 1 || n > 65535 {
			return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "kubernetesPods port %q must be between 1 and 65535", port)
		}
	} else if !k8sPortNameRe.MatchString(port) {
		return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "kubernetesPods port %q must be a port number (1-65535) or a Kubernetes port name", port)
	}
	return &KubernetesPodDiscovery{
		Namespaces:    namespaces,
		LabelSelector: selector,
		Port:          port,
	}, nil
}

func isNumericPort(port string) bool {
	n, err := strconv.Atoi(port)
	return err == nil && n >= 1 && n <= 65535
}

// BuildSourceYAML is the part of a collector config that a source stands for.
func BuildSourceYAML(source ClusterConfigSource, secretFilePath string) (string, error) {
	receivers, err := source.receivers(secretFilePath, platformOf(source.Kind))
	if err != nil {
		return "", err
	}
	byName := make(map[string]any, len(receivers))
	processors := map[string]any{}
	for _, receiver := range receivers {
		byName[receiver.Name] = receiver.Config
		if len(receiver.Labels) > 0 {
			processors[sourceLabelProcessorName(receiver.Name)] = map[string]any{
				"attributes": sortedUpsertAttributes(receiver.Labels),
			}
		}
	}
	doc := map[string]any{"receivers": byName}
	if len(processors) > 0 {
		doc["processors"] = processors
	}
	encoded, err := yaml.Marshal(doc)
	if err != nil {
		return "", errors.WrapInternalf(err, errors.CodeInternal, "failed to marshal the source")
	}
	return string(encoded), nil
}

type SourceStatusParams struct {
	Window  string `query:"window" default:"15m" enum:"15m,1h,6h" description:"How far back to look."`
	Cluster string `query:"cluster" description:"Name of the cluster. All clusters when empty."`
}

func ParseStatusWindow(raw string) (string, time.Duration, error) {
	switch strings.TrimSpace(raw) {
	case "", "15m":
		return "15m", 15 * time.Minute, nil
	case "1h":
		return "1h", time.Hour, nil
	case "6h":
		return "6h", 6 * time.Hour, nil
	default:
		return "", 0, errors.NewInvalidInputf(errors.CodeInvalidInput, "window must be 15m, 1h, or 6h")
	}
}

func ValidateSecretInput(req PostableSecret) (string, string, string, error) {
	name := strings.TrimSpace(req.Name)
	if !jobNamePattern.MatchString(name) || containsExpansion(name) {
		return "", "", "", errors.NewInvalidInputf(errors.CodeInvalidInput, "secret name must match %s", jobNamePattern.String())
	}
	kind := strings.ToLower(strings.TrimSpace(req.Kind))
	if kind == "" {
		if req.Value != "" {
			kind = SecretKindUI
		} else {
			kind = SecretKindK8s
		}
	}
	switch kind {
	case SecretKindUI:
		if req.Value == "" {
			return "", "", "", errors.NewInvalidInputf(errors.CodeInvalidInput, "value is required for ui secrets")
		}
	case SecretKindK8s:
		if req.Value != "" {
			return "", "", "", errors.NewInvalidInputf(errors.CodeInvalidInput, "k8s secret references must not include a value")
		}
	default:
		return "", "", "", errors.NewInvalidInputf(errors.CodeInvalidInput, "secret kind must be %q or %q", SecretKindUI, SecretKindK8s)
	}
	fileName := req.FileName
	if strings.TrimSpace(fileName) == "" {
		fileName = name
	}
	fileName, err := ValidateSecretFileName(fileName)
	if err != nil {
		return "", "", "", err
	}
	return name, kind, fileName, nil
}

func FormatSecretFilePath(fileName string) string {
	return fmt.Sprintf("%s%s", SecretBaseDir, fileName)
}
