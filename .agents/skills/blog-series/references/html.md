# 编排一页离线博客

## 生成

在 RepoPilot 根目录操作。先在临时目录写重新编排的 UTF-8 正文片段，只写 `article` 内部。若要试渲染，下面命令直接使用[教学样例](../assets/example-body.html)。正式写作时将 `--body` 换成本次正文，并换掉示例元数据。样例展示一种讲法，不能代替目标章的取材。

```sh
work=$(mktemp -d)
skill=.agents/skills/blog-series
python3 "$skill/scripts/render.py" --full-article \
  --day D01 --topic '模型与工具' --title '自检通过了，README 找到了吗？' \
  --description '跟着一次查目录的请求，看模型说了什么，程序又检查了什么。' \
  --body "$skill/assets/example-body.html" --out "$work/d01.html"
```

- 新写或完整重制的博客都用 `--full-article`。默认模式保留旧片段的三项检查，不能用它绕过新篇验收。脚本只创建新文件，输出目标已存在时另选临时路径。
- [渲染器](../scripts/render.py)把正文放入[单页模板](../assets/page.html)，生成标题、摘要、阅读时间、目录和页脚，并内嵌猫头标志。保留 C「奶油杏橙 / 更浅」页眉效果。脚本只核对结构，图的方向、用词和结论按[读者检查](review.md)另验。
- 完整检查后才把成品放到约定路径。修订旧页先比对内容和锚点。仅改错字或样式时直接小范围修正，不强迫旧页换模板、补标记或全文重生成。遇到范围外的旧图缺口另报。

## 正文

- 直接以段落开篇。标题放在顶层，从 `h2` 开始逐层展开。每个 `h2` 带唯一的小写英文语义 `id`，可含数字和连字符。机制用 `h3`，值得定位的具体步骤才用 `h4`。需要进目录的标题及其各级父标题都要有锚点，标题只用文字。保留旧锚点。
- 正文链接限本篇 `#锚点`。强调用 `strong` 或少量 `mark`。选读内容用 `details` 和有具体问题的 `summary`。不要另加脚本、外链样式、外部字体、代码块或 Markdown。只有明确一起部署时才在页脚另加已有文章的相对链接，逐一从交付位置打开。
- 长标识符在单词间插入 `<wbr>`。表格外包 `<div class="table-scroll">`，单行 `thead` 用 `th scope="col"`，`tbody` 各行配相同数量的 `td`。模板从表头生成手机列名。复杂表格和无脚本页面用表格内部滚动。

## 配图标记与组件

`figure` 的 `data-architecture` 按[实际图意](figures.md)选择 `overview types flow calls decision` 中的一项或多项，以空格分开。整篇集齐五项，合图的各部分能单独辨认。每幅标记图有实际图形和一个直接隶属该图的非空 `figcaption`。折叠区只放补充材料，关键图、图注和判断在正文直接可见。

- 网页图用 `div.diagram`，用 `.box` 嵌套说明包含，`.symbol` 标技术名，`.down` 写方向和动作，`.pair` 比较两项。发送与返回可用 `.exchange`、`.send` 和 `.reply`。判断用 `.fork`。直接子项每轮按 `.box` 条件、`.warn` 停止原因、`.down` 继续条件排列，最后接 `.ok` 结果。参考样例按需要取一段。
- 外部原图只用本次核实可公开的 PNG、JPEG 或 WebP。写 `<img src="flow.png" alt="第二项参数截断时，适配器退回整条消息">`，命令加 `--images` 指向单独的图片目录，文件名不含路径。替代文本说明图中实际关系。简单几何可用内联 SVG，带 `viewBox` 和具体 `aria-label`，纯装饰可用 `aria-hidden="true"`。长文字用可换行的 HTML。
- 看得见的内容只留读者需要的事实。图片、标题、摘要、页面源码也要排查内部路径、原始会话、密钥、个人评价和编辑痕迹。
