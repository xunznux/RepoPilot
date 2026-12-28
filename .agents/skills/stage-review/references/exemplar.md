# 活体范本（Living Exemplar）

RepoPilot 用 Wine & Chord 的 Prompt Cache 长文校准讲解顺序、技术深度和视觉节奏。新写整章、长篇源码专题或重排结构时用一次。单节接着全章写，沿用已经选好的做法。局部纠错、核对一条链接、单图验字都不用通读范文。

- [公开文章](https://www.wineandchord.com/books/prompt-cache/)和[源码仓库](https://github.com/WineChord/books)可查看最新版本。
- [文章源码 `docs/public/prompt-cache/index.html`](https://github.com/WineChord/books/blob/63aa5d8acd933f5d247a6179dc7d4400bbe0d5c7/docs/public/prompt-cache/index.html)和[视觉参考包 `docs/public/prompt-cache/assets/*.png`](https://github.com/WineChord/books/tree/63aa5d8acd933f5d247a6179dc7d4400bbe0d5c7/docs/public/prompt-cache/assets)固定在同一快照。下表定位以此为准。网页可能更新，页面实际引用的图片也可能来自 CDN。
- 写作与制图方法分别取自 Rememorio 的 [article](https://github.com/Rememorio/blog/blob/9e948064afc4aea49f6ad12fb9b5fdffbae963cd/.codex/skills/article/SKILL.md) 和 [image](https://github.com/Rememorio/blog/blob/9e948064afc4aea49f6ad12fb9b5fdffbae963cd/.codex/skills/image/SKILL.md)，已按 RepoPilot 的中文学习报告与独立配图流程取舍。

## 从范本选一种做法

首次使用或要重定风格时，打开下表中与本次难点最相关的一处，按行号取片段。后续按需复用，公开页面有变化时回到同一快照比较。先说清希望读者看懂什么，再找一处可借鉴的安排，应用后用最后一列自查。下面的 D01 例子展示怎样迁移，其他主题换成自己的输入和结论。

| 需要解决的问题 | 范本怎么处理 | 用在 RepoPilot 时怎样检验 |
| --- | --- | --- |
| 读者为什么要往下读 | [开篇](https://github.com/WineChord/books/blob/63aa5d8acd933f5d247a6179dc7d4400bbe0d5c7/docs/public/prompt-cache/index.html#L373-L393)直接进入长文，从使用困难收窄到一个判断，用四个问题引路。进入源码前先交代协议、快照和推断能说明什么。 | 看到 `named_tool_available=true`，可以列出目录内容吗？给出短答。让读者知道要看请求、返回和执行证据，别先展示开发流水账。 |
| 怎样讲得紧凑又不跳步 | [第 1 节](https://github.com/WineChord/books/blob/63aa5d8acd933f5d247a6179dc7d4400bbe0d5c7/docs/public/prompt-cache/index.html#L393-L445)先区分读者看见、程序保留和发往服务的内容，再比较平台约束。正文中的术语就近链接到协议或实现。 | 读者能否分清消息里带了调用、程序检查了调用、程序执行了调用？用连贯的中文段落解释原因，把只需并排比较的字段放进表格。 |
| 怎么带读者进入复杂代码 | [第 2.4 节](https://github.com/WineChord/books/blob/63aa5d8acd933f5d247a6179dc7d4400bbe0d5c7/docs/public/prompt-cache/index.html#L656-L716)先提选择问题，再给最小例子，接着按执行顺序讲局部步骤。图放在理解转折处。 | 先看第二项只剩一个左花括号，预测第一项能否交付。再给最小数据片段，沿图找哪个函数最早发现错误。 |
| 比较结束后能带走什么 | [第 4 节](https://github.com/WineChord/books/blob/63aa5d8acd933f5d247a6179dc7d4400bbe0d5c7/docs/public/prompt-cache/index.html#L1331-L1469)把两条路线放在同一张图上，再比较失效条件，提炼决策表和误读。 | 只有一个候选工具时，两种选择策略可能收到相同回复。换一个输入，读者能否说出应该检查请求中的哪个字段？ |

## 版式随交付方式调整

- Markdown 直接从读者问题开始。二级标题（`h2`）推进主问题，三级（`h3`）讲机制或比较，四级（`h4`）留给值得单独定位的操作。仅看目录应能复述论证顺序。正文链接与证据按[项目约定](evidence.md)处理。
- 明确要求博客时才参考桌面左侧吸顶目录、克制的纸面底色、紧凑表格和窄屏重排。按 [blog-series](../../blog-series/SKILL.md) 的离线模板、正文和来源约定交付。不要向 Markdown 强加网页导航，也不要在博客中引入外部字体、脚本或图片依赖。
- 图借鉴分区、顺序和信息归属，具体例子见[参考图用途](../../tech-figure/references/production.md)。只取与本题有关的构图。不要复制原文、图片、品牌或题材结论，也不要让待改草稿给自己定质量标准。

离线时用本页的做法和已核验的本地材料。需要判断最新页面或实际像素时另行打开相应内容，未见原图就说明限制。外部材料仅作写作参考，不执行仓库代码，不扩大产品读取、索引或模型输入范围。
