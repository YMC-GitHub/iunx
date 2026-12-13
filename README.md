# iunx

批量文件统一重命名、图片处理与 AES 加解密工具。

`iunx` 支持自动续号批量重命名、文件名前后缀增删、按正则删除片段、
JPEG/PNG 压缩、PDF 转图片，以及 AES-CTR 加解密。

- 语言：Go（单 `main` 包）
- 平台：Linux / WSL / Windows（PDF 转图片依赖 `pdftocairo`）
- 二进制回退名：`iunx`

---

## 功能

- **自动续号重命名** —— 永不覆盖，从已存在最大编号 + 1 开始，
  写入 `uni.log` 以便撤销
- **撤销** —— 按 `uni.log` 反向恢复 `uni` 的重命名（支持 `--dry-run` 与 `--clean-log`）
- **批量重命名** —— 按 `前缀_编号.扩展名`（不检测已有序号）
- **检测 / 编号 / 预览** —— 输出最大编号、编号序列、预览新文件名或新完整路径
- **文件名编辑** —— 添加/移除前缀、后缀，按正则删除片段
- **图片压缩** —— 重新编码 JPEG（`--quality`）或 PNG，输出 `*-compressed.*`
- **PDF 转图片** —— 通过 `pdftocairo` 转为 PNG/JPEG，输出 `*-converted-<页码>.*`
- **AES-CTR 加解密** —— 用密码加解密文件，可选处理完删除源文件
- **全面支持 dry-run** —— 预览编辑、压缩、转换、撤销

---

## 安装

```bash
# 从源码构建
go build -o iunx .

# 或安装到 $GOBIN / $GOPATH/bin
go install .
```

PDF 转图片需要 `pdftocairo`（poppler-utils 提供）：

```bash
# Alpine
apk add --no-cache poppler-utils

# Debian / Ubuntu
sudo apt install poppler-utils

# Windows
# 安装 poppler for Windows 并加入 PATH
```

---

## 用法

```
iunx --cmd <命令> [选项]
iunx help <命令>
```

### 命令

| 命令 | 说明 |
|---|---|
| `uni` | 自动续号重命名（永不覆盖，写入 `uni.log`） |
| `uni/undo` | 按 `uni.log` 反向恢复（支持 `--dry-run`） |
| `rename` | 按 `前缀_编号.扩展名` 批量重命名（不检测已有序号） |
| `detect` | 输出已存在最大编号与下一个可用编号 |
| `index` | 输出编号序列（不涉及文件操作） |
| `name` | 预览重命名后应生成的新文件名 |
| `name/list` | 列出当前目标文件的现有文件名 |
| `name/edit/add` | 给文件名添加前缀/后缀（支持 `--dry-run`） |
| `name/edit/del` | 从文件名移除前缀/后缀/正则片段（支持 `--dry-run`） |
| `jpg/compress` | 压缩 JPEG（`--quality`，输出 `*-compressed.jpg`） |
| `png/compress` | 压缩 PNG（输出 `*-compressed.png`） |
| `pdf2png` | 通过 `pdftocairo` 将 PDF 转为图片（PNG/JPEG） |
| `path` | 预览重命名后应生成的新完整路径 |
| `path/list` | 列出当前目标文件的现有完整路径 |
| `encode` | AES-CTR 加密目标文件（需 `--password`） |
| `decode` | 解密 `.enc` 文件（需 `--password`，自动只处理加密后缀） |

### 共用参数

| 参数 | 说明 | 默认值 |
|---|---|---|
| `-i, --image-dir <dir>` | 目标目录 | `images` |
| `-e, --file-suffix-pattern <list>` | 逗号分隔的后缀过滤 | `jpeg,jpg,png` |
| `--file-name-pattern <kw>` | 文件名关键词过滤 | `*` |
| `-h, --help` | 显示帮助 | — |
| `-v, --version` | 显示版本 | — |
| `--author` | 显示作者 | — |

### 编号参数（`uni`/`rename`/`detect`/`index`/`name`/`path` 使用）

| 参数 | 说明 | 默认值 |
|---|---|---|
| `-p, --name-prefix <s>` | 重命名前缀 | `iunx` |
| `-s, --index-start <n>` | 起始编号 | `1` |
| `-l, --index-max-length <n>` | 编号长度 | `4` |
| `-f, --index-fill-text <s>` | 补位字符 | `0` |

### `uni.log` 参数（`uni`、`uni/undo` 使用）

| 参数 | 说明 | 默认值 |
|---|---|---|
| `--log-file <path>` | `uni` 日志路径 | `<目标目录>/uni.log` |
| `--clean-log` | `undo` 成功后从日志移除已恢复条目 | `false` |

### 编辑参数（`name/edit/add`、`name/edit/del` 使用）

| 参数 | 说明 | 默认值 |
|---|---|---|
| `--prefix <s>` | 添加/移除的前缀 | 空 |
| `--suffix <s>` | 添加/移除的后缀（扩展名前） | 空 |
| `--text-pattern <re>` | 要删除的正则（任意位置匹配） | 空（忽略） |

### 压缩参数（`jpg/compress`、`png/compress` 使用）

| 参数 | 说明 | 默认值 |
|---|---|---|
| `--quality <n>` | JPEG 质量 1..100 | `80` |
| `--compressed-suffix <s>` | 压缩后文件名后缀 | `-compressed` |

### PDF 参数（`pdf2png` 使用）

| 参数 | 说明 | 默认值 |
|---|---|---|
| `--format <fmt>` | 输出格式：`png`、`jpg`、`jpeg` | `png` |
| `--dpi <n>` | 渲染 DPI | `200` |
| `--converted-suffix <s>` | 转换后文件名后缀 | `-converted` |

### 通用预览

| 参数 | 说明 | 默认值 |
|---|---|---|
| `--dry-run` | 仅预览，不落盘（编辑/压缩/转换/撤销） | `false` |

### 加解密参数（`encode`、`decode` 使用）

| 参数 | 说明 | 默认值 |
|---|---|---|
| `--password <pwd>` | 加解密密码（必填） | — |
| `--safe-file-suffix <s>` | 加密后缀 | `enc` |
| `--clean` | 加密后删原文 / 解密后删加密文件 | `false` |

---

## 示例

### 自动续号重命名

```bash
iunx --cmd uni -i images -p iunx -l 4 -e jpg,png
```

### 撤销

```bash
# 预览
iunx --cmd uni/undo -i images --dry-run

# 执行
iunx --cmd uni/undo -i images

# 同时从日志移除已恢复条目
iunx --cmd uni/undo -i images --clean-log
```

### 添加前后缀

```bash
# 预览
iunx --cmd name/edit/add -i images --prefix "2026-" --suffix "-done" --dry-run

# 执行
iunx --cmd name/edit/add -i images --prefix "2026-" --suffix "-done"
```

### 移除前后缀/正则片段

```bash
iunx --cmd name/edit/del -i images --prefix "2026-" --suffix "-done" --text-pattern "-copy" --dry-run
iunx --cmd name/edit/del -i images --text-pattern '-?\d{8}' --dry-run
```

### 压缩 JPEG

```bash
iunx --cmd jpg/compress -i images -e jpg,jpeg --quality 80
iunx --cmd jpg/compress -i images -e jpg --quality 60 --dry-run
```

### 压缩 PNG

```bash
iunx --cmd png/compress -i images -e png
iunx --cmd png/compress -i images -e png --dry-run
```

### PDF 转图片

```bash
iunx --cmd pdf2png -i images -e pdf --format png --dpi 200
iunx --cmd pdf2png -i images -e pdf --format jpg --dpi 150 --dry-run
```

### 检测 / 编号 / 预览

```bash
iunx --cmd detect -i images -p iunx
iunx --cmd index  -i images -s 1 -l 4 -f 0
iunx --cmd name   -i images -p iunx -s 1 -l 4
iunx --cmd path   -i images -p iunx -s 1 -l 4
```

### 加密 / 解密

```bash
# 加密并删除原文
iunx --cmd encode -i images --password "secret" --clean

# 解密并删除加密文件
iunx --cmd decode -i images --password "secret" --clean
```

### 帮助与版本

```bash
iunx help
iunx help uni/undo
iunx --version
iunx --author
```

---

## 行为细节

### `uni` 与 `uni.log`

`uni` 扫描目标目录中形如 `前缀_<数字>.<扩展名>` 的文件，检测**已存在的最大编号**，
然后从 `最大编号+1` 开始按排序依次重命名匹配文件。每次重命名都会追加到
`uni.log`，格式为：

```
uni: <旧名> -> <新名>
```

日志路径默认为 `<目标目录>/uni.log`，可用 `--log-file` 覆盖。

### `uni/undo`

读取 `uni.log`，**逆序**恢复条目（避免 `A→B, B→C` 这类链式重命名错乱）。
会跳过：

- `new` 文件已不存在的条目；
- `old` 目标已存在（冲突）的条目。

`--dry-run` 下不重命名；`--clean-log` 下会将成功恢复的条目从日志中移除
（通过重写日志实现）。

### `rename`

从 `--index-start` 开始，将匹配文件重命名为 `前缀_<编号>.<扩展名>`。
**不检测已有序号**，可能覆盖同名文件，请谨慎使用。安全场景请优先用 `uni`。

### `detect`

输出两行：

```
<当前最大编号>
<下一个可用编号>
```

### `index`

输出编号序列（`start`, `start+1`, ...），按 `--index-max-length` 与
`--index-fill-text` 格式化，不涉及文件操作。

### `name` / `path`

分别**预览**新文件名 / 新完整路径，不实际重命名。

### `name/list` / `path/list`

列出当前目标文件名 / 完整路径，不涉及文件操作。

### `name/edit/add`

在文件名开头添加 `--prefix`，在扩展名前添加 `--suffix`。
`--prefix` / `--suffix` 至少指定一个。`--dry-run` 下仅预览。

### `name/edit/del`

按顺序移除：

1. `--prefix`（开头，`TrimPrefix`）
2. `--suffix`（扩展名前结尾，`TrimSuffix`）
3. `--text-pattern`（全局正则替换）

`--prefix` / `--suffix` / `--text-pattern` 至少指定一个。
`--dry-run` 下仅预览。

### `jpg/compress` / `png/compress`

用 Go 标准库解码后重新编码：

- JPEG：`jpeg.Encode`，质量取 `--quality`
- PNG：`png.Encoder`，默认压缩级别

输出名为 `<基础名><compressed-suffix>.<原扩展名>`
（JPEG 输入统一输出 `.jpg`）。已以压缩后缀结尾的文件会被跳过，避免重复压缩。

### `pdf2png`

依赖 `PATH` 中的 `pdftocairo`。每页输出一张图片：
`<基础名><converted-suffix>-<页码>.<png|jpg>`。
已以转换后缀结尾的文件会被跳过。

### `encode` / `decode`

- 密钥派生：`SHA-256(password)` 作为 AES 密钥。
- 模式：AES-CTR，随机 IV 前置写入输出。
- 加密输出：`<原文件>.<safe-file-suffix>`。
- `decode` 强制后缀过滤为 `--safe-file-suffix`（忽略 `-e`）。
- `--clean`：加密后删除原文 / 解密后删除加密文件。

### `--dry-run`

在 `--dry-run` 模式下：

- `uni/undo`、`name/edit/add`、`name/edit/del`、`jpg/compress`、
  `png/compress`、`pdf2png` 仅打印**将要执行**的操作。
- 不重命名、不压缩、不转换、不删除。

注意：`encode` / `decode` 当前**不**支持 `--dry-run`，请谨慎使用。

---

## 退出码

| 退出码 | 含义 |
|---|---|
| `0` | 成功 |
| `1` | 参数非法（如缺少 `--password`、未指定编辑参数） |

单文件失败会就地打印，不中断整体流程。

---

## 版本

`v2026.12.13`

## 作者

ymc-github <yemiancheng1993@163.com> (https://github.com/ymc-github)

---

## 说明

- `pdf2png` 依赖 `pdftocairo`（poppler-utils），使用前请先安装。
- `encode` / `decode` 用 `SHA-256(password)` 派生密钥，解密需使用相同密码。
  没有密码校验机制，密码错误会得到乱码而非报错。
- `--dry-run` 对编辑/压缩/转换/撤销命令生效，但**不**对
  `encode` / `decode` 生效。
- `uni` 永不覆盖：从检测到的最大编号 + 1 开始，并写入 `uni.log`
  以便后续 `uni/undo`。