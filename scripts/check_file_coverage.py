"""Enforce statement coverage for Go and combined line coverage for the web."""

import argparse
from collections import defaultdict
from pathlib import Path


ROOT = Path(__file__).resolve().parents[1]


def go_statements(profile, module):
    blocks = defaultdict(dict)
    with profile.open() as lines:
        if not next(lines, "").startswith("mode:"):
            raise ValueError(f"Invalid Go coverage profile: {profile}")
        for line in lines:
            block, statements, hits = line.rsplit(maxsplit=2)
            filename, span = block.split(":", 1)
            path = filename.removeprefix(module + "/")
            if path.startswith(("internal/storage/generated/", "internal/testdb/", "internal/testmocks/")):
                continue
            if path == "internal/httpapi/openapi.gen.go":
                continue
            # With -coverpkg, the same source block can occur for multiple test binaries.
            count, covered = blocks[path].get(span, (int(statements), False))
            blocks[path][span] = (count, covered or int(hits) > 0)
    return {
        path: [sum(count for count, hit in spans.values() if hit), sum(count for count, _ in spans.values())]
        for path, spans in blocks.items()
    }


def web_lines(reports, web_root):
    measured = defaultdict(dict)
    unloaded = defaultdict(dict)
    for report in reports:
        path = None
        lines = {}
        for record in report.read_text().splitlines():
            if record.startswith("SF:"):
                source = (web_root / record[3:]).resolve()
                path = source.relative_to(web_root).as_posix()
            elif record.startswith("DA:") and path is not None:
                number, hits, *_ = record[3:].split(",")
                index = int(number)
                lines[index] = lines.get(index, False) or int(hits) > 0
            elif record == "end_of_record" and path is not None:
                # Unloaded Svelte files can carry placeholder lines that do not match
                # transformed source maps. Keep those only if neither runner hit the file.
                combined = (measured if any(lines.values()) else unloaded)[path]
                for index, hit in lines.items():
                    combined[index] = combined.get(index, False) or hit
                path = None
                lines = {}
    return {f"web/{path}": (sum(hits.values()), len(hits)) for path, hits in (unloaded | measured).items()}


def under_threshold(coverage):
    return sorted(
        (path, covered, total)
        for path, (covered, total) in coverage.items()
        if total > 0 and covered * 5 <= total * 3
    )


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("format", choices=("go", "lcov"))
    parser.add_argument("reports", type=Path, nargs="+")
    args = parser.parse_args()
    if args.format == "go":
        if len(args.reports) != 1:
            parser.error("Go needs one coverprofile")
        module = (ROOT / "go.mod").read_text().splitlines()[0].split()[1]
        coverage = go_statements(args.reports[0], module)
    else:
        coverage = web_lines(args.reports, ROOT / "web")
    measured = sum(total > 0 for _, total in coverage.values())
    if not measured:
        parser.error("Coverage reports contain no measurable files")
    violations = under_threshold(coverage)
    for path, covered, total in violations:
        print(f"{path}: {covered / total:.1%} ({covered}/{total}); requires >60%")
    print(f"{len(violations)} of {measured} files at or below 60%")
    return bool(violations)


if __name__ == "__main__":
    raise SystemExit(main())
