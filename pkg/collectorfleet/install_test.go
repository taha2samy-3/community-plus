package collectorfleet

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os/exec"
	"strings"
	"testing"

	"github.com/SigNoz/signoz/pkg/types/collectorfleettypes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

func TestInstallScript(t *testing.T) {
	svc, handler, org, _ := newTestFleet(t)
	cluster, err := svc.CreateCluster(t.Context(), org, &collectorfleettypes.PostableCluster{Name: "prod", DataEndpoint: "http://signoz:4318/"})
	require.NoError(t, err)
	empty, err := svc.CreateCluster(t.Context(), org, &collectorfleettypes.PostableCluster{Name: "empty"})
	require.NoError(t, err)
	get := func(token, query string) (int, string) {
		req := httptest.NewRequest(http.MethodGet, "/?"+query, nil)
		req.Header.Set("Authorization", "Bearer "+token)
		recorder := httptest.NewRecorder()
		handler.InstallScript(recorder, req)
		return recorder.Code, recorder.Body.String()
	}
	base := "url=" + url.QueryEscape("https://signoz.example.com/base") + "&platform="

	for query, want := range map[string][]string{
		"docker":                                         {"127.0.0.1:4317:4317", "SIGNOZ_COLLECTOR_ROLE=standalone", "10001"},
		"docker&access=network&grpcPort=9":               {`"9:4317"`},
		"docker&access=network&syslogPort=54526":         {`"54526:54526/udp"`},
		"docker&access=containers&host=true":             {"/:/hostfs:ro", `user: "0:0"`},
		"linux&access=network&httpPort=9":                {"SIGNOZ_OTLP_HOST=0.0.0.0", "SIGNOZ_OTLP_HTTP_PORT=9"},
		"linux&role=machine":                             {"SIGNOZ_OTLP_HOST=127.0.0.1", "SIGNOZ_COLLECTOR_ROLE=machine", "wss://signoz.example.com/base/api/v1/collectors/opamp", "http://signoz:4318/v1/logs"},
		"windows":                                        {"signoz.collector.role: 'standalone'", "SIGNOZ_OTLP_HOST: '127.0.0.1'", "SIGNOZ_OTLP_GRPC_PORT: '4317'"},
		"kubernetes&replicas=3":                          {"replicas: 3", "value: gateway", "value: node", "value: cluster", "signoz.io/access: ", "endpoints"},
		"kubernetes&syslogPort=54526&syslogProtocol=tcp": {"signoz-collector-syslog", "app: signoz-collector-cluster", "port: 54526", "protocol: TCP", "containerPort: 54526"},
		"own": {"endpoint: http://signoz:4318\n"},
	} {
		t.Run(query, func(t *testing.T) {
			code, script := get(cluster.Token, base+query)
			require.Equal(t, http.StatusOK, code, script)
			for _, part := range append(want, cluster.Token) {
				assert.Contains(t, script, part)
			}
			assert.NotContains(t, script, "<no value>")
			switch platform, _, _ := strings.Cut(query, "&"); platform {
			case "docker", "linux":
				shell := exec.Command("bash", "-n")
				shell.Stdin = strings.NewReader(script)
				out, err := shell.CombinedOutput()
				assert.NoError(t, err, string(out))
			case "kubernetes", "own":
				decoder := yaml.NewDecoder(bytes.NewBufferString(script))
				for {
					var doc map[string]any
					if err := decoder.Decode(&doc); err == io.EOF {
						break
					} else {
						require.NoError(t, err)
					}
				}
			}
		})
	}

	for name, query := range map[string]string{
		"no platform":       "",
		"shell in a URL":    "platform=linux&url=" + url.QueryEscape("http://a/$(id)"),
		"quote in a URL":    "platform=windows&url=" + url.QueryEscape("http://a/'"),
		"role":              base + "linux&role=node",
		"port":              base + "docker&grpcPort=0",
		"access":            base + "docker&access=x",
		"containers":        base + "linux&access=containers",
		"bad syslog proto":  base + "docker&syslogPort=54526&syslogProtocol=sctp",
		"syslog otlp clash": base + "docker&syslogPort=4317&syslogProtocol=tcp",
	} {
		code, _ := get(cluster.Token, query)
		assert.Equal(t, http.StatusBadRequest, code, name)
	}
	code, message := get(empty.Token, base+"linux")
	assert.Equal(t, http.StatusBadRequest, code)
	assert.Contains(t, message, "no data address")
	code, _ = get("sgz_col_wrong", base+"linux")
	assert.Equal(t, http.StatusUnauthorized, code)

	// Syslog port exposure stays default-closed when syslogPort is omitted.
	code, defaultDocker := get(cluster.Token, base+"docker")
	require.Equal(t, http.StatusOK, code)
	assert.NotContains(t, defaultDocker, "/udp")
	assert.NotContains(t, defaultDocker, "/tcp")
	code, defaultK8s := get(cluster.Token, base+"kubernetes")
	require.Equal(t, http.StatusOK, code)
	assert.NotContains(t, defaultK8s, "signoz-collector-syslog")
}
