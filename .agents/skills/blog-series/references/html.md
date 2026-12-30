# 编排一页离线博客

## 生成

在 RepoPilot 根目录操作。完整博客在临时目录分别写[项目图解](../assets/example-project.html)和[技术视图](../assets/example-body.html)，每份 UTF-8 片段只写 `article` 内部。下面命令可直接试渲染教学样例。正式写作时换成本次正文和元数据。

同一份输入先用 `--check` 预检，再用 `--out` 生成临时页。两种模式互斥。

```sh
work=$(mktemp -d)
skill=.agents/skills/blog-series
render_repopilot_example() {
  python3 -B "$skill/scripts/render.py" --full-article \
    --day D01 --topic '模型与工具' --title '自检通过了，README 找到了吗？' \
    --description '跟着一次查目录的请求，看模型说了什么，程序又检查了什么。' \
    --project-body "$skill/assets/example-project.html" \
    --body "$skill/assets/example-body.html" "$@"
}
render_repopilot_example --check && render_repopilot_example --out "$work/d01.html"
```

- 新写或完整重制都用 `--full-article`。明确只要项目图解时只传 `--project-body`，只要技术视图时只传 `--body`。单视图稿先改写跨视图链接所在的句子，直接删掉样例的一个参数会留下失效锚点。只有旧版 `--body` 片段可省略 `--full-article`，沿用三项检查。
- [渲染器](../scripts/render.py)用[单页模板](../assets/page.html)生成共用标题、摘要和页脚，内嵌猫头标志，保留 C「奶油杏橙 / 更浅」页眉。双视图默认打开项目图解，页眉可切换正文、目录和阅读时间。普通锚点和 CSS 让禁用脚本后仍能切换，不支持 `:has()` 的旧浏览器顺序显示两篇。
- 预检在内存中完成同一遍渲染，核对标题、图意标记、锚点及图片文件。图片只查位置和格式签名，原始字节含元数据都会嵌入。先核对公开范围，按[读者检查](review.md)另验解码、方向和结论。输出只建新文件，目标已存在时换临时路径。
- 完整检查后才把成品放到约定路径。修订旧页先比对内容和锚点。仅改错字或样式时直接小范围修正，不强迫旧页换模板、补标记或全文重生成。遇到范围外的旧图缺口另报。

## 正文

- 直接以段落开篇。标题放在顶层，从 `h2` 开始逐层展开。每个 `h2` 带唯一的小写英文语义 `id`，可含数字和连字符。机制用 `h3`，值得定位的具体步骤才用 `h4`。需要进目录的标题及其各级父标题都要有锚点，标题只用文字。保留旧锚点。
- 正文只链接本篇 `#锚点`。两边目录独立编号，正文 `id` 全页唯一，避开模板和切换入口 `view-project`、`view-technical`。项目图解第②步 `project-request` 可链到 `#outbound`，技术视图该节链回 `#project-request`。脚本检查目标存在且双方正文各有跨视图链接。逐步核对是否回到同一件事。
- 强调用 `strong` 或少量 `mark`。选读内容用 `details` 和有具体问题的 `summary`。不要另加脚本、外链样式、外部字体、代码块或 Markdown。只有明确一起部署时才在页脚另加已有文章的相对链接，逐一从交付位置打开。
- 长标识符在单词间插入 `<wbr>`。表格外包 `<div class="table-scroll">`，单行 `thead` 用 `th scope="col"`，`tbody` 各行配相同数量的 `td`。模板从表头生成手机列名。复杂表格和无脚本页面可聚焦表格外框，用方向键在表内滚动。

## 配图标记与组件

`figure` 用 `data-architecture` 标出[实际图意](figures.md)，多项用空格分开。两边各自覆盖 `overview calls flow decision`，技术视图另需 `types`。每幅标记图有实际图形和一个直接隶属该图的非空 `figcaption`。折叠区只放补充材料，关键图、图注和判断在正文直接可见。

- 网页图用 `div.diagram`，用 `.box` 嵌套说明包含，`.down` 写方向和动作，`.pair` 比较两项。`.symbol` 只在技术视图标技术名。发送与返回可用 `.exchange`、`.send` 和 `.reply`。判断用 `.fork`。直接子项每轮按 `.box` 条件、`.warn` 停止原因、`.down` 继续条件排列，最后接 `.ok` 结果。
- 外部原图只用本次核实可公开的 PNG、JPEG 或 WebP。写 `<img src="flow.png" alt="第二项参数截断时，适配器退回整条消息">`，命令加 `--images` 指向单独的图片目录，文件名不含路径。替代文本说明图中实际关系。简单几何可用内联 SVG，带 `viewBox` 和具体 `aria-label`，纯装饰可用 `aria-hidden="true"`。长文字用可换行的 HTML。
- 看得见的内容只留读者需要的事实。图片、标题、摘要、页面源码也要排查内部路径、原始会话、密钥、个人评价和编辑痕迹。
