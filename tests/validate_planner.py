import json
import math
import os
from datetime import datetime
from urllib.request import urlopen


BASE_URL = os.environ.get("GROW_BASE_URL", "http://localhost").rstrip("/")


def get_json(path):
    with urlopen(f"{BASE_URL}{path}", timeout=15) as response:
        assert response.status == 200, f"{path}: expected HTTP 200, got {response.status}"
        return json.load(response)


class Row(dict):
    """API rows omit zero, false and empty fields, so a missing key reads as its zero value."""

    def __missing__(self, key):
        return 0


def rows(kind, page_size=1000):
    items, offset = [], 0
    while True:
        payload = get_json(f"/api/type/{kind}?limit={page_size}&offset={offset}")
        assert isinstance(payload.get("items"), list), f"{kind} API did not return an items list"
        items.extend(Row(item) for item in payload["items"])
        if len(payload["items"]) < page_size:
            return items
        offset += page_size


def year(value):
    return datetime.fromisoformat(value.replace("Z", "+00:00")).year


def main():
    successions = rows("succession")
    tasks = rows("task")
    demands = rows("demand")
    varieties = {row["variety_id"]: row for row in rows("variety")}
    beds = rows("bed")
    members = rows("member")

    wrap_rows = [row for row in successions if row["demand_id"] in (2, 8)]
    assert any(year(row["first_harvest_date"]) == 2026 for row in wrap_rows)
    assert any(year(row["first_harvest_date"]) == 2027 for row in wrap_rows)

    direct_rows = [row for row in successions if row["sow_method"] == "direct"]
    nursery_rows = [row for row in successions if row["sow_method"] != "direct"]
    assert direct_rows, "direct-sown crops were not scheduled"
    assert nursery_rows, "tray or soil-block crops were not scheduled"
    for row in direct_rows:
        assert row["tray_count"] == 0, f"direct sow incorrectly reserves nursery space: {row}"
        assert row["sow_date"] == row["transplant_date"], f"direct sow dates differ: {row}"
    for row in nursery_rows:
        tray_size = max(1, varieties[row["variety_id"]]["tray_size"])
        expected = math.ceil(row["plant_count"] / tray_size)
        assert row["tray_count"] == expected, f"tray sizing did not use the variety's tray size: {row}"

    assert any(row["date_overlap"] and row["conflict_reason"] == "date_overlap" for row in successions), (
        "the seeded bed-date collision was not reported as date_overlap"
    )
    assert any(row["rotation_conflict"] and row["conflict_reason"] == "rotation" for row in successions), (
        "the seeded crop-family repeat was not reported as rotation"
    )
    assert any(row["persephone_hold"] and row["persephone_window"] for row in successions), (
        "winter greens were not established before the under-10-hour window"
    )
    assert any(row["seed_shortfall"] > 0 for row in successions), "seed shortage was not surfaced"
    assert any(row["nursery_shortfall"] > 0 for row in successions), "nursery shortage was not surfaced"
    assert any(row["bed_shortfall"] > 0 for row in successions), "bed-space shortage was not surfaced"

    assert any(task["task_kind"] == "cover" and task["forecast_summary"] for task in tasks), (
        "forecast frost work was not generated"
    )
    assert any(task["task_kind"] == "vent" and task["forecast_summary"] for task in tasks), (
        "forecast venting work was not generated"
    )
    for task in tasks:
        assert task["est_hours"] > 0, f"task has no effort estimate: {task}"
        assert task["headcount"] >= 1, f"task has no recommended headcount: {task}"
        assert task["skill_level"] in ("any", "guided", "experienced"), f"invalid skill level: {task}"
        assert task["why_note"], f"task is missing its why/when guidance: {task}"
        assert task["how_to"], f"task is missing step-by-step guidance: {task}"

    garden_beds = [row for row in beds if row["farm_id"] == 1]
    garden_volunteers = [row for row in members if row["farm_id"] == 1 and row["active"]]
    assert len(garden_beds) == 60, f"expected 60 community beds, found {len(garden_beds)}"
    assert len(garden_volunteers) == 160, f"expected 160 active volunteers, found {len(garden_volunteers)}"
    assert {row["purpose"] for row in demands} >= {"market", "household", "community", "pantry"}

    for page in ("/grow/plan", "/grow/today", "/grow/garden", "/grow/almanac", "/grow/watch"):
        with urlopen(f"{BASE_URL}{page}", timeout=15) as response:
            html = response.read().decode("utf-8")
            assert response.status == 200, f"{page}: expected HTTP 200, got {response.status}"
            assert "<html" in html.lower(), f"{page}: response is not an HTML page"
    plan = urlopen(f"{BASE_URL}/grow/plan", timeout=15).read().decode("utf-8").lower()
    for label in ("seeds still to source", "trays or blocks still needed", "kg still to source", "bed-metres still needed", "needs a coordinator"):
        assert label in plan, f"plan page is missing the {label!r} summary"

    print(
        f"Validated {len(successions)} successions, {len(tasks)} tasks, {len(garden_beds)} community beds, "
        f"{len(garden_volunteers)} active volunteers, year wrap, conflicts, shortages, and five planner views."
    )


if __name__ == "__main__":
    main()