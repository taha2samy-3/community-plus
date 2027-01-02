package collectorfleet

import (
	"bytes"
	"context"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"text/template"
	"time"

	"github.com/SigNoz/signoz/pkg/errors"
	"github.com/SigNoz/signoz/pkg/http/render"
	"github.com/SigNoz/signoz/pkg/types/collectorfleettypes"
)

const (
	collectorVersion = "0.167.0"
	// The image is deploy/collector. Its last number changes when only the scripts in it do.
	collectorImage = "ghcr.io/taha2samy-3/community-plus-collector:" + collectorVersion + "-2"

	kubernetesNamespace = "signoz-collector"
)

//go:embed install/*.tmpl
var installFiles embed.FS

var (
	installTemplates = template.Must(template.ParseFS(installFiles, "install/*.tmpl"))

	// The address goes into scripts, so it has no characters that mean something there.
	installURLPattern = regexp.MustCompile(`^https?://[A-Za-z0-9.:\[\]_-]+(/[A-Za-z0-9._~/-]*)?$`)
)

var installPlatforms = map[string]struct {
	file  string
	roles []string
}{
	"docker":     {"docker.sh.tmpl", []string{collectorfleettypes.RoleStandalone, collectorfleettypes.RoleMachine}},
	"linux":      {"linux.sh.tmpl", []string{collectorfleettypes.RoleStandalone, collectorfleettypes.RoleMachine}},
	"windows":    {"windows.ps1.tmpl", []string{collectorfleettypes.RoleStandalone, collectorfleettypes.RoleMachine}},
	"kubernetes": {"kubernetes.yaml.tmpl", []string{""}},
	"own":        {"own.yaml.tmpl", []string{""}},
}

type installValues struct {
	URL, OpAMPURL, DataEndpoint, Token string
	Project, Namespace, Image, Version string
	Role                               string
	// Access is who can send data to the collector: machine, network or containers.
	Access             string
	GRPCPort, HTTPPort int
	SyslogPort         int
	SyslogProtocol     string
	SyslogK8sProtocol  string
	ReadsHost          bool
	Replicas           int
	// Checksum changes with the address and the token, so that running pods take new ones.
	Checksum string
}

// renderInstall returns the script or file that adds collectors to a cluster.
func renderInstall(cluster *collectorfleettypes.CollectorCluster, token string, query url.Values, host string) ([]byte, error) {
	platform, ok := installPlatforms[query.Get("platform")]
	if !ok {
		return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "platform must be docker, linux, windows, kubernetes or own")
	}
	if cluster.DataEndpoint == "" {
		return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "the cluster has no data address, so its collectors could not send anything")
	}
	values := installValues{
		URL: strings.TrimRight(query.Get("url"), "/"), DataEndpoint: strings.TrimRight(cluster.DataEndpoint, "/"), Token: token,
		Namespace: kubernetesNamespace, Image: collectorImage, Version: collectorVersion,
		Role: query.Get("role"), Access: query.Get("access"), ReadsHost: query.Get("host") == "true",
	}
	if values.URL == "" {
		values.URL = host
	}
	if !installURLPattern.MatchString(values.URL) {
		return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "url must be the http:// or https:// address of SigNoz")
	}
	values.OpAMPURL = "ws" + strings.TrimPrefix(values.URL, "http") + "/api/v1/collectors/opamp"
	if !installURLPattern.MatchString(values.DataEndpoint) {
		return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "the data address of the cluster has characters that an install command cannot have")
	}
	if values.Role == "" {
		values.Role = platform.roles[0]
	}
	if !slices.Contains(platform.roles, values.Role) {
		return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "role must be one of %s", strings.Join(platform.roles, ", "))
	}
	if values.Access == "" {
		values.Access = "machine"
	}
	if !slices.Contains([]string{"machine", "network", "containers"}, values.Access) {
		return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "access must be machine, network or containers")
	}
	if values.Access == "containers" && query.Get("platform") != "docker" {
		return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "only the docker platform has containers that can send data")
	}
	sum := sha256.Sum256([]byte(values.URL + token))
	values.Checksum = hex.EncodeToString(sum[:8])
	// The end of the ID is random. The start is a time, which clusters can share.
	id := cluster.ID.StringValue()
	values.Project = "signoz-collector-" + id[len(id)-8:]
	var err error
	if values.GRPCPort, err = installNumber(query, "grpcPort", 4317, 65535); err != nil {
		return nil, err
	}
	if values.HTTPPort, err = installNumber(query, "httpPort", 4318, 65535); err != nil {
		return nil, err
	}
	if values.Replicas, err = installNumber(query, "replicas", 2, 100); err != nil {
		return nil, err
	}
	if rawSyslogPort := query.Get("syslogPort"); rawSyslogPort != "" {
		if values.SyslogPort, err = installNumber(query, "syslogPort", 0, 65535); err != nil {
			return nil, err
		}
		proto := strings.ToLower(strings.TrimSpace(query.Get("syslogProtocol")))
		if proto == "" {
			proto = "udp"
		}
		if proto != "udp" && proto != "tcp" {
			return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "syslogProtocol must be udp or tcp")
		}
		if proto == "tcp" && (values.SyslogPort == values.GRPCPort || values.SyslogPort == values.HTTPPort || values.SyslogPort == 4317 || values.SyslogPort == 4318) {
			return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "syslogPort cannot collide with OTLP TCP ports")
		}
		values.SyslogProtocol = proto
		values.SyslogK8sProtocol = strings.ToUpper(proto)
	}
	var out bytes.Buffer
	if err := installTemplates.ExecuteTemplate(&out, platform.file, values); err != nil {
		return nil, errors.WrapInternalf(err, errors.CodeInternal, "failed to write the install script")
	}
	return out.Bytes(), nil
}

func installNumber(query url.Values, name string, fallback, largest int) (int, error) {
	raw := query.Get(name)
	if raw == "" {
		return fallback, nil
	}
	number, err := strconv.Atoi(raw)
	if err != nil || number < 1 || number > largest {
		return 0, errors.NewInvalidInputf(errors.CodeInvalidInput, "%s must be a number from 1 to %d", name, largest)
	}
	return number, nil
}

// InstallScript is for the token of a cluster, as the command that runs it has nothing else.
func (h *handler) InstallScript(rw http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	header := r.Header.Get("Authorization")
	cluster, err := h.service.AuthenticateBearerToken(ctx, header)
	if err != nil {
		render.Error(rw, err)
		return
	}
	token, _ := collectorfleettypes.ParseBearerToken(header)
	scheme := "http"
	if r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https" {
		scheme = "https"
	}
	script, err := renderInstall(cluster, token, r.URL.Query(), scheme+"://"+r.Host)
	if err != nil {
		render.Error(rw, err)
		return
	}
	rw.Header().Set("Content-Type", "text/plain; charset=utf-8")
	rw.Header().Set("Cache-Control", "no-store")
	_, _ = rw.Write(script)
}
