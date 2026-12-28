"""在 scripts 目录运行 python3 -B -m unittest test_render，使用临时目录，不改博客。"""

from argparse import Namespace
from pathlib import Path
from tempfile import TemporaryDirectory
import unittest

import render


def figure(views):
    return (f'<figure data-architecture="{views}"><div class="diagram">程序收到回复</div>'
            '<figcaption>回复只有查询请求。</figcaption></figure>')


LEGACY = figure("types flow calls")
COMPLETE = figure("overview") + LEGACY + figure("decision")


def check(content, *, full=True):
    article = render.Article(None, full_article=full)
    article.feed('<h2 id="start">请求到了哪里</h2>' + content)
    return article.finish()


class BlogTest(unittest.TestCase):
    def test_example_renders_offline(self):
        root = render.TEMPLATE.parent
        opts = Namespace(body=root / "example-body.html", images=None, full_article=True,
                         title="模型与工具", topic="A & B", description="检查回复", day="D01")
        page = render.render(opts)
        self.assertIn("A &amp; B", page)
        self.assertIn('src="data:image/png;base64,', page)
        self.assertNotIn("{{body}}", page)
        self.assertNotIn('src="http', page)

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
