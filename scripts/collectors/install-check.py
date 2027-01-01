"""Runs the install commands of SigNoz against a real server.

Usage: install-check.py <server-binary> [docker|linux|windows|kubernetes]

docker passes when the collector connects, scrapes a target that needs a secret, and
puts its cluster labels on that metric and on a metric, a log and a trace that
were sent to it. Saved pipelines must drop a metric and logs, redact an attribute and hide
data in a log, and settings that fail must be sent only once.

The others pass when every collector applies its settings, and the numbers and the logs of
the machine, its name and a metric that needs a secret arrive.
"""

import gzip
import http.server
import json
import os
import pathlib
import socket
import sqlite3
import subprocess
import sys
import tempfile
import threading
import time
import urllib.error
import urllib.parse
import urllib.request

ROOT = pathlib.Path(__file__).resolve().parents[2]
CONTRIB = "otel/opentelemetry-collector-contrib:0.167.0"
PLATFORM = sys.argv[2] if len(sys.argv) > 2 else "docker"
HOST = "172.17.0.1" if PLATFORM in ("docker", "kubernetes") else "127.0.0.1"
SERVER = f"http://{HOST}:8080"
EMAIL, PASSWORD = "admin@example.com", "Test-Passw0rd-1234"
SECRET = "check-secret"
TARGET_PORT = 9109
SINK_PORT = 4319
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
    try:
        with urllib.request.urlopen(request, timeout=10) as response:
            return json.loads(response.read() or b"{}").get("data")
    except urllib.error.HTTPError as error:
        error.msg = f"{error.msg}: {error.read().decode(errors='replace')}"
        raise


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


received = []


class Sink(http.server.BaseHTTPRequestHandler):
    """Keeps what collectors send. Strings are plain in protobuf, so they can be found."""

    def do_POST(self):
        body = self.rfile.read(int(self.headers["Content-Length"]))
        if self.headers.get("Content-Encoding") == "gzip":
            body = gzip.decompress(body)
        received.append(body)
        self.send_response(200)
        self.send_header("Content-Type", "application/x-protobuf")
        self.send_header("Content-Length", "0")
        self.end_headers()

    def log_message(self, *_):
        pass


def serve(port, handler):
    server = http.server.ThreadingHTTPServer(("0.0.0.0", port), handler)
    threading.Thread(target=server.serve_forever, daemon=True).start()


def install_command(cluster, url, **options):
    query = urllib.parse.urlencode({"platform": PLATFORM, "url": url, **options})
    address = f"{SERVER}/api/v1/collectors/opamp/install?{query}"
    header = f"Bearer {cluster['token']}"
    if PLATFORM == "windows":
        return ["powershell", "-NoProfile", "-Command", f"iex (irm -Headers @{{Authorization='{header}'}} '{address}')"]
    run = {"docker": "sh", "linux": "sudo sh", "kubernetes": "kubectl apply -f -"}[PLATFORM]
    return ["bash", "-o", "pipefail", "-c", f"curl -fsSL -H 'Authorization: {header}' '{address}' | {run}"]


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


def check_docker(work):
    (work / "sink.yaml").write_text(SINK)
    subprocess.run(
        ["docker", "run", "-d", "--name", "sink", "-p", f"{SINK_PORT}:4318", "-v", f"{work}/sink.yaml:/etc/sink.yaml:ro", CONTRIB, "--config", "/etc/sink.yaml"],
        check=True,
    )
    api = f"{SERVER}/api/v1/collectors"
    cluster = call("POST", f"{api}/clusters", {"name": "check", "dataEndpoint": "http://host.docker.internal:4319", "labels": {"region": "eu"}})
    cluster_url = f"{api}/clusters/{cluster['id']}"
    call("POST", f"{cluster_url}/apply")

    command = install_command(cluster, "http://host.docker.internal:8080", grpcPort=14317, httpPort=14318)
    subprocess.run(command, cwd=work, check=True)

    def applied(version):
        view = call("GET", cluster_url)
        return view["connectedCount"] == 1 and view["configVersion"] == version and view["configState"] == "applied"

    wait_for("first settings applied", lambda: applied(1))

    call("POST", f"{api}/secrets", {"name": "check-token", "kind": "ui", "fileName": "check-token", "value": SECRET})
    spec = {"targets": [f"{HOST}:{TARGET_PORT}"], "metricsPath": "/metrics", "scheme": "http", "scrapeInterval": "15s", "authKind": "bearer", "secretName": "check-token"}
    call("POST", f"{api}/sources", {"kind": "prometheus", "name": "target", "enabled": True, "clusterIds": [cluster["id"]], "spec": spec})
    for signal, steps in {
        "metrics": [{"type": "drop", "where": "metric_name LIKE 'dropped%'"}],
        "traces": [{"type": "set", "fields": [{"to": "user.email", "value": "[REDACTED]", "ifExists": "only"}]}],
        "logs": [
            {"type": "mask", "data": ["email", "card", "secret"]},
            {"type": "drop", "where": "size >= 500"},
            {"type": "drop", "where": "body LIKE 'check%' AND region = 'us'"},
            {"type": "keep", "where": "region = 'eu'"},
            {"type": "parse", "where": "body LIKE '{%'", "format": "json"},
            {"type": "drop", "where": "kind = 'noise'"},
            {"type": "rename", "fields": [{"from": "kind", "to": "event.kind"}]},
            {"type": "drop", "where": "kind EXISTS"},
            {"type": "sample", "percent": 99.999},
        ],
    }.items():
        call("POST", f"{api}/pipelines", {"signal": signal, "name": "check", "enabled": True, "allClusters": True, "steps": steps})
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


def check_machine(work):
    serve(SINK_PORT, Sink)
    api = f"{SERVER}/api/v1/collectors"
    cluster = call("POST", f"{api}/clusters", {"name": "check", "dataEndpoint": f"http://{HOST}:{SINK_PORT}", "labels": {"region": "eu"}})
    cluster_url = f"{api}/clusters/{cluster['id']}"
    call("POST", f"{api}/secrets", {"name": "check-token", "kind": "ui", "fileName": "check-token", "value": SECRET})
    scrape = {"targets": [f"{HOST}:{TARGET_PORT}"], "metricsPath": "/metrics", "scheme": "http", "scrapeInterval": "15s", "authKind": "bearer", "secretName": "check-token"}
    sources = {"prometheus": scrape, "host_metrics": {"scrapeInterval": "10s"}}
    wanted = [b"check_scraped", b"system.cpu.time", b"check-log", b"host.name", b"k8s.cluster.name", b"region"]
    collectors = 1
    log_file = work / "app.log"
    if PLATFORM == "kubernetes":
        sources |= {"kubernetes_logs": {}, "kubernetes_metrics": {"scrapeInterval": "10s"}, "kubernetes_cluster_metrics": {"scrapeInterval": "10s"}, "kubernetes_events": {}}
        wanted += [b"k8s.pod.cpu.time", b"k8s.deployment.available", b"k8s.pod.name", b"k8s.namespace.name"]
        # Two gateways, one for the cluster, and one on the only node.
        collectors = 4
    else:
        sources["log_files"] = {"paths": [str(log_file)], "fromStart": True}
        log_file.write_text("check-log\n")
        for folder in (work, log_file):
            folder.chmod(0o755)
    if PLATFORM == "windows":
        sources["windows_events"] = {"channels": ["Application"]}
    for kind, spec in sources.items():
        call("POST", f"{api}/sources", {"kind": kind, "name": kind.replace("_", "-"), "enabled": True, "clusterIds": [cluster["id"]], "spec": spec})
    call("POST", f"{cluster_url}/apply")
    subprocess.run(install_command(cluster, SERVER, grpcPort=14317, httpPort=14318), check=True, cwd=work)
    if PLATFORM == "kubernetes":
        subprocess.run(["kubectl", "run", "check", "--image=busybox:1.37", "--", "sh", "-c", "while sleep 2; do echo check-log; done"], check=True)

    def applied():
        view = call("GET", cluster_url)
        return view["connectedCount"] == collectors and view["configState"] == "applied"

    wait_for(f"settings applied by {collectors}", applied, 240)
    for text in wanted:
        wait_for(f"{text.decode()} arrived", lambda t=text: any(t in body for body in received), 120)
    if PLATFORM != "kubernetes":
        call("POST", "http://127.0.0.1:14318/v1/logs", telemetry()["logs"])
        with socket.socket(socket.AF_INET, socket.SOCK_DGRAM) as probe:
            probe.connect(("192.0.2.1", 9))
            address = probe.getsockname()[0]
        try:
            socket.create_connection((address, 14318), timeout=5).close()
        except OSError:
            print("ok: only this machine can send data", flush=True)
        else:
            raise SystemExit(f"{address}:14318 is open for other machines")
    for collector in call("GET", cluster_url)["collectors"]:
        print("collector", collector["details"], flush=True)


def main():
    global token
    work = pathlib.Path(tempfile.mkdtemp())
    env = os.environ | {
        "SIGNOZ_SQLSTORE_PROVIDER": "sqlite",
        "SIGNOZ_SQLSTORE_SQLITE_PATH": str(work / "signoz.db"),
        "SIGNOZ_WEB_ENABLED": "false",
        "SIGNOZ_ALERTMANAGER_PROVIDER": "signoz",
        "SIGNOZ_TOKENIZER_JWT_SECRET": "check",
        "SIGNOZ_TELEMETRYSTORE_CLICKHOUSE_DSN": "tcp://127.0.0.1:1",
        "SIGNOZ_COLLECTOR_SECRETS_KEY": os.urandom(32).hex(),
    }
    log = (work / "server.log").open("w")
    server = subprocess.Popen([sys.argv[1], "server"], env=env, cwd=work, stdout=log, stderr=log)
    serve(TARGET_PORT, Target)
    try:
        wait_for("server", lambda: call("GET", f"{SERVER}/api/v1/health") is None)
        call("POST", f"{SERVER}/api/v1/register", {"name": "Admin", "orgDisplayName": "Org", "orgName": "org", "email": EMAIL, "password": PASSWORD})
        org = call("GET", f"{SERVER}/api/v2/sessions/context?email={EMAIL}&ref={SERVER}")["orgs"][0]["id"]
        token = call("POST", f"{SERVER}/api/v2/sessions/email_password", {"email": EMAIL, "password": PASSWORD, "orgId": org})["accessToken"]
        (check_docker if PLATFORM == "docker" else check_machine)(work)
    except BaseException:
        print("".join((work / "server.log").read_text().splitlines(keepends=True)[-20:]))
        for command in {
            "docker": ["docker logs --tail 60 sink", "docker ps -aq --filter name=signoz-collector | xargs -n 1 docker logs --tail 60"],
            "linux": ["sudo journalctl -u signoz-collector --no-pager -n 60", "sudo tail -n 40 /var/lib/signoz-collector/agent.log"],
            "windows": ["Get-Service signoz-collector", "Get-Content -Tail 40 'C:\\ProgramData\\SigNoz Collector\\agent.log'"],
            "kubernetes": ["kubectl get pods -A", "kubectl describe pods -n signoz-collector | tail -n 60", "kubectl logs -n signoz-collector --prefix --tail 30 -l 'app in (signoz-collector-node,signoz-collector-gateway,signoz-collector-cluster)'"],
        }[PLATFORM]:
            subprocess.run(["powershell", "-NoProfile", "-Command", command] if PLATFORM == "windows" else ["bash", "-c", command])
        raise
    finally:
        server.terminate()


if __name__ == "__main__":
    main()
