"""在 scripts 目录运行 python3 -B -m unittest test_render，使用临时目录，不改博客。"""

from argparse import Namespace
from pathlib import Path
import subprocess
import sys
from tempfile import TemporaryDirectory
import unittest

import render


def figure(views):
    return (f'<figure data-architecture="{views}"><div class="diagram">程序收到回复</div>'
            '<figcaption>回复只有查询请求。</figcaption></figure>')


LEGACY = figure("types flow calls")
COMPLETE = figure("overview") + LEGACY + figure("decision")
PROJECT = ('<h2 id="request">提出查询</h2>\n<a href="#probe">看实现</a>'
           + figure("overview calls flow decision"))
TECHNICAL = ('<h2 id="probe">核对回复</h2>\n<a href="#request">看请求</a>'
             + figure("overview types calls flow decision"))


def render_pair(project=PROJECT, technical=TECHNICAL, *, full=True):
    with TemporaryDirectory() as tmp:
        opts = Namespace(project_body=Path(tmp) / "project.html", body=Path(tmp) / "technical.html",
                         images=None, full_article=full, title="请求", topic="工具",
                         description="检查回复", day="D01")
        opts.project_body.write_text(project, encoding="utf-8")
        opts.body.write_text(technical, encoding="utf-8")
        return render.render(opts)


def check(content, *, full=True):
    article = render.Article(None, full_article=full)
    article.feed('<h2 id="start">请求到了哪里</h2>' + content)
    return article.finish()


class BlogTest(unittest.TestCase):
    def test_preflight_and_generation(self):
        with TemporaryDirectory() as tmp:
            folder = Path(tmp)
            source, page = folder / "body.html", folder / "test.html"
            source.write_text('<h2 id="intro">开始</h2>\n<a href="#later">下文</a>\n'
                              + COMPLETE + '<h2 id="later">结果</h2>', encoding="utf-8")

            def run(*args):
                return subprocess.run(
                    [sys.executable, "-B", render.__file__, "--day", "D01", "--topic", "工具",
                     "--title", "请求", "--description", "示例", "--body", str(source),
                     "--full-article", *args], cwd=tmp, capture_output=True, text=True)

            result = run("--check")
            self.assertEqual(result.returncode, 0, result.stderr)
            self.assertIn("未写入", result.stdout)
            self.assertNotEqual(run("--check", "--out", page).returncode, 0)
            self.assertNotEqual(run().returncode, 0)
            self.assertEqual(list(folder.iterdir()), [source])
            self.assertEqual(run("--out", page).returncode, 0)
            original = page.read_bytes()
            self.assertNotEqual(run("--out", page).returncode, 0)
            self.assertEqual(page.read_bytes(), original)

            source.write_text(source.read_text(encoding="utf-8").replace("#later", "#gone"),
                              encoding="utf-8")
            for command in [("--check",), ("--out", folder / "bad.html")]:
                result = run(*command)
                self.assertNotEqual(result.returncode, 0)
                self.assertIn("第 2 行", result.stderr)
                self.assertIn("#gone", result.stderr)
            self.assertFalse((folder / "bad.html").exists())

            project = folder / "project.html"
            project.write_text(PROJECT, encoding="utf-8")
            source.write_text(TECHNICAL, encoding="utf-8")
            result = run("--project-body", project, "--check")
            self.assertEqual(result.returncode, 0, result.stderr)
            self.assertEqual(set(folder.iterdir()), {source, project, page})

    def test_unlisted_headings(self):
        self.assertIn("<h3>例子</h3>", check(COMPLETE + "<h3>例子</h3>"))
        for bad in ["<h3>  </h3>", "<h3><b>标题</b></h3>", '<h3>例子</h3><h4></h4>']:
            with self.subTest(bad=bad), self.assertRaises(ValueError):
                check(COMPLETE + bad)

    def test_keyboard_scroll_is_limited_to_table_wrappers(self):
        table = '<div class="table-scroll"><table><tbody><tr><td>一</td></tr></tbody></table></div>'
        html = check(COMPLETE + table)
        self.assertEqual(html.count('tabindex="0"'), 1)
        self.assertIn('class="table-scroll" tabindex="0"', html)
        with self.assertRaises(ValueError):
            check(COMPLETE + '<p tabindex="1">内容</p>')

    def test_example_renders_offline(self):
        root = render.TEMPLATE.parent
        opts = Namespace(project_body=root / "example-project.html", body=root / "example-body.html",
                         images=None, full_article=True,
                         title="模型与工具", topic="A & B", description="检查回复", day="D01")
        page = render.render(opts)
        self.assertIn("A &amp; B", page)
        self.assertIn('src="data:image/png;base64,', page)
        self.assertNotRegex(page, r"\{\{\w+\}\}")
        self.assertNotIn('src="http', page)
        _, project, technical = page.split("<article ")
        for step, detail in [("project-overview", "check"), ("project-request", "outbound"), ("project-queries", "identity"),
                             ("project-failure", "reject")]:
            self.assertIn(f'href="#{detail}"', project)
            self.assertIn(f'href="#{step}"', technical)

    def test_single_view_keeps_original_targets(self):
        with TemporaryDirectory() as tmp:
            opts = Namespace(body=Path(tmp) / "body.html", images=None, title="请求",
                             topic="工具", description="检查回复", day="D01")
            for full, content in [(False, LEGACY), (True, COMPLETE)]:
                with self.subTest(full=full):
                    opts.full_article = full
                    opts.body.write_text('<h2 id="start">开始</h2>' + content, encoding="utf-8")
                    page = render.render(opts)
                    self.assertEqual(page.count("<article "), 1)
                    self.assertIn('<article id="reader:body"', page)
                    self.assertIn('href="#reader:body"', page)
                    self.assertIn('href="#start"', page)
                    self.assertNotIn('class="modes"', page)

    def test_two_views_have_separate_navigation_and_duration(self):
        page = render_pair(technical=TECHNICAL + "<p>" + "查" * 300 + "</p>")
        self.assertEqual(page.count("<article "), 2)
        for key, label, anchor, minutes in [
            ("project", "项目图解", "request", 1), ("technical", "技术视图", "probe", 2),
        ]:
            with self.subTest(view=key):
                target = "reader-" + key
                self.assertIn(f'href="#view-{key}" aria-controls="{target}">{label}</a>', page)
                self.assertIn(f'<article id="{target}" data-pane="{key}"', page)
                self.assertIn(f'data-pane="{key}" href="#{target}">跳至正文', page)
                self.assertIn(f'<span data-pane="{key}" id="view-{key}">约 {minutes} 分钟</span>', page)
                self.assertIn(f'data-pane="{key}" href="#view-{key}">回到篇首 ↑', page)
                # 桌面和手机目录各自从该视图的第一个标题重新编号。
                first = f'<div data-pane="{key}"><ol><li><a href="#{anchor}"><span>01</span>'
                self.assertEqual(page.count(first), 2)

    def test_only_project_or_no_input(self):
        with TemporaryDirectory() as tmp:
            opts = Namespace(project_body=Path(tmp) / "project.html", body=None, images=None,
                             full_article=True, title="请求", topic="工具", description="检查回复", day="D01")
            opts.project_body.write_text(PROJECT.replace('<a href="#probe">看实现</a>', ''), encoding="utf-8")
            page = render.render(opts)
            self.assertIn('aria-label="项目图解"', page)
            self.assertNotIn('class="modes"', page)
            self.assertNotIn('href="#view-project"', page)
            opts.project_body = None
            with self.assertRaisesRegex(ValueError, "请提供"):
                render.render(opts)

    def test_each_view_requires_its_own_figures(self):
        for key in ("overview", "calls", "flow", "decision", "types"):
            if key != "types":
                with self.subTest(view="project", key=key), self.assertRaisesRegex(
                        ValueError, "项目图解.*缺少" + render.ARCHITECTURE[key]):
                    render_pair(project=PROJECT.replace(key, ""))
            with self.subTest(view="technical", key=key), self.assertRaisesRegex(
                    ValueError, "技术视图.*缺少" + render.ARCHITECTURE[key]):
                render_pair(technical=TECHNICAL.replace(key, ""))

    def test_cross_view_links_must_resolve_and_go_both_ways(self):
        for project, technical, reason in [
            (PROJECT.replace("#probe", "#gone"), TECHNICAL, "项目图解.*第 2 行.*#gone"),
            (PROJECT, TECHNICAL.replace("#request", "#gone"), "技术视图.*第 2 行.*#gone"),
            (PROJECT.replace("#probe", "#request"), TECHNICAL, "项目图解.*另一视图"),
            (PROJECT, TECHNICAL.replace("#request", "#probe"), "技术视图.*另一视图"),
            (PROJECT, TECHNICAL + '<p id="request">重复</p>', "两个视图.*重名"),
            (PROJECT + '<p id="view-technical">保留</p>', TECHNICAL, "项目图解.*模板冲突"),
        ]:
            with self.subTest(reason=reason), self.assertRaisesRegex(ValueError, reason):
                render_pair(project, technical)

    def test_dual_view_requires_full_article_and_separates_symbols(self):
        with self.assertRaisesRegex(ValueError, "--full-article"):
            render_pair(full=False)
        symbol = '<span class="label symbol">probeChat</span>'
        self.assertIn(symbol, render_pair(technical=TECHNICAL + symbol))
        with self.assertRaisesRegex(ValueError, "项目图解.*源码标识"):
            render_pair(project=PROJECT + symbol)

    def test_legacy_and_full(self):
        self.assertIn(LEGACY, check(LEGACY, full=False))
        for key, label in [("overview", "项目全貌"), ("decision", "决策分支")]:
            with self.subTest(key=key), self.assertRaisesRegex(ValueError, label):
                check(COMPLETE.replace(figure(key), ""))
        combined = figure("overview calls") + figure("types flow decision")
        self.assertIn(combined, check(combined))

    def test_supplement_cannot_replace_main_figure(self):
        extra = "<details><summary>另一个例子</summary>" + figure("decision") + "</details>"
        with self.assertRaisesRegex(ValueError, "决策分支"):
            check(LEGACY + figure("overview") + extra)
        self.assertIn(extra, check(COMPLETE + extra))

    def test_caption_and_figure_must_be_visible_together(self):
        caption = "<figcaption>图注</figcaption>"
        for body in [
            '<div class="diagram">输入' + caption + '</div>',
            '<div class="diagram">输入</div>' + caption * 2,
            '<div class="diagram">输入</div><figcaption>  </figcaption>',
            '<div class="diagram"></div>' + caption,
            '<details><div class="diagram">输入</div></details>' + caption,
        ]:
            with self.subTest(body=body), self.assertRaises(ValueError):
                check(COMPLETE + '<figure data-architecture="flow">' + body + '</figure>')

    def test_links_and_images(self):
        for fragment in ['<a href="#missing">缺失</a>', '<a href="https://example.org">外部</a>',
                         '<img src="local.png">', figure("unknown")]:
            with self.subTest(fragment=fragment), self.assertRaises(ValueError):
                check(COMPLETE + fragment)
        with TemporaryDirectory() as tmp:
            dest = Path(tmp) / "icon.png"
            dest.write_bytes((render.TEMPLATE.parent / "repopilot.png").read_bytes())
            article = render.Article(Path(tmp), full_article=True)
            article.feed('<h2 id="images">两种选择</h2>' + LEGACY +
                         '<figure data-architecture="overview decision">'
                         '<img alt="选择与后果" src="icon.png"><figcaption>示意</figcaption></figure>')
            self.assertIn('src="data:image/png;base64,', article.finish())


if __name__ == "__main__":
    unittest.main()
