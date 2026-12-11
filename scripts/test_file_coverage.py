from pathlib import Path
from tempfile import TemporaryDirectory
from unittest import TestCase

from check_file_coverage import format_report, go_statements, web_lines


class CoverageReportTest(TestCase):
    def test_reports_zero_and_full_coverage_without_a_minimum(self):
        report = format_report({"zero": (0, 5), "full": (2, 2), "data": (0, 0)})
        self.assertEqual(report, "full: 100.0% (2/2)\nzero: 0.0% (0/5)\nTotal: 28.6% (2/7) across 2 files")

    def test_go_weights_blocks_by_statements_and_ignores_generated(self):
        with TemporaryDirectory() as temp:
            profile = Path(temp) / "go.out"
            profile.write_text(
                "mode: atomic\n"
                "mod/settings.go:2.1,3.2 3 2\nmod/settings.go:4.1,5.2 1 0\n"
                "mod/settings.go:2.1,3.2 3 0\nmod/settings.go:4.1,5.2 1 0\n"
                "mod/internal/httpapi/openapi.gen.go:1.1,2.1 1 0\n"
                "mod/internal/storage/generated/models.go:1.1,2.1 1 0\n"
            )
            self.assertEqual(dict(go_statements(profile, "mod")), {"settings.go": [3, 4]})

    def test_lcov_combines_unique_covered_lines(self):
        with TemporaryDirectory() as temp:
            root = Path(temp).resolve()
            unit, browser = root / "unit.info", root / "browser.info"
            unit.write_text("SF:src/a.ts\nDA:1,1\nDA:2,0\nDA:3,0\nend_of_record\n")
            browser.write_text(f"SF:{root}/src/a.ts\nDA:1,2\nDA:3,1\nDA:4,1\nend_of_record\n")
            self.assertEqual(web_lines([unit, browser], root), {"web/src/a.ts": (3, 4)})

    def test_unloaded_browser_placeholder_does_not_add_spurious_lines(self):
        with TemporaryDirectory() as temp:
            root = Path(temp).resolve()
            unit, browser = root / "unit.info", root / "browser.info"
            unit.write_text("SF:src/a.svelte\nDA:1,1\nDA:2,0\nend_of_record\n")
            browser.write_text("SF:src/a.svelte\nDA:99,0\nend_of_record\nSF:src/b.ts\nDA:1,0\nend_of_record\n")
            self.assertEqual(web_lines([unit, browser], root), {"web/src/a.svelte": (1, 2), "web/src/b.ts": (0, 1)})
