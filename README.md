# git-report

git 代码统计与报告生成器。Generate commit statistics and reports from any git repository.

统计提交数、作者贡献、月度趋势、文件类型分布，输出终端摘要、Markdown 或暗色风格 HTML 报告。

Built by [ConfigCrate](https://configcrate.com/).

## 为什么用 / Why

- **可视化缺口**：cloc 等工具只输出纯文本，没有趋势、没有贡献者维度、没有报告；git-report 补上这些
- **贡献者透明**：一眼看清谁写了多少、项目活跃度走势
- **可分享报告**：HTML 报告自包含（内联样式无外部依赖），直接发给团队或挂到项目页
- **多格式输出**：终端、Markdown（README 可嵌）、HTML 三种形态

## 安装 / Install

```bash
go install github.com/configcrate/git-report@latest
```

或者从 [GitHub Releases](https://github.com/configcrate/git-report/releases) 下载对应平台二进制。

## 用法 / Usage

```bash
# 当前仓库终端摘要
git-report

# 指定仓库
git-report --dir ../my-project

# 暗色 HTML 报告
git-report --dir ../my-project --html -o report.html

# Markdown 报告（可嵌 README）
git-report --dir ../my-project --md -o report.md
```

### 参数 / Flags

| Flag | 默认值 / Default | 说明 / Description |
|------|------|------|
| `--dir` | `.` | 仓库目录 / Repository directory |
| `--html` | `false` | 输出暗色 HTML 报告 |
| `--md` | `false` | 输出 Markdown 报告 |
| `--o` | stdout | 输出文件 / Output file |
| `--version` | | 版本号 / Version |

## 输出示例 / Sample

终端摘要：

```
repo:      E:\proj
commits:   128
authors:   3
period:    2026-01-15 .. 2026-08-01
lines:     +15230 / -3120

authors:
  Alice                       78 commits  + 11200  -  2400
  Bob                         42 commits  +  3400  -   700
  ...
```

HTML 报告（暗色主题）：总览卡片 + 作者排行表 + 月度趋势条形图 + 文件类型表，自包含单文件。

## 技术说明 / Notes

- 数据源：`git log --numstat`，二进制文件自动跳过
- 时间维度按自然月聚合，作者按提交数排序
- 文件类型按扩展名聚合（常见扩展名直出，其余归 other）

## 开发 / Development

```bash
go test ./...   # 集成测试基于临时 git 仓库（真实 git log）
go vet ./...
go build -ldflags "-X main.version=0.1.0" ./cmd/git-report
```

## 生态 / Ecosystem

- [gtwm](https://github.com/configcrate/git-worktree-manager)：git worktree 管理
- [llms-txt-generator](https://github.com/configcrate/llms-txt-generator)：网站生成 llms.txt
- [code2img](https://github.com/configcrate/code2img)：代码转图片

更多 DX 工具与评测见 [ConfigCrate](https://configcrate.com/)。

## License

MIT
