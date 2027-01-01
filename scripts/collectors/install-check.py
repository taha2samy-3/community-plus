"""Runs the install command from the UI against a real server.

Usage: install-check.py <server-binary>

Passes when the collector connects, scrapes a target that needs a secret, and
puts its cluster labels on that metric and on a metric, a log and a trace that
were sent to it. Saved pipelines must drop a metric and logs, redact an attribute and hide data in a log, and
settings that fail must be sent only once.
"""

import http.server
import json
import os
import pathlib
import sqlite3
import subprocess
import sys
import tempfile
import threading
import time
import urllib.error
import urllib.request

ROOT = pathlib.Path(__file__).resolve().parents[2]
UI = ROOT / "frontend/src/pages/Settings/Collectors/installCommand.ts"
CONTRIB = "otel/opentelemetry-collector-contrib:0.167.0"
HOST = "172.17.0.1"
SERVER = f"http://{HOST}:8080"
EMAIL, PASSWORD = "admin@example.com", "Test-Passw0rd-1234"
SECRET = "check-secret"
TARGET_PORT = 9109
SINK = """
receivers: {otlp: {protocols: {http: {endpoint: 0.0.0.0:4318}}}}
exporters: {debug: {verbosity: detailed}}
service:
  pipelines:
    metrics: {receivers: [otlp], exporters: [debug]}
    logs: {receivers: [otlp], exporters: [debug]}
    traces: {receivers: [otlp], exporters: [debug]}
"""

token = None


def call(method, url, body=None):
    headers = {"Content-Type": "application/json"}
    if token:
        headers["Authorization"] = f"Bearer {token}"
    data = None if body is None else json.dumps(body).encode()
    request = urllib.request.Request(url, method=method, data=data, headers=headers)
    with urllib.request.urlopen(request, timeout=10) as response:
        return json.loads(response.read() or b"{}").get("data")


def wait_for(what, check, seconds=90):
    deadline = time.monotonic() + seconds
    while time.monotonic() < deadline:
        try:
            if check():
                print("ok:", what, flush=True)
                return
        except (urllib.error.URLError, ConnectionError, TimeoutError):
            pass
        time.sleep(1)
    raise SystemExit(f"timed out: {what}")


class Target(http.server.BaseHTTPRequestHandler):
    def do_GET(self):
        allowed = self.headers.get("Authorization") == f"Bearer {SECRET}"
        self.send_response(200 if allowed else 401)
        self.send_header("Content-Type", "text/plain; version=0.0.4")
        self.end_headers()
        if allowed:
            self.wfile.write(b"# TYPE check_scraped gauge\ncheck_scraped 1\n")

    def log_message(self, *_):
        pass


def telemetry():
    now = str(time.time_ns())
    log = {
        "timeUnixNano": now,
        "body": {"stringValue": "check-log from hide-me@example.com"},
        "attributes": [
            {"key": "card", "value": {"intValue": "4111111111111111"}},
            {"key": "refresh_token", "value": {"stringValue": "must-not-leave"}},
            {"key": "k8s.cluster.name", "value": {"stringValue": "hide-me@example.com"}},
            {"key": "text", "value": {"stringValue": '{"password":"a; must-not-leave"}'}},
            {"key": "sampling.threshold", "value": {"stringValue": "threshold-of-the-app"}},
            {"key": "signoz.sampling.percent", "value": {"doubleValue": 0.0001}},
        ],
    }
    dropped_logs = [
        {"timeUnixNano": now, "body": {"stringValue": "dropped-log"}, "attributes": [{"key": "size", "value": value}]}
        for value in ({"intValue": "500"}, {"doubleValue": 500.5}, {"stringValue": "501"})
    ]
    json_logs = [
        {"timeUnixNano": now, "body": {"stringValue": json.dumps({"kind": kind, "text": text})}}
        for kind, text in (("noise", "dropped-log"), ("order", "json-log"))
    ]
    span = {
        "traceId": "5b8efff798038103d269b633813fc60c",
        "spanId": "eee19b7ec3c1b174",
        "name": "check-span",
        "attributes": [{"key": "user.email", "value": {"stringValue": "must-not-leave"}}],
        "startTimeUnixNano": now,
        "endTimeUnixNano": now,
    }
    metrics = [
        {"name": name, "gauge": {"dataPoints": [{"timeUnixNano": now, "asInt": "5"}]}}
        for name in ("dropped-metric", "check-metric")
    ]
    return {
        "logs": {"resourceLogs": [{"scopeLogs": [{"logRecords": [log, *dropped_logs, *json_logs]}]}]},
        "traces": {"resourceSpans": [{"scopeSpans": [{"spans": [span]}]}]},
        "metrics": {"resourceMetrics": [{"scopeMetrics": [{"metrics": metrics}]}]},
    }


def main():
    global token
    work = pathlib.Path(tempfile.mkdtemp())
    (work / "sink.yaml").write_text(SINK)
    env = os.environ | {
        "SIGNOZ_SQLSTORE_PROVIDER": "sqlite",
        "SIGNOZ_SQLSTORE_SQLITE_PATH": str(work / "signoz.db"),
        "SIGNOZ_WEB_ENABLED": "false",
        "SIGNOZ_ALERTMANAGER_PROVIDER": "signoz",
        "SIGNOZ_TOKENIZER_JWT_SECRET": "check",
        "SIGNOZ_TELEMETRYSTORE_CLICKHOUSE_DSN": "tcp://127.0.0.1:1",
        "SIGNOZ_COLLECTOR_SECRETS_KEY": os.urandom(32).hex(),
    }
    subprocess.run(
        ["docker", "run", "-d", "--name", "sink", "-p", "4319:4318", "-v", f"{work}/sink.yaml:/etc/sink.yaml:ro", CONTRIB, "--config", "/etc/sink.yaml"],
        check=True,
    )
    log = (work / "server.log").open("w")
    server = subprocess.Popen([sys.argv[1], "server"], env=env, cwd=work, stdout=log, stderr=log)
    target = http.server.ThreadingHTTPServer(("0.0.0.0", TARGET_PORT), Target)
    threading.Thread(target=target.serve_forever, daemon=True).start()
    project = work
    try:
        wait_for("server", lambda: call("GET", f"{SERVER}/api/v1/health") is None)
        call("POST", f"{SERVER}/api/v1/register", {"name": "Admin", "orgDisplayName": "Org", "orgName": "org", "email": EMAIL, "password": PASSWORD})
        org = call("GET", f"{SERVER}/api/v2/sessions/context?email={EMAIL}&ref={SERVER}")["orgs"][0]["id"]
        token = call("POST", f"{SERVER}/api/v2/sessions/email_password", {"email": EMAIL, "password": PASSWORD, "orgId": org})["accessToken"]

        api = f"{SERVER}/api/v1/collectors"
        cluster = call("POST", f"{api}/clusters", {"name": "check", "dataEndpoint": "http://host.docker.internal:4319", "labels": {"region": "eu"}})
        cluster_url = f"{api}/clusters/{cluster['id']}"
        call("POST", f"{cluster_url}/apply")

        args = {"clusterId": cluster["id"], "signozUrl": "http://host.docker.internal:8080", "token": cluster["token"], "otlpAccess": "machine", "grpcPort": 14317, "httpPort": 14318}
        script = f"import({json.dumps(str(UI))}).then((m) => console.log(m.buildInstallCommand({json.dumps(args)})))"
        command = subprocess.run(["node", "--experimental-strip-types", "--no-warnings", "-e", script], check=True, capture_output=True, text=True).stdout
        project = work / f"signoz-collector-{cluster['id'][-8:]}"
        subprocess.run(["bash", "-e", "-c", command], cwd=work, check=True)

        def applied(version):
            view = call("GET", cluster_url)
            return view["connectedCount"] == 1 and view["configVersion"] == version and view["configState"] == "applied"

        wait_for("first settings applied", lambda: applied(1))

        call("POST", f"{api}/secrets", {"name": "check-token", "kind": "ui", "fileName": "check-token", "value": SECRET})
        spec = {"targets": [f"{HOST}:{TARGET_PORT}"], "metricsPath": "/metrics", "scheme": "http", "scrapeInterval": "15s", "authKind": "bearer", "secretName": "check-token"}
        call("POST", f"{api}/sources", {"kind": "prometheus", "name": "target", "enabled": True, "clusterIds": [cluster["id"]], "spec": spec})
        for signal, rules in {
            "metrics": {"metricRules": [{"type": "drop_metric", "match": "^dropped"}]},
            "traces": {"traceRules": [{"type": "redact_attribute", "key": "user.email"}]},
            "logs": {
                "logRules": [
                    *({"type": "hide_data", "data": data} for data in ("email", "card", "secret")),
                    {"type": "drop_log", "attribute": "size", "attributeMin": 500},
                    {"type": "drop_log", "bodyMatch": "^check", "attribute": "region", "attributeMatch": "^us$"},
                    {"type": "keep_log", "attribute": "region", "attributeMatch": "^eu$"},
                    {"type": "parse_json", "bodyMatch": "^{"},
                    {"type": "drop_log", "attribute": "kind", "attributeMatch": "^noise$"},
                    {"type": "rename_attribute", "key": "kind", "target": "event.kind"},
                    {"type": "drop_log", "attribute": "kind"},
                    {"type": "sample_log", "samplePercent": 99.999},
                ]
            },
        }.items():
            call("POST", f"{api}/pipelines", {"signal": signal, "name": "check", "enabled": True, "allClusters": True, **rules})
        call("POST", f"{cluster_url}/apply")
        wait_for("settings with a new secret and pipelines applied", lambda: applied(2))
        for signal in ("metrics", "traces", "logs"):
            state = call("GET", f"{api}/pipelines?signal={signal}")[0]["clusters"][0]["state"]
            if state != "applied":
                raise SystemExit(f"{signal} pipeline is {state}")

        for signal, body in telemetry().items():
            wait_for(f"{signal} accepted", lambda s=signal, b=body: call("POST", f"http://127.0.0.1:14318/v1/{s}", b) is None)

        def labelled():
            out = subprocess.run(["docker", "logs", "sink"], capture_output=True, text=True).stderr
            for name in ("check-log", "check-span", "check-metric", "check_scraped"):
                before = out.split(name)[0] if name in out else ""
                resource = before[before.rfind("Resource SchemaURL"):]
                if not before or "k8s.cluster.name: Str(check)" not in resource or "region: Str(eu)" not in resource:
                    return False
            return True

        wait_for("labels on the metrics, log and trace", labelled, 60)
        out = subprocess.run(["docker", "logs", "sink"], capture_output=True, text=True).stderr
        left = [text for text in ("dropped-metric", "dropped-log", "must-not-leave", "hide-me", "4111111111111111", "signoz.sampling.saved", "signoz.sampling.id") if text in out]
        missing = [text for text in ("[REDACTED]", "threshold-of-the-app", "signoz.sampling.percent: Double(0.0001)", "event.kind: Str(order)") if text not in out]
        if left or missing:
            raise SystemExit(f"the pipelines did not change the data: {left} left, {missing} missing")
        print("ok: pipelines", flush=True)

        call("POST", f"{api}/sources", {"kind": "prometheus", "name": "broken", "enabled": True, "clusterIds": [cluster["id"]], "spec": spec | {"targets": ["broken:1"]}})
        # The server rejects every setting that is known to stop a collector.
        with sqlite3.connect(work / "signoz.db") as db:
            db.execute("UPDATE collector_source SET spec = replace(spec, 'broken:1', 'http://broken/')")
        call("POST", f"{cluster_url}/apply")
        wait_for("broken settings failed", lambda: call("GET", cluster_url)["configState"] == "failed")
        wait_for("collector works again", lambda: call("GET", cluster_url)["state"] == "connected")
        for _ in range(20):
            view = call("GET", cluster_url)
            if (view["configState"], view["state"]) != ("failed", "connected"):
                raise SystemExit(f"settings are {view['configState']} and the collector is {view['state']} after a rollback")
            time.sleep(0.5)
        print("ok: broken settings are sent once", flush=True)
    except BaseException:
        subprocess.run(["docker", "compose", "logs", "--tail", "60"], cwd=project if project.exists() else work)
        subprocess.run(["docker", "logs", "--tail", "60", "sink"])
        subprocess.run(["tail", "-n", "20", str(work / "server.log")])
        raise
    finally:
        server.terminate()


if __name__ == "__main__":
    main()
