import uuid
from collections.abc import Callable
from http import HTTPStatus

import requests

from fixtures import types
from fixtures.auth import USER_ADMIN_EMAIL, USER_ADMIN_PASSWORD, create_active_user

CLUSTERS_BASE = "/api/v1/collectors/clusters"
SOURCES_BASE = "/api/v1/collectors/sources"
PIPELINES_BASE = "/api/v1/collectors/pipelines"
SECRETS_BASE = "/api/v1/collectors/secrets"
SETTINGS_BASE = "/api/v1/collectors/settings"


def _headers(token: str) -> dict[str, str]:
    return {"Authorization": f"Bearer {token}"}


def _unique(prefix: str) -> str:
    return f"{prefix}-{uuid.uuid4().hex[:8]}"


def test_cluster_crud_and_token_rotation(
    signoz: types.SigNoz,
    create_user_admin: types.Operation,  # pylint: disable=unused-argument
    get_token: Callable[[str, str], str],
) -> None:
    token = get_token(USER_ADMIN_EMAIL, USER_ADMIN_PASSWORD)
    base = signoz.self.host_configs["8080"]
    name = _unique("cluster")

    created = requests.post(
        base.get(CLUSTERS_BASE),
        json={"name": name, "dataEndpoint": "https://ingest.example.test:4317", "labels": {"env": "staging"}},
        headers=_headers(token),
        timeout=10,
    )
    assert created.status_code == HTTPStatus.CREATED, created.text
    cluster = created.json()["data"]
    cluster_id = cluster["id"]
    first_token = cluster["token"]
    assert first_token

    try:
        listed = requests.get(base.get(CLUSTERS_BASE), headers=_headers(token), timeout=10)
        assert listed.status_code == HTTPStatus.OK, listed.text
        names = [c["name"] for c in listed.json()["data"]]
        assert name in names

        # Token rotation returns a different bearer token and keeps cache-control no-store.
        rotated = requests.post(base.get(f"{CLUSTERS_BASE}/{cluster_id}/token"), headers=_headers(token), timeout=10)
        assert rotated.status_code == HTTPStatus.OK, rotated.text
        assert rotated.headers.get("Cache-Control") == "no-store"
        second_token = rotated.json()["data"]["token"]
        assert second_token and second_token != first_token

        # Rename cluster and update labels.
        renamed = _unique("cluster-renamed")
        updated = requests.put(
            base.get(f"{CLUSTERS_BASE}/{cluster_id}"),
            json={"name": renamed, "dataEndpoint": "https://ingest.example.test:4317", "labels": {"env": "prod", "tier": "edge"}},
            headers=_headers(token),
            timeout=10,
        )
        assert updated.status_code == HTTPStatus.OK, updated.text
        assert updated.json()["data"]["name"] == renamed
        assert updated.json()["data"]["labels"] == {"env": "prod", "tier": "edge"}
    finally:
        deleted = requests.delete(base.get(f"{CLUSTERS_BASE}/{cluster_id}"), headers=_headers(token), timeout=10)
        assert deleted.status_code == HTTPStatus.NO_CONTENT, deleted.text


def test_secrets_sources_pipelines_review_apply_and_restore(
    signoz: types.SigNoz,
    create_user_admin: types.Operation,  # pylint: disable=unused-argument
    get_token: Callable[[str, str], str],
) -> None:
    token = get_token(USER_ADMIN_EMAIL, USER_ADMIN_PASSWORD)
    base = signoz.self.host_configs["8080"]

    cluster_resp = requests.post(
        base.get(CLUSTERS_BASE),
        json={"name": _unique("fleet"), "dataEndpoint": "https://ingest.example.test:4317", "labels": {"env": "ci"}},
        headers=_headers(token),
        timeout=10,
    )
    assert cluster_resp.status_code == HTTPStatus.CREATED, cluster_resp.text
    cluster_id = cluster_resp.json()["data"]["id"]

    secret_id = ""
    source_ids: list[str] = []
    pipeline_ids: list[str] = []
    try:
        # 1. Create a UI secret and confirm plaintext is never returned by create/list/replace.
        secret_name = _unique("prom-token")
        secret_value = "plaintext-secret-must-never-leak-123"
        sec_resp = requests.post(
            base.get(SECRETS_BASE),
            json={"name": secret_name, "kind": "ui", "value": secret_value},
            headers=_headers(token),
            timeout=10,
        )
        assert sec_resp.status_code == HTTPStatus.CREATED, sec_resp.text
        assert secret_value not in sec_resp.text
        secret = sec_resp.json()["data"]
        secret_id = secret["id"]
        assert secret["hasValue"] is True

        replaced = requests.put(
            base.get(f"{SECRETS_BASE}/{secret_id}"),
            json={"value": "rotated-secret-must-never-leak-456"},
            headers=_headers(token),
            timeout=10,
        )
        assert replaced.status_code == HTTPStatus.OK, replaced.text
        assert "rotated-secret-must-never-leak-456" not in replaced.text

        # 2. Create Prometheus source with CA, scrapeTimeout, dotted labels, per-target labels & bearer secret.
        prom_resp = requests.post(
            base.get(SOURCES_BASE),
            json={
                "kind": "prometheus",
                "name": _unique("prom-static"),
                "enabled": True,
                "clusterIds": [cluster_id],
                "spec": {
                    "targets": ["metrics-a.internal:9090", "metrics-b.internal:9090"],
                    "metricsPath": "/metrics",
                    "scheme": "https",
                    "scrapeInterval": "30s",
                    "scrapeTimeout": "10s",
                    "authKind": "bearer",
                    "secretName": secret_name,
                    "caFile": "/etc/signoz-secrets/custom-ca.pem",
                    "insecureSkipVerify": False,
                    "labels": {"db.cluster.name": "core"},
                    "targetLabels": {"metrics-a.internal:9090": {"node.role": "primary"}},
                },
            },
            headers=_headers(token),
            timeout=10,
        )
        assert prom_resp.status_code == HTTPStatus.CREATED, prom_resp.text
        prom = prom_resp.json()["data"]
        source_ids.append(prom["id"])
        assert "scrape_timeout: 10s" in prom["yaml"]
        assert "ca_file: /etc/signoz-secrets/custom-ca.pem" in prom["yaml"]
        assert "db.cluster.name" in prom["yaml"]
        assert "node.role" in prom["yaml"]

        # Secret cannot be deleted while referenced by a source.
        blocked_del = requests.delete(base.get(f"{SECRETS_BASE}/{secret_id}"), headers=_headers(token), timeout=10)
        assert blocked_del.status_code in (HTTPStatus.BAD_REQUEST, HTTPStatus.CONFLICT), blocked_del.text

        # 3. Create Prometheus Kubernetes pod discovery source, Redis source, and PostgreSQL source with DB filters.
        k8s_resp = requests.post(
            base.get(SOURCES_BASE),
            json={
                "kind": "prometheus",
                "name": _unique("prom-k8s"),
                "enabled": True,
                "clusterIds": [cluster_id],
                "spec": {
                    "scheme": "http",
                    "metricsPath": "/metrics",
                    "scrapeInterval": "30s",
                    "authKind": "none",
                    "kubernetesPods": {"namespaces": ["prod"], "labelSelector": "app=api", "port": "9090"},
                },
            },
            headers=_headers(token),
            timeout=10,
        )
        assert k8s_resp.status_code == HTTPStatus.CREATED, k8s_resp.text
        source_ids.append(k8s_resp.json()["data"]["id"])
        assert "kubernetes_sd_configs" in k8s_resp.json()["data"]["yaml"]

        pg_resp = requests.post(
            base.get(SOURCES_BASE),
            json={
                "kind": "postgresql",
                "name": _unique("pg-filtered"),
                "enabled": True,
                "clusterIds": [cluster_id],
                "spec": {
                    "targets": ["pg.internal:5432"],
                    "scrapeInterval": "60s",
                    "tls": True,
                    "caFile": "/etc/signoz-secrets/db-ca.pem",
                    "username": "monitor",
                    "secretName": secret_name,
                    "databases": ["app_db"],
                    "excludeDatabases": ["template0"],
                },
            },
            headers=_headers(token),
            timeout=10,
        )
        assert pg_resp.status_code == HTTPStatus.CREATED, pg_resp.text
        source_ids.append(pg_resp.json()["data"]["id"])
        assert "databases:" in pg_resp.json()["data"]["yaml"]
        assert "exclude_databases:" in pg_resp.json()["data"]["yaml"]

        redis_resp = requests.post(
            base.get(SOURCES_BASE),
            json={
                "kind": "redis",
                "name": _unique("redis-primary"),
                "enabled": True,
                "clusterIds": [cluster_id],
                "spec": {"targets": ["redis.internal:6379"], "scrapeInterval": "60s"},
            },
            headers=_headers(token),
            timeout=10,
        )
        assert redis_resp.status_code == HTTPStatus.CREATED, redis_resp.text
        source_ids.append(redis_resp.json()["data"]["id"])
        assert "server.address" in redis_resp.json()["data"]["yaml"]
        assert "server.port" in redis_resp.json()["data"]["yaml"]

        # 4. Create Logs, Metrics, and Traces pipelines, switch & reorder.
        for signal, step in (
            ("logs", {"type": "set", "fields": [{"to": "attributes.env", "value": "ci"}]}),
            ("metrics", {"type": "set", "fields": [{"to": "attributes.team", "value": "platform"}]}),
            ("traces", {"type": "remove", "fields": [{"from": "attributes.debug_token"}]}),
        ):
            p_resp = requests.post(
                base.get(PIPELINES_BASE),
                json={
                    "name": _unique(f"pipe-{signal}"),
                    "signal": signal,
                    "enabled": True,
                    "clusterIds": [cluster_id],
                    "spec": {"steps": [step]},
                },
                headers=_headers(token),
                timeout=10,
            )
            assert p_resp.status_code == HTTPStatus.CREATED, p_resp.text
            pipeline_ids.append(p_resp.json()["data"]["id"])

        # Switch first pipeline off and back on.
        sw = requests.patch(base.get(f"{PIPELINES_BASE}/{pipeline_ids[0]}"), json={"enabled": False}, headers=_headers(token), timeout=10)
        assert sw.status_code == HTTPStatus.OK and sw.json()["data"]["enabled"] is False
        sw_on = requests.patch(base.get(f"{PIPELINES_BASE}/{pipeline_ids[0]}"), json={"enabled": True}, headers=_headers(token), timeout=10)
        assert sw_on.status_code == HTTPStatus.OK and sw_on.json()["data"]["enabled"] is True

        # 5. Review changes (includes before/after YAML and bounded batch processor defaults) and Apply.
        changes_resp = requests.get(base.get(f"{CLUSTERS_BASE}/{cluster_id}/changes"), headers=_headers(token), timeout=10)
        assert changes_resp.status_code == HTTPStatus.OK, changes_resp.text
        changes = changes_resp.json()["data"]
        assert changes["revision"]
        assert changes["toYaml"]
        assert "send_batch_size: 8192" in changes["toYaml"]
        assert "send_batch_max_size: 10000" in changes["toYaml"]

        apply_resp = requests.post(
            base.get(f"{CLUSTERS_BASE}/{cluster_id}/apply"),
            params={"revision": changes["revision"]},
            headers=_headers(token),
            timeout=15,
        )
        assert apply_resp.status_code == HTTPStatus.CREATED, apply_resp.text
        v1 = apply_resp.json()["data"]
        assert v1["version"] == 1

        # Secret should now report deployedBy for the applied cluster.
        sec_list = requests.get(base.get(SECRETS_BASE), headers=_headers(token), timeout=10)
        assert sec_list.status_code == HTTPStatus.OK, sec_list.text
        matching = [s for s in sec_list.json()["data"] if s["id"] == secret_id]
        assert len(matching) == 1
        assert len(matching[0].get("usedBy") or []) >= 2
        assert len(matching[0].get("deployedBy") or []) >= 1

        # Export settings YAML succeeds and omits secret plaintext.
        exported = requests.get(base.get(SETTINGS_BASE), headers=_headers(token), timeout=10)
        assert exported.status_code == HTTPStatus.OK, exported.text
        assert secret_value not in exported.text
        assert "rotated-secret-must-never-leak-456" not in exported.text

        # Versions list returns v1; creating v2 after toggling a source allows restoring v1.
        upd_src = requests.put(
            base.get(f"{SOURCES_BASE}/{source_ids[0]}"),
            json={
                "name": prom["name"],
                "enabled": False,
                "clusterIds": [cluster_id],
                "spec": prom["spec"],
            },
            headers=_headers(token),
            timeout=10,
        )
        assert upd_src.status_code == HTTPStatus.OK, upd_src.text
        apply_v2 = requests.post(base.get(f"{CLUSTERS_BASE}/{cluster_id}/apply"), headers=_headers(token), timeout=15)
        assert apply_v2.status_code == HTTPStatus.CREATED, apply_v2.text
        assert apply_v2.json()["data"]["version"] == 2

        restore = requests.post(
            base.get(f"{CLUSTERS_BASE}/{cluster_id}/versions"),
            json={"version": 1},
            headers=_headers(token),
            timeout=15,
        )
        assert restore.status_code == HTTPStatus.CREATED, restore.text
        assert restore.json()["data"]["version"] == 3
    finally:
        for pid in pipeline_ids:
            requests.delete(base.get(f"{PIPELINES_BASE}/{pid}"), headers=_headers(token), timeout=10)
        for sid in source_ids:
            requests.delete(base.get(f"{SOURCES_BASE}/{sid}"), headers=_headers(token), timeout=10)
        requests.delete(base.get(f"{CLUSTERS_BASE}/{cluster_id}"), headers=_headers(token), timeout=10)
        if secret_id:
            requests.delete(base.get(f"{SECRETS_BASE}/{secret_id}"), headers=_headers(token), timeout=10)


def test_viewer_is_read_only_and_cannot_see_yaml_or_secrets(
    signoz: types.SigNoz,
    create_user_admin: types.Operation,  # pylint: disable=unused-argument
    get_token: Callable[[str, str], str],
) -> None:
    admin_token = get_token(USER_ADMIN_EMAIL, USER_ADMIN_PASSWORD)
    base = signoz.self.host_configs["8080"]

    viewer_email = f"viewer-{uuid.uuid4().hex[:8]}@integration.test"
    viewer_password = "password123Z$"
    viewer_id = create_active_user(signoz, admin_token, viewer_email, "signoz-viewer", viewer_password, name="Fleet Viewer")
    viewer_token = get_token(viewer_email, viewer_password)

    cluster_resp = requests.post(
        base.get(CLUSTERS_BASE),
        json={"name": _unique("rbac-cluster"), "dataEndpoint": "https://ingest.example.test:4317", "labels": {}},
        headers=_headers(admin_token),
        timeout=10,
    )
    assert cluster_resp.status_code == HTTPStatus.CREATED, cluster_resp.text
    cluster_id = cluster_resp.json()["data"]["id"]

    source_resp = requests.post(
        base.get(SOURCES_BASE),
        json={
            "kind": "host_metrics",
            "name": _unique("rbac-host"),
            "enabled": True,
            "clusterIds": [cluster_id],
            "spec": {"scrapeInterval": "60s"},
        },
        headers=_headers(admin_token),
        timeout=10,
    )
    assert source_resp.status_code == HTTPStatus.CREATED, source_resp.text
    source_id = source_resp.json()["data"]["id"]

    try:
        # Viewer can list clusters and sources, but rendered YAML is stripped.
        list_clusters = requests.get(base.get(CLUSTERS_BASE), headers=_headers(viewer_token), timeout=10)
        assert list_clusters.status_code == HTTPStatus.OK, list_clusters.text

        list_sources = requests.get(base.get(SOURCES_BASE), headers=_headers(viewer_token), timeout=10)
        assert list_sources.status_code == HTTPStatus.OK, list_sources.text
        for src in list_sources.json()["data"]:
            assert not src.get("yaml"), "Viewer must not receive rendered source YAML"

        # Viewer cannot list secrets or mutate clusters/sources/pipelines/apply.
        assert requests.get(base.get(SECRETS_BASE), headers=_headers(viewer_token), timeout=10).status_code == HTTPStatus.FORBIDDEN
        assert (
            requests.post(
                base.get(CLUSTERS_BASE),
                json={"name": _unique("denied"), "dataEndpoint": "https://ingest.example.test:4317", "labels": {}},
                headers=_headers(viewer_token),
                timeout=10,
            ).status_code
            == HTTPStatus.FORBIDDEN
        )
        assert requests.post(base.get(f"{CLUSTERS_BASE}/{cluster_id}/apply"), headers=_headers(viewer_token), timeout=10).status_code == HTTPStatus.FORBIDDEN
        assert requests.delete(base.get(f"{CLUSTERS_BASE}/{cluster_id}"), headers=_headers(viewer_token), timeout=10).status_code == HTTPStatus.FORBIDDEN
    finally:
        requests.delete(base.get(f"{SOURCES_BASE}/{source_id}"), headers=_headers(admin_token), timeout=10)
        requests.delete(base.get(f"{CLUSTERS_BASE}/{cluster_id}"), headers=_headers(admin_token), timeout=10)
        requests.delete(base.get(f"/api/v2/users/{viewer_id}"), headers=_headers(admin_token), timeout=10)
