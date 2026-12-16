from fastapi.testclient import TestClient

from hendrix_ml.app import app


def test_health():
    res = TestClient(app).get("/health")
    assert res.status_code == 200
    assert res.json()["status"] == "ok"


def test_docs_are_off():
    assert TestClient(app).get("/docs").status_code == 404
