import csv
from pathlib import Path


DATA = Path(__file__).resolve().parents[1] / "data"
SCHEMAS = {
    "ally.tsv": [
        "ally_id", "slug", "common_name", "latin_name", "plant_family", "parts_used", "kind",
        "origin_summary", "energetics_summary", "harvest_timing", "uses_summary", "habitat",
        "safety_notes", "source_citation", "last_update",
    ],
    "herb_term.tsv": [
        "herb_term_id", "slug", "name", "category", "definition", "source_citation", "last_update",
    ],
    "ally_term.tsv": [
        "ally_term_id", "ally_id", "herb_term_id", "emphasis", "notes", "source_citation", "last_update",
    ],
    "ally_preparation.tsv": [
        "ally_preparation_id", "ally_id", "preparation_type", "title", "instructions",
        "source_citation", "last_update",
    ],
    "seasonal_window.tsv": [
        "seasonal_window_id", "ally_id", "activity", "start_week", "peak_week", "end_week",
        "abundance", "notes", "last_update",
    ],
}


def read_table(filename, expected_fields):
    with (DATA / filename).open(encoding="utf-8", newline="") as source:
        reader = csv.DictReader(source, delimiter="\t")
        assert reader.fieldnames == expected_fields, f"{filename}: unexpected columns {reader.fieldnames}"
        rows = list(reader)
    for row_number, row in enumerate(rows, start=2):
        assert None not in row and all(value is not None for value in row.values()), (
            f"{filename}:{row_number}: inconsistent tab-separated columns"
        )
    return rows


def unique_ids(rows, field, filename):
    identifiers = [row[field] for row in rows]
    assert all(identifiers), f"{filename}: blank {field}"
    assert len(set(identifiers)) == len(identifiers), f"{filename}: duplicate {field}"
    return set(identifiers)


def main():
    tables = {name: read_table(name, fields) for name, fields in SCHEMAS.items()}
    allies = tables["ally.tsv"]
    terms = tables["herb_term.tsv"]
    links = tables["ally_term.tsv"]
    preparations = tables["ally_preparation.tsv"]
    windows = tables["seasonal_window.tsv"]

    ally_ids = unique_ids(allies, "ally_id", "ally.tsv")
    term_ids = unique_ids(terms, "herb_term_id", "herb_term.tsv")
    unique_ids(links, "ally_term_id", "ally_term.tsv")
    unique_ids(preparations, "ally_preparation_id", "ally_preparation.tsv")
    unique_ids(windows, "seasonal_window_id", "seasonal_window.tsv")

    assert len(allies) >= 50, f"expected an expanded regional catalog, found {len(allies)} allies"
    assert all(row["source_citation"] for row in allies[:20]), "newsletter ally citations are missing"
    assert all(row["ally_id"] in ally_ids and row["herb_term_id"] in term_ids for row in links), (
        "ally-term foreign key does not resolve"
    )
    assert all(row["ally_id"] in ally_ids for row in preparations), "preparation ally foreign key does not resolve"
    assert all(row["ally_id"] in ally_ids for row in windows), "seasonal-window ally foreign key does not resolve"

    for row in windows:
        start, peak, end = (int(row[key]) for key in ("start_week", "peak_week", "end_week"))
        assert all(1 <= week <= 53 for week in (start, peak, end)), f"invalid ISO week in {row}"
        assert (peak - start) % 52 <= (end - start) % 52, f"peak is outside the seasonal window: {row}"

    terms_by_slug = {row["slug"]: row for row in terms}
    allies_by_slug = {row["slug"]: row for row in allies}
    assert "rubefacient" in terms_by_slug and "rubifacient" not in terms_by_slug
    assert "stevia" in allies_by_slug and "catnip" in allies_by_slug
    catnip_id = allies_by_slug["catnip"]["ally_id"]
    sedative_id = terms_by_slug["sedative"]["herb_term_id"]
    assert any(row["ally_id"] == catnip_id and row["herb_term_id"] == sedative_id for row in links), (
        "catnip's source-listed sedative action is missing"
    )

    for ally in allies:
        if ally["kind"] in ("mushroom", "wild_edible"):
            assert ally["safety_notes"], f"wild-food safety note missing for {ally['slug']}"
        if ally["kind"] == "mushroom":
            assert "expert identification" in ally["safety_notes"].lower(), (
                f"mushroom expert-identification warning missing for {ally['slug']}"
            )

    print(
        f"Validated {len(allies)} allies, {len(terms)} glossary terms, {len(links)} action links, "
        f"{len(preparations)} preparations, and {len(windows)} Saco seasonal windows."
    )


if __name__ == "__main__":
    main()