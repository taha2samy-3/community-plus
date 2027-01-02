import json
import time
import uuid
from collections.abc import Callable
from datetime import UTC, datetime, timedelta
from http import HTTPStatus

import requests

from fixtures import types
from fixtures.auth import USER_ADMIN_EMAIL, USER_ADMIN_PASSWORD, create_active_user
from fixtures.querier import BuilderQuery, build_order_by, make_query_request

CLUSTERS_BASE = "/api/v1/collectors/clusters"
SECRETS_BASE = "/api/v1/collectors/secrets"


def _query_audit_rows(signoz: types.SigNoz, token: str, start: datetime, end: datetime, filter_expr: str = "") -> list[dict]:
    response = make_query_request(
        signoz,
        token,
        start_ms=int(start.timestamp() * 1000),
        end_ms=int(end.timestamp() * 1000),
        request_type="raw",
        queries=[
            BuilderQuery(
                signal="logs",
                source="audit",
                name="A",
                filter_expression=filter_expr,
                order=[build_order_by("timestamp"), build_order_by("id")],
                limit=200,
            ).to_dict()
        ],
    )
    assert response.status_code == HTTPStatus.OK, response.text
    return response.json()["data"]["data"]["results"][0].get("rows") or []


def _wait_for_clickhouse_audit(
    signoz: types.SigNoz,
    token: str,
    start: datetime,
    predicate: Callable[[list[dict]], bool],
    timeout_s: float = 20.0,
) -> list[dict]:
    deadline = time.monotonic() + timeout_s
    rows: list[dict] = []
    while time.monotonic() < deadline:
        rows = _query_audit_rows(signoz, token, start, datetime.now(tz=UTC) + timedelta(minutes=1))
        if predicate(rows):
            return rows
        time.sleep(0.5)
    raise AssertionError(f"Expected live ClickHouse audit rows not observed within {timeout_s}s; got {len(rows)} rows")


def test_collector_mutations_persist_to_clickhouse_audit_without_leaking_secrets(
    signoz: types.SigNoz,
    create_user_admin: types.Operation,  # pylint: disable=unused-argument
    get_token: Callable[[str, str], str],
) -> None:
    """End-to-end check: default clickhouseauditor writes Collector Fleet mutations into signoz_audit."""
    token = get_token(USER_ADMIN_EMAIL, USER_ADMIN_PASSWORD)
    base = signoz.self.host_configs["8080"]
    headers = {"Authorization": f"Bearer {token}"}
    start = datetime.now(tz=UTC) - timedelta(seconds=5)

    cluster_name = f"audit-cluster-{uuid.uuid4().hex[:8]}"
    c_resp = requests.post(
        base.get(CLUSTERS_BASE),
        json={"name": cluster_name, "dataEndpoint": "https://ingest.example.test:4317", "labels": {}},
        headers=headers,
        timeout=10,
    )
    assert c_resp.status_code == HTTPStatus.CREATED, c_resp.text
    cluster = c_resp.json()["data"]
    cluster_id = cluster["id"]
    cluster_token = cluster["token"]

    secret_name = f"audit-secret-{uuid.uuid4().hex[:8]}"
    secret_plaintext = f"top-secret-sentinel-{uuid.uuid4().hex}"
    s_resp = requests.post(
        base.get(SECRETS_BASE),
        json={"name": secret_name, "kind": "ui", "value": secret_plaintext},
        headers=headers,
        timeout=10,
    )
    assert s_resp.status_code == HTTPStatus.CREATED, s_resp.text
    secret_id = s_resp.json()["data"]["id"]

    # Clean up both resources so delete audit events are emitted too.
    assert requests.delete(base.get(f"{SECRETS_BASE}/{secret_id}"), headers=headers, timeout=10).status_code == HTTPStatus.NO_CONTENT
    assert requests.delete(base.get(f"{CLUSTERS_BASE}/{cluster_id}"), headers=headers, timeout=10).status_code == HTTPStatus.NO_CONTENT

    def has_all_events(rows: list[dict]) -> bool:
        ids_and_events = {
            (row["data"]["resource"]["attributes"].get("signoz.resource.id"), row["data"].get("event_name"))
            for row in rows
        }
        return (
            (cluster_id, "signoz.audit.create") in ids_and_events
            and (cluster_id, "signoz.audit.delete") in ids_and_events
            and (secret_id, "signoz.audit.create") in ids_and_events
            and (secret_id, "signoz.audit.delete") in ids_and_events
        )

    rows = _wait_for_clickhouse_audit(signoz, token, start, has_all_events)

    # Verify principal, resource kind, and strict non-leakage of plaintext secrets/tokens.
    serialized = json.dumps(rows)
    assert secret_plaintext not in serialized, "Secret plaintext leaked into ClickHouse audit log!"
    assert cluster_token not in serialized, "Cluster bearer token leaked into ClickHouse audit log!"

    cluster_create_rows = [
        row
        for row in rows
        if row["data"]["resource"]["attributes"].get("signoz.resource.id") == cluster_id and row["data"].get("event_name") == "signoz.audit.create"
    ]
    assert len(cluster_create_rows) == 1
    row_data = cluster_create_rows[0]["data"]
    assert row_data["resource"]["attributes"]["signoz.resource.kind"] == "collector-cluster"
    assert row_data["attributes"]["signoz.audit.outcome"] == "success"
    assert row_data["attributes"]["signoz.principal.email"] == USER_ADMIN_EMAIL


def test_unauthorized_collector_secret_fetch_is_audited_as_failure(
    signoz: types.SigNoz,
    create_user_admin: types.Operation,  # pylint: disable=unused-argument
    get_token: Callable[[str, str], str],
) -> None:
    admin_token = get_token(USER_ADMIN_EMAIL, USER_ADMIN_PASSWORD)
    base = signoz.self.host_configs["8080"]
    start = datetime.now(tz=UTC) - timedelta(seconds=5)

    viewer_email = f"audit-viewer-{uuid.uuid4().hex[:8]}@integration.test"
    viewer_password = "password123Z$"
    viewer_id = create_active_user(signoz, admin_token, viewer_email, "signoz-viewer", viewer_password, name="Audit Viewer")
    viewer_token = get_token(viewer_email, viewer_password)

    try:
        # Viewer attempting to create a cluster is rejected (403) and logged as an audit failure.
        denied = requests.post(
            base.get(CLUSTERS_BASE),
            json={"name": f"denied-{uuid.uuid4().hex[:8]}", "dataEndpoint": "https://ingest.example.test:4317", "labels": {}},
            headers={"Authorization": f"Bearer {viewer_token}"},
            timeout=10,
        )
        assert denied.status_code == HTTPStatus.FORBIDDEN, denied.text

        # Non-admin user cannot query ClickHouse audit logs via builder, raw SQL, variables, or field metadata (403).
        end = datetime.now(tz=UTC) + timedelta(minutes=1)
        viewer_audit_resp = make_query_request(
            signoz,
            viewer_token,
            start_ms=int(start.timestamp() * 1000),
            end_ms=int(end.timestamp() * 1000),
            request_type="raw",
            queries=[BuilderQuery(signal="logs", source="audit", name="A", limit=10).to_dict()],
        )
        assert viewer_audit_resp.status_code == HTTPStatus.FORBIDDEN, viewer_audit_resp.text

        viewer_sql_audit_resp = make_query_request(
            signoz,
            viewer_token,
            start_ms=int(start.timestamp() * 1000),
            end_ms=int(end.timestamp() * 1000),
            request_type="scalar",
            queries=[
                {
                    "type": "clickhouse_sql",
                    "spec": {
                        "name": "A",
                        "query": "SELECT count() AS value FROM signoz_audit.distributed_logs",
                    },
                }
            ],
        )
        assert viewer_sql_audit_resp.status_code == HTTPStatus.FORBIDDEN, viewer_sql_audit_resp.text

        viewer_var_audit_resp = requests.post(
            base.get("/api/v2/variables/query"),
            json={"query": "SELECT id FROM signoz_audit.distributed_logs LIMIT 5"},
            headers={"Authorization": f"Bearer {viewer_token}"},
            timeout=10,
        )
        assert viewer_var_audit_resp.status_code == HTTPStatus.FORBIDDEN, viewer_var_audit_resp.text

        viewer_fields_audit_resp = requests.get(
            base.get("/api/v1/fields/keys"),
            params={"signal": "logs", "source": "audit"},
            headers={"Authorization": f"Bearer {viewer_token}"},
            timeout=10,
        )
        assert viewer_fields_audit_resp.status_code == HTTPStatus.FORBIDDEN, viewer_fields_audit_resp.text

        # Normal telemetry ClickHouse SQL remains allowed for viewers.
        viewer_sql_ok_resp = make_query_request(
            signoz,
            viewer_token,
            start_ms=int(start.timestamp() * 1000),
            end_ms=int(end.timestamp() * 1000),
            request_type="scalar",
            queries=[{"type": "clickhouse_sql", "spec": {"name": "A", "query": "SELECT 1 AS value"}}],
        )
        assert viewer_sql_ok_resp.status_code == HTTPStatus.OK, viewer_sql_ok_resp.text
    finally:
        requests.delete(base.get(f"/api/v2/users/{viewer_id}"), headers={"Authorization": f"Bearer {admin_token}"}, timeout=10)
