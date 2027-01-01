"""验证对照图与同目录离线系列。包含能正常打开、但跳到错误步骤的反例。"""

from argparse import Namespace
from pathlib import Path
from tempfile import TemporaryDirectory
import unittest

from check_series import check_series
from render import TEMPLATE, render, series_navigation


class SeriesTest(unittest.TestCase):
    def setUp(self):
        tmp = TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        root = Path(tmp.name)
        self.project = root / "project.html"
        self.tech = root / "tech.html"
        for path, sample in [(self.project, "example-project"), (self.tech, "example-body")]:
            path.write_bytes((TEMPLATE.parent / (sample + ".html")).read_bytes())
        self.opts = Namespace(day="D01", topic="工具", title="目录", description="检查回复",
                              project_body=self.project, body=self.tech, images=None,
                              full_article=True, chapter=["D01=自检", "D02=执行", "D03=查证"])

    def test_mutual_figure_targets(self):
        self.assertIn('class="peer" href="#calls"', render(self.opts))
        original = self.project.read_text(encoding="utf-8")
        for target in ["checks", "outbound", "business-calls", "x/y"]:
            with self.subTest(target=target), self.assertRaisesRegex(ValueError, "对照图"):
                self.project.write_text(original.replace('data-peer="calls"', f'data-peer="{target}"'),
                                        encoding="utf-8")
                render(self.opts)

    def test_paired_conditions(self):
        def add_cases(path, keys):
            page = path.read_text(encoding="utf-8")
            cases = "".join(f'<div class="case" data-case="{key}"><strong>{key}</strong>结果</div>'
                            for key in keys)
            sample = '<div class="diagram cases">' + cases + '</div>'
            return page.replace("<figcaption>", sample + "<figcaption>", 1)

        project = add_cases(self.project, ["root", "empty"])
        self.project.write_text(project, encoding="utf-8")
        self.tech.write_text(add_cases(self.tech, ["root", "empty"]), encoding="utf-8")
        self.assertIn('data-case="root"', render(self.opts))
        for key in ["denied", "root"]:
            self.project.write_text(project.replace('data-case="empty"', f'data-case="{key}"'),
                                    encoding="utf-8")
            with self.subTest(key=key), self.assertRaisesRegex(ValueError, "分支"):
                render(self.opts)

    def test_chapter_input(self):
        for bad in ["D01=重复", "D03", "D03= ", "../D03=其他路径", "D02=/Users/abc"]:
            with self.subTest(bad=bad), self.assertRaises(ValueError):
                series_navigation(["D01=自检", bad], "D01", True)
        with self.assertRaises(ValueError):
            series_navigation(self.opts.chapter, "D04", True)
        self.assertNotIn("<b>疑问</b>", series_navigation(["D01=自检", "D02=<b>疑问</b>"], "D01", False))

    def test_published_series(self):
        files = []
        for day in ["D01", "D02", "D03"]:
            self.opts.day = day
            page = self.project.parent / (day.lower() + ".html")
            page.write_text(render(self.opts), encoding="utf-8")
            files.append(page)
        self.assertIn("12 组成对图", check_series(files))
        for bad in [files[:-1], files[::-1], files + files]:
            with self.assertRaises(ValueError):
                check_series(bad)
        original = files[0].read_text(encoding="utf-8")
        for old, new in [('d03.html#view-technical', 'd03.html#view-project'),
                         ('class="peer" href="#calls"', 'class="peer" href="#checks"'),
                         ('id="outbound"', 'id="moved"')]:
            self.assertIn(old, original)
            files[0].write_text(original.replace(old, new, 1), encoding="utf-8")
            with self.subTest(old=old), self.assertRaises(ValueError):
                check_series(files)
