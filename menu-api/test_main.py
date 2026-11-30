from fastapi.testclient import TestClient
from main import app

client = TestClient(app)


def test_health():
    res = client.get("/health")
    assert res.status_code == 200
    assert res.json()["status"] == "ok"


def test_menu_items():
    res = client.get("/api/menu")
    assert res.status_code == 200
    assert len(res.json()["items"]) >= 1
