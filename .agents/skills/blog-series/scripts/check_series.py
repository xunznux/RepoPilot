"""按阅读顺序传入同目录的双视图成品。离线检查篇目、双向对照图和最终锚点。"""

import argparse
from html.parser import HTMLParser
from pathlib import Path
import re

from render import ensure


class Page(HTMLParser):
    def __init__(self, path):
        super().__init__()
        self.name = path.name
        self.ids = set()
        self.links = []
        self.chapters = []
        self.peers = {}
        self.pane = self.figure = self.navigation = None
        self.feed(path.read_text(encoding="utf-8"))
        self.close()

    def handle_starttag(self, tag, attrs):
        a = dict(attrs)
        key = a.get("id")
        classes = a.get("class", "").split()
        if key:
            ensure(key not in self.ids, f"{self.name} 重复锚点 #{key}")
            self.ids.add(key)
        if tag == "article":
            self.pane = a.get("data-pane")
        if tag == "figure" and "data-peer" in a:
            self.figure = key
            self.peers[key] = (self.pane, a["data-peer"], [])
        if "chapters" in classes:
            self.navigation = (a.get("data-pane"), [])
            self.chapters.append(self.navigation)
        if tag == "a":
            target = a["href"]
            self.links.append(target)
            if "peer" in classes:
                ensure(self.figure, f"{self.name} 图外出现对照链接")
                self.peers[self.figure][2].append(target)
            if self.navigation:
                self.navigation[1].append(target)
        elif self.navigation and a.get("aria-current") == "page":
            self.navigation[1].append(None)

    def handle_endtag(self, tag):
        if tag == "div":
            self.navigation = None
        elif tag == "article":
            self.pane = None
        elif tag == "figure":
            self.figure = None

    def check(self, pages):
        # 验证最终 href，防止只改元数据、只修一处导航或生成后挪错文件。
        panes = ("project", "technical")
        expected = [
            (pane, [None if key == self.name else f"{key}#view-{pane}" for key in pages])
            for pane in panes
        ]
        ensure(self.chapters == expected * 2, f"{self.name} 篇首或篇尾的顺序、当前篇或目标视图有误")
        for target in self.links:
            file, _, key = target.partition("#")
            other = pages.get(file or self.name)
            ensure(other and key in other.ids, f"{self.name} 无效链接 {target}")
        for key, (pane, peer, links) in self.peers.items():
            other = self.peers.get(peer)
            ensure(other and pane in panes and other[0] != pane and other[1] == key and links == ["#" + peer],
                   f"{self.name} 对照图 #{key} 未双向定位到 #{peer}")


def check_series(paths):
    ensure(len(paths) >= 2 and len({p.resolve().parent for p in paths}) == 1, "请按顺序传入同目录的全部篇目")
    pages = {}
    for path in paths:
        ensure(re.fullmatch(r"d[0-9]{2}\.html", path.name) and path.name not in pages,
               f"文件名重复或不符合 d01.html 格式：{path.name}")
        pages[path.name] = Page(path)
    for page in pages.values():
        page.check(pages)
    return f"{len(pages)} 篇，{sum(len(p.links) for p in pages.values())} 个链接，{sum(len(p.peers) for p in pages.values()) // 2} 组成对图"


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("files", type=Path, nargs="+")
    try:
        print(check_series(parser.parse_args().files))
    except (OSError, ValueError) as exc:
        parser.error(str(exc))
