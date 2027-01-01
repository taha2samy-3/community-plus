from collections.abc import Callable
from datetime import UTC, datetime, timedelta
from http import HTTPStatus

import pytest
import requests

from fixtures import types
from fixtures.auth import USER_ADMIN_EMAIL, USER_ADMIN_PASSWORD
from fixtures.logs import Logs

BODIES = {"cache miss", "GET /health", "it's paid", "refused"}


@pytest.fixture(name="preview")
def preview_fixture(
    signoz: types.SigNoz,
    create_user_admin: None,  # pylint: disable=unused-argument
    get_token: Callable[[str, str], str],
    insert_logs: Callable[[list[Logs]], None],
) -> Callable[[dict], dict]:
    """Four logs that differ in severity, service, namespace and attributes, one without a service."""
    now = datetime.now(tz=UTC)
    specs = [
        ("cache miss", "DEBUG", None, "test", {}),
        ("GET /health", "INFO", "web", "prod", {"http.status_code": 200}),
        ("it's paid", "INFO", "pay", "prod", {"order": "1"}),
        ("refused", "ERROR", "pay", "prod", {"http.status_code": 500}),
    ]
    insert_logs(
        [
            Logs(
                timestamp=now - timedelta(seconds=i + 1),
                resources={"k8s.namespace.name": namespace} | ({"service.name": service} if service else {}),
                attributes=attributes,
                body=body,
                severity_text=severity,
            )
            for i, (body, severity, service, namespace, attributes) in enumerate(specs)
        ]
    )
    token = get_token(USER_ADMIN_EMAIL, USER_ADMIN_PASSWORD)

    def run(body: dict) -> dict:
        response = requests.post(
            signoz.self.host_configs["8080"].get("/api/v1/collectors/preview/logs"),
            headers={"Authorization": f"Bearer {token}"},
            json={"window": "15m"} | body,
            timeout=10,
        )
        assert response.status_code == HTTPStatus.OK, response.text
        result = response.json()["data"]
        assert "error" not in result, result
        return result

    return run


def bodies(preview: dict, dropped: bool) -> set[str]:
    return {sample["before"]["body"] for sample in preview["samples"] if sample.get("dropped", False) is dropped}


@pytest.mark.parametrize(
    "condition,matches",
    [
        ("severity_number < 9", {"cache miss"}),
        ("severity_text IN ['INFO', 'ERROR']", {"GET /health", "it's paid", "refused"}),
        ("body REGEXP '^GET /health$'", {"GET /health"}),
        ("body REGEXP '^get /'", set()),
        ("body CONTAINS \"it's\"", {"it's paid"}),
        ("http.status_code = 200", {"GET /health"}),
        ("http.status_code EXISTS", {"GET /health", "refused"}),
        ("http.status_code >= 300", {"refused"}),
        ("order BETWEEN 1 AND 1", {"it's paid"}),
        ("k8s.namespace.name = 'test'", {"cache miss"}),
        ("service.name = 'pay'", {"it's paid", "refused"}),
        ("service.name != 'pay'", {"cache miss", "GET /health"}),
        ("service.name = 'pay' AND NOT severity_text = 'ERROR'", {"it's paid"}),
    ],
)
def test_condition_matches_the_same_logs_as_a_step_and_as_the_filter(preview: Callable[[dict], dict], condition: str, matches: set[str]) -> None:
    """
    Tests:
    A condition of a step, which SigNoz checks itself, and a filter, which the database checks too,
    choose the same logs
    """
    as_step = preview({"steps": [{"type": "drop", "where": condition}]})
    assert bodies(as_step, dropped=True) == matches
    assert bodies(as_step, dropped=False) == BODIES - matches
    assert as_step["total"] == len(BODIES), as_step
    assert as_step["stored"] == len(BODIES) - len(matches), as_step

    as_filter = preview({"filter": condition, "steps": [{"type": "drop"}]})
    assert bodies(as_filter, dropped=True) == matches
    assert as_filter["arrived"] == len(matches), as_filter


@pytest.mark.parametrize(
    "steps,left",
    [
        (
            [{"type": "keep", "where": "service.name = 'pay'"}, {"type": "drop", "where": "severity_number < 17"}],
            {"refused"},
        ),
        (
            [{"type": "set", "where": "body REGEXP '^GET'", "fields": [{"to": "noise", "value": "yes"}]}, {"type": "drop", "where": "noise EXISTS"}],
            BODIES - {"GET /health"},
        ),
        (
            [{"type": "drop", "where": "noise EXISTS"}, {"type": "set", "where": "body REGEXP '^GET'", "fields": [{"to": "noise", "value": "yes"}]}],
            BODIES,
        ),
        (
            [{"type": "parse", "format": "regex", "pattern": "^(?P<verb>[A-Z]+) /"}, {"type": "drop", "where": "verb = 'GET'"}],
            BODIES - {"GET /health"},
        ),
        (
            [{"type": "drop", "where": "body EXISTS", "disabled": True}],
            BODIES,
        ),
    ],
)
def test_steps_run_in_order(preview: Callable[[dict], dict], steps: list[dict], left: set[str]) -> None:
    """
    Tests:
    A step sees what the steps before it changed, and the counts agree with the samples
    """
    result = preview({"steps": steps})
    assert bodies(result, dropped=False) == left
    assert result["stored"] == len(left), result
