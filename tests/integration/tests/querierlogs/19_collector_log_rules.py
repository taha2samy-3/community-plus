from collections.abc import Callable
from datetime import UTC, datetime, timedelta
from http import HTTPStatus

import pytest
import requests

from fixtures import types
from fixtures.auth import USER_ADMIN_EMAIL, USER_ADMIN_PASSWORD
from fixtures.logs import Logs


@pytest.mark.parametrize(
    "rules,left",
    [
        ([{"type": "drop_log", "belowSeverity": "INFO"}], {"GET /health", "it's paid", "refused"}),
        ([{"type": "drop_log", "bodyMatch": r"^GET /health\b"}], {"cache miss", "it's paid", "refused"}),
        ([{"type": "drop_log", "bodyMatch": "it's"}], {"cache miss", "GET /health", "refused"}),
        ([{"type": "drop_log", "bodyMatch": r"^get \S"}], {"cache miss", "GET /health", "it's paid", "refused"}),
        ([{"type": "drop_log", "bodyMatch": r"^GET \S"}], {"cache miss", "it's paid", "refused"}),
        ([{"type": "drop_log", "attribute": "http.status_code", "attributeMatch": "^200$"}], {"cache miss", "it's paid", "refused"}),
        ([{"type": "drop_log", "attribute": "k8s.namespace.name", "attributeMatch": "^test$"}], {"GET /health", "it's paid", "refused"}),
        ([{"type": "drop_log", "attribute": "http.status_code"}], {"cache miss", "it's paid"}),
        ([{"type": "drop_log", "attribute": "http.status_code", "attributeMin": 300}], {"cache miss", "GET /health", "it's paid"}),
        ([{"type": "drop_log", "attribute": "order", "attributeMin": 1, "attributeMax": 1}], {"cache miss", "GET /health", "refused"}),
        ([{"type": "drop_log", "service": "pay"}], {"cache miss", "GET /health"}),
        ([{"type": "keep_log", "service": "pay"}], {"it's paid", "refused"}),
        (
            [{"type": "keep_log", "service": "pay"}, {"type": "drop_log", "belowSeverity": "ERROR"}],
            {"refused"},
        ),
        (
            [{"type": "set_attribute", "key": "noise", "value": "yes", "bodyMatch": "^GET"}, {"type": "drop_log", "attribute": "noise"}],
            {"cache miss", "it's paid", "refused"},
        ),
        (
            [{"type": "drop_log", "attribute": "noise"}, {"type": "set_attribute", "key": "noise", "value": "yes", "bodyMatch": "^GET"}],
            {"cache miss", "GET /health", "it's paid", "refused"},
        ),
        (
            [{"type": "parse_regex", "pattern": "^(?P<verb>[A-Z]+) /"}, {"type": "drop_log", "attribute": "verb", "attributeMatch": "^GET$"}],
            {"cache miss", "it's paid", "refused"},
        ),
    ],
)
def test_effect_on_all_logs_matches_the_samples(
    signoz: types.SigNoz,
    create_user_admin: None,  # pylint: disable=unused-argument
    get_token: Callable[[str, str], str],
    insert_logs: Callable[[list[Logs]], None],
    rules: list[dict],
    left: set[str],
) -> None:
    """
    Setup:
    Insert four logs that differ in severity, service, namespace and attributes, one without a service

    Tests:
    The preview drops the expected samples, and the count of all stored logs agrees with them
    """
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

    response = requests.post(
        signoz.self.host_configs["8080"].get("/api/v1/collectors/preview/logs"),
        headers={"Authorization": f"Bearer {get_token(USER_ADMIN_EMAIL, USER_ADMIN_PASSWORD)}"},
        json={"window": "15m", "rules": rules},
        timeout=10,
    )

    assert response.status_code == HTTPStatus.OK, response.text
    preview = response.json()["data"]
    assert "error" not in preview, preview
    assert {diff["after"]["body"] for diff in preview["diffs"] if not diff["dropped"]} == left
    assert preview["effect"]["total"] == len(specs), preview
    assert preview["effect"]["dropped"] == len(specs) - len(left), preview
