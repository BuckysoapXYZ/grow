import json
import os
import time
from urllib.error import HTTPError
from urllib.request import Request, urlopen


BASE_URL = os.environ.get("GROW_BASE_URL", "http://localhost").rstrip("/")


def get_json(path):
    with urlopen(f"{BASE_URL}{path}", timeout=20) as response:
        assert response.status == 200, f"{path}: expected HTTP 200, got {response.status}"
        return json.load(response)


def rows(kind):
    result = []
    offset = 0
    while True:
        page = get_json(f"/api/type/{kind}?limit=1000&offset={offset}")
        result.extend(page["items"])
        if len(page["items"]) < 1000:
            return result
        offset += 1000


def mutate(entity, action, payload, expected=(200, 201, 202)):
    body = json.dumps({"entity": entity, "action": action, "payload": payload}).encode()
    request = Request(
        f"{BASE_URL}/api/mutation",
        data=body,
        headers={"Content-Type": "application/json"},
        method="POST",
    )
    try:
        with urlopen(request, timeout=20) as response:
            result = response.read().decode()
            assert response.status in expected, f"{entity}.{action}: unexpected HTTP {response.status}: {result}"
            return response.status, result
    except HTTPError as error:
        result = error.read().decode()
        if error.code in expected:
            return error.code, result
        raise AssertionError(f"{entity}.{action}: HTTP {error.code}: {result}") from error


def expect_bad(entity, action, payload):
    try:
        status, message = mutate(entity, action, payload, expected=range(400, 500))
    except AssertionError as error:
        raise AssertionError(f"{entity}.{action}: expected a 4xx refusal") from error
    assert 400 <= status < 500, f"{entity}.{action}: expected a 4xx refusal, got {status}: {message}"


def page(path, text):
    with urlopen(f"{BASE_URL}{path}", timeout=20) as response:
        html = response.read().decode("utf-8")
        assert response.status == 200, f"{path}: expected HTTP 200, got {response.status}"
        assert text.lower() in html.lower(), f"{path}: missing {text!r}"
        return html


def main():
    stamp = str(int(time.time()))
    garden_name = f"Wizard Check Garden {stamp}"
    email = f"wizard-{stamp}@example.org"

    page("/grow", "Set up a garden")
    page("/grow/admin", "Guided garden setup")
    setup_page = page("/grow/setup", "Let’s get your garden into Grow")
    assert "reportValidity()" in setup_page, "new garden form is missing browser validation"
    mutate(
        "farm",
        "register",
        {
            "name": garden_name,
            "location": "Millbrook, New York",
            "latitude": 41.79,
            "longitude": -73.69,
            "first_frost_date": "2027-09-25",
            "last_frost_date": "2027-04-15",
        },
    )
    farm = next(row for row in rows("farm") if row["name"] == garden_name)
    farm_id = farm["farm_id"]

    mutate(
        "farm",
        "save_place",
        {
            "FarmID": farm_id,
            "location": "Millbrook, Zone 5b",
            "latitude": 41.8,
            "longitude": -73.7,
            "first_frost_date": "2027-09-25",
            "last_frost_date": "2027-04-15",
            "plan_margin": 1.15,
        },
    )
    place_page = page(f"/grow/setup/{farm_id}/place", "Where does your garden grow")
    assert "reportValidity()" in place_page, "place form is missing browser validation"
    beds_page = page(f"/grow/setup/{farm_id}/beds", "What beds can you grow in")
    assert "reportValidity()" in beds_page, "bed form is missing browser validation"
    supplies_page = page(f"/grow/setup/{farm_id}/supplies", "What growing supplies are on hand")
    assert f"payload['FarmID'] = '{farm_id}'" in supplies_page, "the rendered form is missing its farm ID binding"
    assert "reportValidity()" in supplies_page, "supplies form is missing browser validation"
    tools_page = page(f"/grow/setup/{farm_id}/tools", "What tools can volunteers use")
    assert "reportValidity()" in tools_page, "tools form is missing browser validation"
    seeds_page = page(f"/grow/setup/{farm_id}/seeds", "What seed do you already have")
    assert "reportValidity()" in seeds_page, "seed form is missing browser validation"
    people_page = page(f"/grow/setup/{farm_id}/people", "Who can help")
    assert "reportValidity()" in people_page, "people form is missing browser validation"
    goals_page = page(f"/grow/setup/{farm_id}/goals", "What should this garden grow")
    assert "reportValidity()" in goals_page, "food-goal form is missing browser validation"

    bed = {
        "FarmID": farm_id,
        "name": "Wizard test bed",
        "bed_length": 10,
        "bed_width": 1,
        "position_x": 0,
        "position_y": 0,
        "orientation": 0,
    }
    expect_bad("bed", "add", {**bed, "bed_length": 0})
    mutate("bed", "add", bed)
    mutate(
        "farm",
        "save_supplies",
        {
            "FarmID": farm_id,
            "nursery_trays": 6,
            "row_cover_metres": 12.5,
            "compost_kg": 75,
            "reset_buffer_days": 7,
        },
    )
    mutate(
        "equipment",
        "add",
        {"FarmID": farm_id, "name": "Hand trowel", "description": "Shared tool", "quantity": 2},
    )

    variety_id = rows("variety")[0]["variety_id"]
    mutate(
        "seed_inventory",
        "add",
        {
            "variety_id": variety_id,
            "lot_number": f"wizard-{stamp}",
            "quantity": 120,
        },
    )
    mutate(
        "member",
        "add",
        {
            "FarmID": farm_id,
            "first_name": "Wizard",
            "last_name": "Volunteer",
            "email": email,
            "skill_level": "guided",
            "weekly_hours": 2.5,
        },
    )
    mutate(
        "demand",
        "add",
        {
            "FarmID": farm_id,
            "market_outlet_id": 0,
            "variety_id": variety_id,
            "year": 2027,
            "start_week": 20,
            "end_week": 30,
            "weekly_kg": 4.0,
            "purpose": "community",
            "price_per_kg": 0,
        },
    )

    expect_bad(
        "farm",
        "save_place",
        {
            "FarmID": farm_id,
            "location": "Millbrook, New York",
            "latitude": 200,
            "longitude": -73.7,
            "first_frost_date": "2027-09-25",
            "last_frost_date": "2027-04-15",
            "plan_margin": 1.15,
        },
    )
    review = page(f"/grow/setup/{farm_id}/review", "Your garden’s starting picture")
    for text in ("1 bed(s)", "1 equipment item(s)", "1 active volunteer(s)", "1 goal(s)"):
        assert text in review, f"review page is missing {text!r}"
    for text in ("Edit place", "Edit beds", "Edit supplies", "Edit tools", "Edit seeds", "Edit people", "Edit food goals"):
        assert text in review, f"review page is missing the {text!r} shortcut"

    page("/grow/plan", garden_name)
    page("/grow/garden", "Wizard test bed")

    demands = rows("demand")
    new_demand = next(row for row in demands if row["farm_id"] == farm_id)
    assert any(row["farm_id"] == farm_id and row["demand_id"] == new_demand["demand_id"] for row in rows("succession")), (
        "the new garden goal did not reach the succession planner"
    )
    setup_html = page("/grow/setup", garden_name)
    assert f"/grow/setup/{farm_id}/place" in setup_html, "new garden is missing its continue-setup link"
    assert setup_html.index(garden_name) < setup_html.index("North Ridge Community Garden"), "newest garden is not listed first"
    print("Validated the garden setup wizard: all steps render, records persist, planner rows appear, and invalid input is refused.")


if __name__ == "__main__":
    main()