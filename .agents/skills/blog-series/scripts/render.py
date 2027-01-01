"""把项目图解和技术视图装进同一份离线博客，也可单独检查旧稿。只用 Python 标准库。"""

import argparse
import base64
from dataclasses import dataclass, field
from html import escape
from html.parser import HTMLParser
from pathlib import Path
import re


TEMPLATE = Path(__file__).resolve().parents[1] / "assets" / "page.html"
TAGS = set("""p h2 h3 h4 ol ul li dl dt dd blockquote strong em mark small br wbr
    figure figcaption img details summary div span a b i time table thead tbody
    tr th td svg path rect circle line polyline ellipse g""".split())
ATTRS = set("""class id lang aria-label aria-hidden role scope colspan rowspan
    viewbox d x y x1 y1 x2 y2 width height cx cy r rx ry points transform
    stroke-width stroke-linejoin stroke-linecap stroke-dasharray opacity""".split())
VOID = {"br", "wbr", "img"}
HEADING_DEPTH = {"h2": 0, "h3": 1, "h4": 2}
ARCHITECTURE = {
    "overview": "项目全貌", "types": "关键结构体", "flow": "数据流转",
    "calls": "方法调用", "decision": "决策分支",
}
LEGACY_VIEWS = ("types", "flow", "calls")
PROJECT_VIEWS = ("overview", "calls", "flow", "decision")
# 只拦常见的误粘贴。人工仍要复读正文、元数据和图片。
PRIVATE = re.compile(
    r"file:/{2}|/(?:Users|home|private/tmp)/|[A-Z]:\\Users\\|"
    r"docs/architecture/|(?:PROGRESS|DECISIONS|AGENTS)\.md|\.go#L\d+|"
    r"feishu\.cn/|RP_[A-Z_]+_(?:KEY|TOKEN)|Authorization:\s*Bearer|"
    r"\b(?:sk-|ghp_)[\w-]{16,}|```", re.I
)


def ensure(ok, reason):
    if not ok:
        raise ValueError(reason)


def embed(root, name):
    # 只接受显式指定的图片目录下的一层普通文件，避免意外内联其他资料。
    ensure(root and re.fullmatch(r"[\w.-]+\.(png|jpe?g|webp)", name, re.I), "请指定图片目录及合法文件名")
    path = root / name
    ensure(path.is_file() and not path.is_symlink(), "图片缺失或为符号链接")
    data = path.read_bytes()
    if data.startswith(b"\x89PNG\r\n\x1a\n"):
        fmt = "png"
    elif data.startswith(b"\xff\xd8\xff"):
        fmt = "jpeg"
    elif data.startswith(b"RIFF") and data[8:12] == b"WEBP":
        fmt = "webp"
    else:
        raise ValueError("图片格式无法识别")
    return "data:image/" + fmt + ";base64," + base64.b64encode(data).decode("ascii")


@dataclass
class Heading:
    key: str
    title: str = ""
    children: list = field(default_factory=list)


def render_toc(headings, prefix=""):
    """在生成时写好完整目录，离线且关闭脚本时也能逐层跳转。"""
    items = []
    for i, heading in enumerate(headings, 1):
        number = f"{prefix}.{i}" if prefix else f"{i:02}"
        label = escape(heading.title.strip())
        link = f'<a href="#{heading.key}"><span>{number}</span>{label}</a>'
        nested = render_toc(heading.children, number) if heading.children else ""
        items.append(f"<li>{link}{nested}</li>")
    return "<ol>" + "\n".join(items) + "</ol>"


class Article(HTMLParser):
    """重建有限的正文标记，不把原稿中的脚本或任意属性带进页面。"""

    def __init__(self, images, full_article=False, *, project=False):
        super().__init__()
        self.images = images
        self.full_article = full_article
        self.project = project
        self.stack, self.out, self.words, self.headings = [], [], [], []
        self.parents = []
        self.heading = None
        self.ids, self.links = set(), {}
        self.peers, self.cases = {}, {}
        self.peer = None
        self.covered = set()
        self.views = set()
        self.has_graphic = self.has_caption = self.caption_seen = False
        self.diagram_depth = 0

    def handle_starttag(self, tag, attrs):
        ensure(tag in TAGS and self.heading is None, f"不支持此处的 <{tag}>，标题只用文字")
        a = dict(attrs)
        ensure(len(a) == len(attrs), "属性重名")
        if self.project:
            ensure("symbol" not in (a.get("class") or "").split(),
                   "项目图解请用职责和动作标注节点，源码标识放到技术视图")
        if tag == "figure":
            ensure("figure" not in self.stack, "请将图分开放置")
            if "data-peer" in a:
                ensure(a.get("id") and a.get("data-architecture") and "details" not in self.stack,
                       "对照图需要 id、图意和可直接定位的正文位置")
        if tag == "figcaption" and self.views:
            ensure(self.stack[-1] == "figure" and not self.caption_seen,
                   "每幅架构图只能有一个直接放在 figure 内的 figcaption")
            self.caption_seen = True
        if tag == "details" and self.views and "details" not in self.stack:
            # 把补充图整体放进折叠区即可，避免图形或关键说明被单独藏起来。
            ensure(not self.full_article, "请将图内的折叠内容移到 figure 外")
        for k, value in attrs:
            ensure(value and value.strip() and not PRIVATE.search(value), "属性为空或可能包含内部信息")
            if k == "data-architecture" and tag == "figure":
                self.views = set(value.split())
                ensure(self.views <= ARCHITECTURE.keys(),
                       "架构图标记可选 " + "、".join(ARCHITECTURE) + "，以空格分开")
                self.has_graphic = self.has_caption = self.caption_seen = False
            elif k == "data-peer" and tag == "figure":
                ensure(re.fullmatch("[a-z][a-z0-9-]*", value), "对照图锚点无效")
                self.peers[a["id"]] = value
                self.peer = value
            elif k == "data-case" and tag == "div" and "case" in a.get("class", "").split():
                ensure(self.views and re.fullmatch("[a-z][a-z0-9-]*", value), "请在图中使用有效的分支标识")
            elif k == "href" and tag == "a":
                ensure(re.fullmatch(r"#[a-z][a-z0-9-]*", value),
                       f"正文第 {self.getpos()[0]} 行只允许链接本篇的有效锚点")
                # 总图常先链接到后面的实现。等全文读完再判断，保留首次引用的行号。
                self.links.setdefault(value[1:], self.getpos()[0])
            elif k in ("src", "alt") and tag == "img":
                continue
            elif k in ("fill", "stroke"):
                ensure(re.fullmatch(r"none|currentColor|#[0-9a-fA-F]{3,8}", value), "图形请使用纯色")
            else:
                ensure(k in ATTRS, f"不支持属性 {k}")
        if self.peer and tag == "div" and "case" in a.get("class", "").split():
            cases = self.cases.setdefault(self.peer, [])
            ensure(a.get("data-case") and a["data-case"] not in cases, "成对图内的分支需有唯一的 data-case")
            cases.append(a["data-case"])
        if self.views and "figcaption" not in self.stack:
            # 空容器不会显示内容，等读到图中文字或实际图形再计入。
            if tag == "div" and "diagram" in a.get("class", "").split():
                self.diagram_depth = len(self.stack) + 1
            if tag == "img" or ("svg" in self.stack and tag in {"path", "rect", "circle", "line", "polyline", "ellipse"}):
                self.has_graphic = True
        if "id" in a:
            key = a["id"]
            ensure(re.fullmatch("[a-z][a-z0-9-]*", key) and key not in self.ids, "正文锚点无效或重名")
            self.ids.add(key)
        if tag in HEADING_DEPTH:
            depth = HEADING_DEPTH[tag]
            ensure(not self.stack and depth <= len(self.parents), "正文标题需在顶层，按 h2、h3、h4 逐层展开")
            ensure(depth > 0 or "id" in a, "h2 需带稳定的语义 id")
            # 遇到同级标题就结束上一段。无锚点的小标题不进目录，也不能借用上一节的父级。
            del self.parents[depth:]
            # 不进目录的标题也必须是非空纯文字。只有带锚点的标题可作为目录父项。
            self.heading = Heading(a.get("id", ""))
            if self.heading.key:
                ensure(not depth or self.parents[-1] is not None, "进入目录的小标题需要上级标题也带 id")
                siblings = self.parents[-1].children if depth else self.headings
                siblings.append(self.heading)
            self.parents.append(self.heading if self.heading.key else None)
        if tag == "div" and "table-scroll" in a.get("class", "").split():
            # 禁用脚本或使用复杂表头时，宽表仍可通过键盘聚焦并横向滚动。
            a["tabindex"] = "0"
        if tag == "a":
            ensure("href" in a, "链接缺少目标")
        if tag == "img":
            ensure("alt" in a and "src" in a, "图片需提供文件名和替代文本")
            a["src"] = embed(self.images, a["src"])
        if tag == "svg":
            ensure("viewbox" in a and ("aria-label" in a or a.get("aria-hidden") == "true"), "SVG 需有画布和无障碍说明")
        props = "".join(' {}="{}"'.format("viewBox" if k == "viewbox" else k, escape(v)) for k, v in a.items())
        self.out.append(f"<{tag}{props}>")
        if tag not in VOID:
            self.stack.append(tag)

    def handle_startendtag(self, tag, attrs):
        self.handle_starttag(tag, attrs)
        if tag not in VOID:
            self.handle_endtag(tag)

    def handle_endtag(self, tag):
        ensure(self.stack and tag == self.stack.pop(), f"未配对的结束标签 </{tag}>")
        if tag in HEADING_DEPTH and self.heading is not None:
            ensure(self.heading.title.strip(), "标题不能为空")
            self.heading = None
        if self.diagram_depth > len(self.stack):
            self.diagram_depth = 0
        if tag == "figcaption" and self.peer:
            label = "对照技术视图" if self.project else "对照项目图解"
            self.out.append(f'<a class="peer" href="#{self.peer}">{label} ↗</a>')
            self.links.setdefault(self.peer, self.getpos()[0])
        if tag == "figure" and self.views:
            self.peer = None
            ensure(self.has_graphic and self.has_caption, "架构图需要图形和非空的 figcaption 图注")
            # 折叠区可以另放补充图。新文章的主线必须不展开答案也能读到。
            if not self.full_article or "details" not in self.stack:
                self.covered.update(self.views)
            self.views.clear()
        self.out.append(f"</{tag}>")

    def handle_data(self, data):
        self.out.append(escape(data, quote=False))
        self.words.append(data)
        if self.heading is not None:
            self.heading.title += data
        if self.views and data.strip():
            if "figcaption" in self.stack:
                self.has_caption = True
            elif self.diagram_depth:
                self.has_graphic = True

    def finish(self, other_ids=None):
        self.close()
        ensure(not self.stack, "存在未闭合的标签")
        targets = self.ids if other_ids is None else self.ids | other_ids
        for key, line in self.links.items():
            ensure(key in targets, f"正文第 {line} 行含失效锚点 #{key}")
        if other_ids is not None:
            ensure(other_ids.intersection(self.links), "请在正文中链接到另一视图的对应步骤")
        ensure(self.headings, "缺少有效的二级标题")
        # 两个视图各自验收。这里只查漏项，关系是否属实还需对照原稿和实现。
        required = ARCHITECTURE if self.full_article else LEGACY_VIEWS
        if self.project:
            required = PROJECT_VIEWS
        missing = [ARCHITECTURE[key] for key in required if key not in self.covered]
        ensure(not missing, "请在正文补齐图解并标注 data-architecture，缺少" + "、".join(missing))
        return "".join(self.out)


def reading_minutes(article):
    words = "".join(article.words)
    ensure(words.strip() and not PRIVATE.search(words), "请检查空白内容、内部信息或代码块")
    # 阅读时间只作提示，按每分钟约 300 个非空白字符估算。
    return max(1, (len(re.sub(r"\s+", "", words)) + 299) // 300)


def series_navigation(chapters, day, dual):
    """用同一份有序书目生成离线导航。只从开发日推导相邻文件名。"""
    if not chapters:
        return ""
    items = {}
    for entry in chapters:
        key, _, label = entry.partition("=")
        ensure(re.fullmatch(r"D[0-9]{2}", key) and label.strip() and not PRIVATE.search(label),
               "篇目格式如 D01=模型自检")
        ensure(key not in items, "系列开发日重复")
        items[key] = escape(label.strip())
    ensure(day in items and len(items) >= 2, "系列需要本篇和至少一篇已完成的邻篇")
    rows = []
    for pane in (["project", "technical"] if dual else [""]):
        attr = f' data-pane="{pane}"' if pane else ""
        suffix = f"#view-{pane}" if pane else ""
        links = []
        for key, title in items.items():
            target = f"{key.lower()}.html{suffix}"
            label = f'<b>{key}</b>{title}'
            links.append(f'<span aria-current="page">{label}</span>' if key == day
                         else f'<a href="{target}">{label}</a>')
        rows.append(f'<div class="chapters"{attr}>{"".join(links)}</div>')
    return '<div class="series" role="navigation" aria-label="系列文章">' + "".join(rows) + '</div>'


def render(args):
    template = TEMPLATE.read_text(encoding="utf-8")
    for field in (args.title, args.topic, args.description):
        ensure(field.strip() and not PRIVATE.search(field), "请检查空白内容、内部信息或代码块")
    project = getattr(args, "project_body", None)
    full = getattr(args, "full_article", False)
    ensure(project or args.body, "请提供 --project-body 或 --body")
    ensure(not project or full, "项目图解需要 --full-article")
    sources = []
    if project:
        sources.append(("project", "项目图解", project))
    if args.body:
        sources.append(("technical", "技术视图", args.body))
    dual = len(sources) == 2

    # 保留原页的正文锚点。两个视图共享地址栏，先读完双方再检查跨视图引用。
    reserved = set(re.findall(r'\bid="([^"]+)"', template))
    if dual:
        reserved.update({"view-project", "view-technical", "reader-project", "reader-technical"})
    pages = {}
    ids = set()
    for key, label, source in sources:
        article = Article(args.images, full, project=key == "project")
        try:
            article.feed(source.read_text(encoding="utf-8"))
            ensure(reserved.isdisjoint(article.ids), "正文锚点与模板冲突")
            ensure(ids.isdisjoint(article.ids), "两个视图的正文锚点不能重名")
        except ValueError as exc:
            raise ValueError(f"{label} · {exc}") from exc
        ids.update(article.ids)
        pages[key] = article

    # 链接到另一视图里的任意有效锚点仍可能跳错图。对照图及可切换的条件都要逐项配对。
    for key, article in pages.items():
        other = pages.get("technical" if key == "project" else "project")
        for current, peer in article.peers.items():
            ensure(other and other.peers.get(peer) == current,
                   f"对照图 #{current} 与 #{peer} 必须在两视图中互指")
            ensure(article.cases.get(peer) == other.cases.get(current),
                   f"对照图 #{current} 与 #{peer} 的分支标识和顺序需一致")

    body = toc = minutes = skip = switch = back = end = ""
    for key, label, _ in sources:
        article = pages[key]
        try:
            content = article.finish(ids - article.ids if dual else None)
            duration = reading_minutes(article)
        except ValueError as exc:
            raise ValueError(f"{label} · {exc}") from exc
        target = f"reader-{key}" if dual else "reader:body"
        attr = f' data-pane="{key}"' if dual else ""
        skip += f'<a class="skip"{attr} href="#{target}">跳至正文</a>'
        # 切换视图落在篇首，保留标题和移动端目录。跳至正文才越过它们。
        top = f"view-{key}" if dual else "top"
        anchor = f' id="{top}"' if dual else ""
        if dual:
            switch += f'<a href="#{top}" aria-controls="{target}">{label}</a>'
        minutes += f'<span{attr}{anchor}>约 {duration} 分钟</span>'
        back += f'<a class="back"{attr} href="#{top}">↑　回到篇首</a>'
        end += f'<a{attr} href="#{top}">回到篇首 ↑</a>'
        toc += f'<div{attr}>{render_toc(article.headings)}</div>'
        body += (f'<article id="{target}"{attr} aria-label="{label}" tabindex="-1">\n'
                 f'{content}\n</article>\n')
    if dual:
        switch = f'<div class="modes" role="navigation" aria-label="阅读视图">{switch}</div>'
    parts = dict(day=args.day, title=escape(args.title), topic=escape(args.topic),
                 series=series_navigation(getattr(args, "chapter", None), args.day, dual),
                 logo=embed(TEMPLATE.parent, "repopilot.png"),
                 description=escape(args.description), minutes=minutes, toc=toc, body=body,
                 skip=skip, switch=switch, back=back, end=end)
    return re.sub(r"\{\{(\w+)\}\}", lambda m: parts[m[1]], template)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    for name in ("day", "topic", "title", "description"):
        parser.add_argument("--" + name, required=True)
    parser.add_argument("--body", type=Path, help="技术视图的 HTML 片段，兼容原单视图正文")
    parser.add_argument("--project-body", type=Path, help="项目图解需加 --full-article，同传 --body 时生成双视图")
    parser.add_argument("--images", type=Path, help="本次确认可公开的配图目录")
    parser.add_argument("--chapter", action="append", help="同目录内已完成的篇目，按顺序重复传入 D01=模型自检 等")
    parser.add_argument("--full-article", action="store_true",
                        help="完整博客需在折叠区外画清项目全貌、结构、数据流、调用和决策。省略时兼容旧片段")
    mode = parser.add_mutually_exclusive_group(required=True)
    mode.add_argument("--check", action="store_true", help="只检查结构、引用和图片文件，不写网页")
    mode.add_argument("--out", type=Path, help="新建 .html 文件，不覆盖已有网页")
    args = parser.parse_args()
    try:
        ensure(re.fullmatch(r"D\d{2}(?:-D\d{2})?", args.day), "开发日格式如 D01 或 D01-D07")
        if args.out:
            ensure(args.out.suffix.lower() == ".html", "仅输出 HTML")
        # 预检也走一次完整渲染，包括图片内嵌和模板锚点冲突检查。
        page = render(args)
        if args.check:
            print("正文结构、页内引用与图片文件检查通过，未写入 HTML。")
            return
        args.out.parent.mkdir(parents=True, exist_ok=True)
        with args.out.open("x", encoding="utf-8") as dest:
            dest.write(page)
    except (OSError, ValueError) as exc:
        parser.error(str(exc))


if __name__ == "__main__":
    main()
