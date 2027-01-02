package collectorfleettypes

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"maps"
	"math"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/SigNoz/signoz/pkg/errors"
	"github.com/SigNoz/signoz/pkg/types"
	"github.com/SigNoz/signoz/pkg/valuer"
	"github.com/uptrace/bun"
)

const (
	TokenPrefix = "sgz_col_"

	StateConnected    = "connected"
	StateDisconnected = "disconnected"
	StateError        = "error"

	VersionStatePending = "pending"
	VersionStateSent    = "sent"
	VersionStateApplied = "applied"
	VersionStateFailed  = "failed"

	DefaultStaleAfter = 90 * time.Second

	clusterNameAttribute = "k8s.cluster.name"
	maxClusterLabels     = 32
)

var clusterLabelKeyPattern = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_./-]{0,127}$`)

type CollectorCluster struct {
	bun.BaseModel `bun:"table:collector_cluster"`

	types.Identifiable
	types.TimeAuditable
	OrgID        valuer.UUID `bun:"org_id,type:text,notnull"`
	Name         string      `bun:"name,type:text,notnull"`
	TokenHash    string      `bun:"token_hash,type:text,notnull"`
	DataEndpoint string      `bun:"data_endpoint,type:text,notnull"`
	// Added as resource attributes to the metrics, logs and traces of the cluster.
	Labels             map[string]string  `bun:"labels,type:text,notnull"`
	PrevTokenHash      string             `bun:"prev_token_hash,type:text"`
	PrevTokenExpiresAt *time.Time         `bun:"prev_token_expires_at"`
	HealthOptions      *HealthOptions     `bun:"health_options,type:text"`
	RolloutOptions     *RolloutOptions    `bun:"rollout_options,type:text"`
	DestinationConfig  *DestinationConfig `bun:"destination_config,type:text"`
	ExtraDestinations  []ExtraDestination `bun:"extra_destinations,type:text"`
	RoutingRules       []RoutingRule      `bun:"routing_rules,type:text"`
}

type CollectorInstance struct {
	bun.BaseModel `bun:"table:collector_instance"`

	types.Identifiable
	types.TimeAuditable
	ClusterID   valuer.UUID `bun:"cluster_id,type:text,notnull"`
	InstanceUID string      `bun:"instance_uid,type:text,notnull"`
	Version     string      `bun:"version,type:text,notnull"`
	State       string      `bun:"state,type:text,notnull"`
	LastSeenAt  time.Time   `bun:"last_seen_at,notnull"`
	LastError   string      `bun:"last_error,type:text,notnull"`
	// The last remote config that this collector reported, and what became of it.
	ConfigHash  string `bun:"config_hash,type:text,notnull"`
	ConfigState string `bun:"config_state,type:text,notnull"`
	ConfigError string `bun:"config_error,type:text,notnull"`
	// Details is what the collector told about itself. Nil before its first description.
	Details                 *CollectorDetails `bun:"details,type:text"`
	AvailableComponents     []string          `bun:"available_components,type:text"`
	AvailableComponentsHash string            `bun:"available_components_hash,type:text"`
	Labels                  map[string]string `bun:"labels,type:text"`
	Ephemeral               bool              `bun:"ephemeral"`
	RestartRequestedAt      *time.Time        `bun:"restart_requested_at"`
	RestartClaimedAt        *time.Time        `bun:"restart_claimed_at"`
	OfferedConfigHash       string            `bun:"offered_config_hash,type:text"`
	OfferedConfigAt         *time.Time        `bun:"offered_config_at"`
	WSConnected             bool              `bun:"ws_connected"`
}

// CollectorDetails is where a collector runs, and what it does there.
type CollectorDetails struct {
	Role         string `json:"role,omitempty"`
	Runtime      string `json:"runtime,omitempty"`
	Host         string `json:"host,omitempty"`
	OS           string `json:"os,omitempty"`
	OSDetails    string `json:"osDetails,omitempty"`
	Arch         string `json:"arch,omitempty"`
	Address      string `json:"address,omitempty"`
	Distribution string `json:"distribution,omitempty"`
	Node         string `json:"node,omitempty"`
	Pod          string `json:"pod,omitempty"`
	// ReadOnly collectors report their state, but run settings of their own.
	ReadOnly bool `json:"readOnly,omitempty"`
}

// IsReadOnly tells whether the collector never takes settings.
func (i CollectorInstance) IsReadOnly() bool {
	return i.Details != nil && i.Details.ReadOnly
}

// RoleVariant is the name of the config that the collector gets.
func (i CollectorInstance) RoleVariant() string {
	return RoleVariantForDetails(i.Details)
}

type CollectorSource struct {
	bun.BaseModel `bun:"table:collector_source"`

	types.Identifiable
	types.TimeAuditable
	OrgID            valuer.UUID                      `bun:"org_id,type:text,notnull"`
	Kind             string                           `bun:"kind,type:text,notnull"`
	Name             string                           `bun:"name,type:text,notnull"`
	Spec             string                           `bun:"spec,type:text,notnull"`
	Enabled          bool                             `bun:"enabled,notnull"`
	ClusterOverrides map[string]SourceClusterOverride `bun:"cluster_overrides,type:text"`
}

type CollectorSourceCluster struct {
	bun.BaseModel `bun:"table:collector_source_cluster"`

	SourceID  valuer.UUID `bun:"source_id,type:text,notnull,pk"`
	ClusterID valuer.UUID `bun:"cluster_id,type:text,notnull,pk"`
}

type CollectorSecret struct {
	bun.BaseModel `bun:"table:collector_secret"`

	types.Identifiable
	types.TimeAuditable
	OrgID      valuer.UUID `bun:"org_id,type:text,notnull"`
	Name       string      `bun:"name,type:text,notnull"`
	Kind       string      `bun:"kind,type:text,notnull"`
	FileName   string      `bun:"file_name,type:text,notnull"`
	Ciphertext string      `bun:"ciphertext,type:text,notnull"`
}

type CollectorConfigVersion struct {
	bun.BaseModel `bun:"table:collector_config_version"`

	types.Identifiable
	types.TimeAuditable
	ClusterID valuer.UUID `bun:"cluster_id,type:text,notnull"`
	Version   int         `bun:"version,notnull"`
	YAML      string      `bun:"yaml,type:text,notnull"`
	Hash      string      `bun:"hash,type:text,notnull"`
	State     string      `bun:"state,type:text,notnull"`
	CreatedBy string      `bun:"created_by,type:text,notnull"`
	// Pipelines holds the revision of every pipeline in this config, by pipeline ID.
	Pipelines map[string]string `bun:"pipelines,type:text"`
	// What the collectors put on their data with this version. Settings can change later.
	ClusterName   string            `bun:"cluster_name,type:text"`
	ClusterLabels map[string]string `bun:"cluster_labels,type:text"`
	// PipelineRules holds the rules of Pipelines, because saved ones can change later.
	PipelineRules []VersionPipeline `bun:"pipeline_rules,type:text"`
	// RoleYAML holds the config of each role that does not run YAML. Nil in versions from
	// before collectors had roles. Lists of versions leave it out.
	RoleYAML       map[string]string `bun:"role_yaml,type:text"`
	RolloutPaused  bool              `bun:"rollout_paused"`
	RolloutAborted bool              `bun:"rollout_aborted"`
	CurrentStage   int               `bun:"current_stage"`
}

// resolvedVariant resolves a requested role variant against this saved revision.
// Revisions saved before container variants existed only carry the base role
// ("standalone" or "machine"), so a container collector falls back to its base
// role rather than defaulting to standalone YAML (which would duplicate
// cluster-wide sources on a machine-only Docker collector) and still matches
// the previously delivered base-role hash.
func (v CollectorConfigVersion) resolvedVariant(variant string) string {
	if _, ok := v.RoleYAML[variant]; ok {
		return variant
	}
	if base, trimmed := strings.CutSuffix(variant, containerSuffix); trimmed {
		return base
	}
	return variant
}

// Config is what a collector with this role runs.
func (v CollectorConfigVersion) Config(variant string) string {
	variant = v.resolvedVariant(variant)
	if config, ok := v.RoleYAML[variant]; ok {
		return config
	}
	return v.YAML
}

// Configs are the configs of all roles.
func (v CollectorConfigVersion) Configs() []string {
	return slices.AppendSeq([]string{v.YAML}, maps.Values(v.RoleYAML))
}

// Rollout is how far a version is. It goes to one collector, then to five more, and to the
// others when these run it.
type Rollout struct {
	Total   int `json:"total"`
	Applied int `json:"applied"`
	Failed  int `json:"failed"`
	// Waiting collectors did not get the version yet.
	Waiting int `json:"waiting"`
	// Stopped tells that rollout halted (due to errors exceeding MaxErrors, pause, or abort).
	Stopped      bool          `json:"stopped"`
	Paused       bool          `json:"paused,omitempty"`
	Aborted      bool          `json:"aborted,omitempty"`
	MaxErrors    int           `json:"maxErrors,omitempty"`
	CurrentStage int           `json:"currentStage,omitempty"`
	Stages       []StageStatus `json:"stages,omitempty"`
}

// RoundSize is how many collectors may have a version that this many run.
func RoundSize(applied int) int {
	switch {
	case applied == 0:
		return 1
	case applied < 6:
		return 6
	default:
		return math.MaxInt
	}
}

// Rollout counts the connected collectors that take settings.
func (v CollectorConfigVersion) Rollout(instances []CollectorInstance, now time.Time, staleAfter time.Duration) Rollout {
	return v.RolloutWithOptions(instances, now, staleAfter, RolloutOptions{})
}

// RolloutWithOptions applies MaxErrors, Pause, Abort, and optional progressive stages.
func (v CollectorConfigVersion) RolloutWithOptions(instances []CollectorInstance, now time.Time, staleAfter time.Duration, opts RolloutOptions) Rollout {
	out := Rollout{
		Paused:       v.RolloutPaused,
		Aborted:      v.RolloutAborted,
		MaxErrors:    opts.MaxErrors,
		CurrentStage: v.CurrentStage,
	}
	gone := 0
	for _, inst := range instances {
		if inst.IsReadOnly() {
			continue
		}
		hash := v.DeliveryHash(inst.RoleVariant())
		if EffectiveInstanceState(inst.State, inst.LastSeenAt, now, staleAfter) == StateDisconnected {
			if inst.ConfigHash == hash && inst.RejectedConfig() {
				gone++
			}
			continue
		}
		out.Total++
		switch {
		case inst.ConfigHash != hash:
			out.Waiting++
		case inst.SettingsState() == VersionStateApplied:
			out.Applied++
		case inst.SettingsState() == VersionStateFailed:
			out.Failed++
		}
	}
	// The waiting ones must not get what made another collector fail, even when that one is gone.
	if out.Waiting > 0 {
		out.Total += gone
		out.Failed += gone
	}
	out.Stopped = (out.Failed > out.MaxErrors && out.Waiting > 0) || out.Paused || out.Aborted
	if len(opts.Stages) > 0 {
		out.Stages = v.BuildStageStatuses(opts.Stages, instances, now, staleAfter)
	}
	return out
}

func (v CollectorConfigVersion) rawDeliveryHash(variant string) string {
	if variant == RoleStandalone {
		variant = ""
	}
	sum := sha256.Sum256([]byte(v.ID.StringValue() + v.Hash + variant))
	return hex.EncodeToString(sum[:])
}

// DeliveryHash identifies this version to the collectors. A retry or a restore has the
// content of an earlier version, and must not be mistaken for it. Each role has its own, so
// that a collector with a new role gets the settings of that role.
func (v CollectorConfigVersion) DeliveryHash(variant string) string {
	return v.rawDeliveryHash(v.resolvedVariant(variant))
}

// DeliveryHashes are the possible hashes across all known roles, including versions
// loaded without RoleYAML (e.g. ListConfigVersions) so reverse version lookup works
// for both pre-upgrade base hashes and post-upgrade container hashes.
func (v CollectorConfigVersion) DeliveryHashes() []string {
	out := make([]string, len(collectorRoles))
	for i, role := range collectorRoles {
		out[i] = v.rawDeliveryHash(role.name)
	}
	return out
}

// SettingsState is what the collector reported, except that it cannot run settings while it
// crashes. A supervisor reports "applied" when it gets the settings of a crashing collector again.
func (i CollectorInstance) SettingsState() string {
	if i.ConfigState != VersionStateApplied || i.State != StateError {
		return i.ConfigState
	}
	if i.LastError == "" {
		return VersionStateSent
	}
	return VersionStateFailed
}

// RejectedConfig tells whether the collector failed to run its last config. Unlike
// SettingsState, it still knows after the collector disconnects.
func (i CollectorInstance) RejectedConfig() bool {
	return i.ConfigState == VersionStateFailed || i.ConfigState == VersionStateApplied && i.LastError != ""
}

// RolloutState derives what became of a version from the connected collectors.
func (v CollectorConfigVersion) RolloutState(instances []CollectorInstance, now time.Time, staleAfter time.Duration) string {
	return v.RolloutStateWithOptions(instances, now, staleAfter, RolloutOptions{})
}

func (v CollectorConfigVersion) RolloutStateWithOptions(instances []CollectorInstance, now time.Time, staleAfter time.Duration, opts RolloutOptions) string {
	rollout := v.RolloutWithOptions(instances, now, staleAfter, opts)
	switch {
	case rollout.Total == 0:
		return v.State
	case rollout.Failed > rollout.MaxErrors:
		return VersionStateFailed
	case rollout.Applied == rollout.Total:
		return VersionStateApplied
	case rollout.Waiting == 0 && rollout.Failed <= rollout.MaxErrors && rollout.Applied+rollout.Failed == rollout.Total:
		return VersionStateApplied
	case rollout.Waiting == rollout.Total && v.State == VersionStatePending:
		return VersionStatePending
	default:
		return VersionStateSent
	}
}

type PostableCluster struct {
	Name         string            `json:"name"`
	DataEndpoint string            `json:"dataEndpoint"`
	Labels       map[string]string `json:"labels,omitempty"`
}

type UpdatableCluster struct {
	Name         string            `json:"name"`
	DataEndpoint string            `json:"dataEndpoint"`
	Labels       map[string]string `json:"labels,omitempty"`
}

type GettableCollectorInstance struct {
	ID          valuer.UUID `json:"id"`
	ClusterID   valuer.UUID `json:"clusterId"`
	InstanceUID string      `json:"instanceUid"`
	Version     string      `json:"version"`
	State       string      `json:"state"`
	LastSeenAt  time.Time   `json:"lastSeenAt"`
	LastError   string      `json:"lastError"`
	ConfigHash  string      `json:"configHash"`
	// ConfigVersion is 0 when the collector did not report a version of this cluster.
	ConfigVersion     int               `json:"configVersion"`
	ConfigState       string            `json:"configState"`
	ConfigError       string            `json:"configError"`
	EffectiveYAML     string            `json:"effectiveYaml,omitempty"`
	Details           CollectorDetails  `json:"details"`
	Labels            map[string]string `json:"labels,omitempty"`
	Ephemeral         bool              `json:"ephemeral,omitempty"`
	Drifted           bool              `json:"drifted,omitempty"`
	Incompatible      bool              `json:"incompatible,omitempty"`
	MissingComponents []string          `json:"missingComponents,omitempty"`
	FirstSeenAt       time.Time         `json:"firstSeenAt"`
}

type GettableCluster struct {
	ID             valuer.UUID                 `json:"id"`
	OrgID          valuer.UUID                 `json:"orgId"`
	Name           string                      `json:"name"`
	DataEndpoint   string                      `json:"dataEndpoint"`
	Labels         map[string]string           `json:"labels"`
	CollectorCount int                         `json:"collectorCount"`
	ConnectedCount int                         `json:"connectedCount"`
	State          string                      `json:"state"`
	LastSeenAt     *time.Time                  `json:"lastSeenAt,omitempty"`
	Collectors     []GettableCollectorInstance `json:"collectors,omitempty"`
	// ConfigVersion is 0 until a config is applied for the first time.
	ConfigVersion int      `json:"configVersion"`
	ConfigState   string   `json:"configState"`
	Rollout       *Rollout `json:"rollout,omitempty"`
	// UnappliedChanges tells that the sources or the cluster changed after ConfigVersion.
	UnappliedChanges   bool               `json:"unappliedChanges"`
	Health             *ClusterHealth     `json:"health,omitempty"`
	HealthOptions      HealthOptions      `json:"healthOptions"`
	RolloutOptions     RolloutOptions     `json:"rolloutOptions"`
	DestinationConfig  DestinationConfig  `json:"destinationConfig"`
	ExtraDestinations  []ExtraDestination `json:"extraDestinations"`
	RoutingRules       []RoutingRule      `json:"routingRules"`
	PrevTokenExpiresAt *time.Time         `json:"prevTokenExpiresAt,omitempty"`
	CreatedAt          time.Time          `json:"createdAt"`
	UpdatedAt          time.Time          `json:"updatedAt"`
}

type GettableClusterWithToken struct {
	GettableCluster
	Token string `json:"token"`
}

func GenerateClusterToken() (string, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", errors.WrapInternalf(err, errors.CodeInternal, "failed to generate cluster token")
	}
	return TokenPrefix + base64.RawURLEncoding.EncodeToString(raw), nil
}

func HashClusterToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func VerifyClusterTokenHash(token, expectedHash string) bool {
	if token == "" || expectedHash == "" {
		return false
	}
	actualHash := HashClusterToken(token)
	return subtle.ConstantTimeCompare([]byte(actualHash), []byte(expectedHash)) == 1
}

func ParseBearerToken(header string) (string, bool) {
	scheme, token, ok := strings.Cut(strings.TrimSpace(header), " ")
	if !ok || !strings.EqualFold(scheme, "Bearer") {
		return "", false
	}
	token = strings.TrimSpace(token)
	if token == "" {
		return "", false
	}
	return token, true
}

func ValidateClusterInput(name, dataEndpoint string) (string, string, error) {
	name = strings.TrimSpace(name)
	dataEndpoint = strings.TrimSpace(dataEndpoint)
	if name == "" {
		return "", "", errors.NewInvalidInputf(errors.CodeInvalidInput, "cluster name is required")
	}
	if len(name) > 128 {
		return "", "", errors.NewInvalidInputf(errors.CodeInvalidInput, "cluster name must be 128 characters or fewer")
	}
	if strings.Contains(name, "${") || strings.Contains(dataEndpoint, "${") {
		return "", "", errors.NewInvalidInputf(errors.CodeInvalidInput, "variable expansion syntax (${...}) is not allowed")
	}
	if dataEndpoint != "" {
		parsed, err := url.Parse(dataEndpoint)
		if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
			return "", "", errors.NewInvalidInputf(errors.CodeInvalidInput, "dataEndpoint must be a valid http:// or https:// URL")
		}
	}
	return name, dataEndpoint, nil
}

// ValidateClusterLabels returns the labels without surrounding spaces, and never nil.
func ValidateClusterLabels(labels map[string]string) (map[string]string, error) {
	if len(labels) > maxClusterLabels {
		return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "a cluster can have at most %d labels", maxClusterLabels)
	}
	out := make(map[string]string, len(labels))
	for key, value := range labels {
		key, value = strings.TrimSpace(key), strings.TrimSpace(value)
		if !clusterLabelKeyPattern.MatchString(key) {
			return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "label name %q must match %s", key, clusterLabelKeyPattern.String())
		}
		if key == clusterNameAttribute {
			return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "label %q is set from the cluster name", key)
		}
		if value == "" || len(value) > 256 {
			return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "the value of label %q must have 1 to 256 characters", key)
		}
		if containsExpansion(value) {
			return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "variable expansion syntax (${...}) is not allowed")
		}
		out[key] = value
	}
	return out, nil
}

func EffectiveInstanceState(state string, lastSeenAt, now time.Time, staleAfter time.Duration) string {
	if state == StateDisconnected {
		return StateDisconnected
	}
	if staleAfter > 0 && now.Sub(lastSeenAt) > staleAfter {
		return StateDisconnected
	}
	if state == StateError {
		return StateError
	}
	return StateConnected
}
