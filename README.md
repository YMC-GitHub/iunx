# iunx

批量文件统一重命名 & AES 加解密工具。

`iunx` 是一个单文件命令行工具，聚焦「批量文件处理」：批量重命名、前后缀增删、按正则删片段、归档、删除、图片压缩、PDF 转图片、AES 加解密等，全部通过一个命令入口完成。

- 版本：`v2026.12.20`
- 作者：ymc-github <yemiancheng1993@163.com>（https://github.com/ymc-gitHub）
- 平台：Linux / macOS / Windows（Windows 下 PDF 转图片有专门兼容处理）

---

## 目录

- [安装](#安装)
- [快速开始](#快速开始)
- [命令总览](#命令总览)
- [共用参数](#共用参数)
- [命令详解](#命令详解)
  - [uni / uni/undo](#uni--uniundo)
  - [rename / detect / index](#rename--detect--index)
  - [name / name/list](#name--namelist)
  - [name/edit/add / name/edit/del](#nameeditadd--nameeditdel)
  - [file/todir](#filetodir)
  - [file/rm](#filerm)
  - [jpg/compress / png/compress](#jpgcompress--pngcompress)
  - [pdf2png](#pdf2png)
  - [path / path/list](#path--pathlist)
  - [encode / decode](#encode--decode)
- [示例](#示例)
- [常见问题](#常见问题)
- [帮助](#帮助)

---

## 安装

### 直接下载

从发布页下载对应平台的可执行文件：

- Linux：`iunx`
- Windows：`iunx.exe`
- macOS：`iunx`

放到 `PATH` 中即可，例如：

```bash
# Linux/macOS
chmod +x iunx
sudo mv iunx /usr/local/bin/

# Windows：把 iunx.exe 所在目录加入 PATH
```

### 从源码构建

需要 Go 1.20+（或按 `go.mod` 要求）。

```bash
# Linux/macOS
go build -ldflags="-w -s" -o iunx .

# Windows
go build -ldflags="-w -s" -o iunx.exe .
```

### 外部依赖（仅 pdf2png 需要）

`pdf2png` 依赖 Poppler 的 `pdftocairo`：

- Debian/Ubuntu：`sudo apt install poppler-utils`
- Alpine：`apk add poppler-utils`
- Windows：安装 poppler for Windows 或 unpin 的 `poppler-utils`，确保 `pdftocairo.exe` 在 `PATH` 中
- macOS：`brew install poppler`

其他命令无外部依赖。

---

## 快速开始

```bash
# 自动续号重命名（自动写 <目标目录>/uni.log）
iunx --cmd uni -i images -p iunx -l 4 -e jpg,png

# 预览重命名后的文件名
iunx --cmd name -i images -p iunx -s 1 -l 4

# 预览给文件名加前后缀
iunx --cmd name/edit/add -i images --prefix "2026-" --suffix "-done" --dry-run

# 归档到按日期命名的目录
iunx --cmd file/todir -i images -e jpg,png --out-dir-name "archive-%Y%m%d" --dry-run

# 软删除匹配到的文件（追加 .del）
iunx --cmd file/rm -i images -e jpg --dry-run

# 压缩 JPEG
iunx --cmd jpg/compress -i images -e jpg,jpeg --quality 80

# PDF 转 PNG
iunx --cmd pdf2png -i images -e pdf --format png --dpi 200

# 加密并删除原文
iunx --cmd encode -i images --password "secret" --clean
```

---

## 命令总览

| 命令 | 作用 |
|---|---|
| `uni` | 自动续号重命名（永不覆盖，从已存在最大编号+1 开始） |
| `uni/undo` | 按 `uni.log` 反向恢复 `uni` 的重命名（支持 `--dry-run`） |
| `rename` | 按「前缀_编号.扩展名」批量重命名（不检测已有序号） |
| `detect` | 检测已存在的最大编号，并输出下一个可用编号 |
| `index` | 输出编号序列（不涉及文件操作） |
| `name` | 预览重命名后应生成的新文件名 |
| `name/list` | 列出当前目标文件的现有文件名 |
| `name/edit/add` | 给文件名添加前缀/后缀（支持 `--dry-run`） |
| `name/edit/del` | 从文件名移除前缀/后缀/正则匹配片段（支持 `--dry-run`） |
| `file/todir` | 归档匹配到的文件到归档目录（支持 copy/move、`--dry-run`） |
| `file/rm` | 删除匹配到的文件（支持 soft/hard、`--soft-label`、`--text-pattern`、`--dry-run`） |
| `jpg/compress` | 压缩 JPEG（按 `--quality` 重编码，输出 `*-compressed.jpg`） |
| `png/compress` | 压缩 PNG（重新编码，输出 `*-compressed.png`） |
| `pdf2png` | PDF 转图片（依赖 `pdftocairo`，支持 png/jpg，输出 `*-converted.*`） |
| `path` | 预览重命名后应生成的新完整路径 |
| `path/list` | 列出当前目标文件的现有完整路径 |
| `encode` | AES-CTR 加密目标文件（需 `--password`） |
| `decode` | 解密 `.enc` 文件（需 `--password`，自动只处理加密后缀） |

---

## 共用参数

| 参数 | 说明 | 默认值 |
|---|---|---|
| `-i, --image-dir` | 目标目录 | `images` |
| `-e, --file-suffix-pattern` | 文件后缀过滤，逗号分隔 | `jpeg,jpg,png` |
| `--file-name-pattern` | 文件名关键词过滤 | `*` |
| `-h, --help` | 显示帮助 | |
| `-v, --version` | 显示版本 | |
| `--author` | 显示作者 | |

> `-e *` 表示不过滤后缀；`--file-name-pattern` 用子串匹配（`*` 表示全部）。

---

## 命令详解

### uni / uni/undo

**uni**：自动续号重命名，永不覆盖。扫描目录中已存在的「前缀_数字.扩展名」最大编号，从「最大编号+1」开始按排序给匹配文件重命名。执行时把「旧名 -> 新名」追加写入 `<目标目录>/uni.log`，之后可用 `uni/undo` 反向恢复。

**uni/undo**：读取 `uni.log`，逆序把「新名 -> 旧名」恢复。自动跳过不存在的文件、目标名已存在的冲突条目。支持 `--dry-run` 仅预览；`--clean-log` 成功后从日志移除已恢复条目。

专属参数：

| 参数 | 说明 | 默认值 |
|---|---|---|
| `-p, --name-prefix` | 重命名前缀 | `iunx` |
| `-s, --index-start` | 起始编号（`uni` 自动续号忽略） | `1` |
| `-l, --index-max-length` | 编号长度 | `4` |
| `-f, --index-fill-text` | 补位字符 | `0` |
| `--log-file` | `uni` 日志路径 | `<目标目录>/uni.log` |
| `--clean-log` | `undo` 成功后从日志移除已恢复条目 | `false` |
| `--dry-run` | 仅预览，不落盘 | `false` |

示例：

```bash
iunx --cmd uni -i images -p iunx -l 4 -f 0 -e jpg,png
iunx --cmd uni/undo -i images --dry-run
iunx --cmd uni/undo -i images --clean-log
```

---

### rename / detect / index

**rename**：按「前缀_编号.扩展名」批量重命名，从 `--index-start` 开始，**不检测已有序号**，可能覆盖同名文件，请谨慎使用。

**detect**：检测目录中「前缀_数字.扩展名」已存在的最大编号，输出两行：第一行 = 当前最大编号；第二行 = 下一个可用编号。

**index**：按目标文件数量输出编号序列，不涉及文件操作。

专属参数：`-p/--name-prefix`、`-s/--index-start`、`-l/--index-max-length`、`-f/--index-fill-text`。

示例：

```bash
iunx --cmd rename -i images -p iunx -s 1 -l 4
iunx --cmd detect -i images -p iunx
iunx --cmd index -i images -s 1 -l 4 -f 0
```

---

### name / name/list

**name**：仅预览，按「前缀_编号.扩展名」输出重命名后应生成的新文件名，不落盘。

**name/list**：列出当前目录下目标文件的现有文件名，不重命名。

示例：

```bash
iunx --cmd name -i images -p iunx -s 1 -l 4
iunx --cmd name/list -i images -e jpg,png
```

---

### name/edit/add / name/edit/del

**name/edit/add**：给文件名添加前缀/后缀。后缀添加在扩展名前，不破坏扩展名。默认实际执行重命名；加 `--dry-run` 仅预览。

**name/edit/del**：从文件名（不含扩展名）移除前缀/后缀/正则匹配片段。顺序：先 `TrimPrefix`、再 `TrimSuffix`、最后 `--text-pattern` 全局替换。`--prefix` / `--suffix` / `--text-pattern` 至少指定一个。

专属参数：

| 参数 | 说明 | 默认值 |
|---|---|---|
| `--prefix` | 添加/移除的前缀（精确匹配开头） | 空 |
| `--suffix` | 添加/移除的后缀（扩展名前，精确匹配结尾） | 空 |
| `--text-pattern` | 要删除的正则表达式，任意位置匹配 | 空（忽略） |
| `--dry-run` | 仅预览，不落盘 | `false` |

示例：

```bash
iunx --cmd name/edit/add -i images -e jpg,png --prefix "2026-" --suffix "-done" --dry-run
iunx --cmd name/edit/del -i images --prefix "2026-" --suffix "-done" --text-pattern "-copy" --dry-run
iunx --cmd name/edit/del -i images --text-pattern '-?\d{8}' --dry-run
```

---

### file/todir

把匹配到的文件归档到归档目录。归档目录由 `--out-dir-name` 指定名字，其父目录由 `--out-dir` 指定；若 `--out-dir` 未指定则使用 `-i` 的目录。`--out-dir-name` 支持时间表达式（`%Y`、`%y`、`%m`、`%d`、`%H`、`%M`、`%S`），执行时按当前时间格式化。归档目录不存在会自动创建；目标目录中已存在同名文件时跳过，避免覆盖。

归档模式（`--copy-mode`）：

- `copy`：拷贝文件到归档目录，原目录保持不变（默认）
- `move`：移动文件到归档目录，原目录文件被移除

专属参数：

| 参数 | 说明 | 默认值 |
|---|---|---|
| `--out-dir` | 归档目录的父目录 | 与 `-i` 相同 |
| `--out-dir-name` | 归档目录名，支持时间表达式 | `archive-%Y%m%d` |
| `--copy-mode` | `copy` / `move` | `copy` |
| `--dry-run` | 仅预览，不落盘 | `false` |

时间表达式占位符：

| 占位符 | 含义 |
|---|---|
| `%Y` | 四位年份（如 2026） |
| `%y` | 两位年份（如 26） |
| `%m` | 两位月份（01..12） |
| `%d` | 两位日期（01..31） |
| `%H` | 两位小时（00..23） |
| `%M` | 两位分钟（00..59） |
| `%S` | 两位秒（00..59） |

示例：

```bash
iunx --cmd file/todir -i images -e jpg,png --out-dir-name "archive-%Y%m%d" --dry-run
iunx --cmd file/todir -i images -e jpg --copy-mode move
iunx --cmd file/todir -i images -e jpg --out-dir /tmp/backup --out-dir-name "bak-%Y%m%d-%H%M%S" --copy-mode copy
```

---

### file/rm

删除匹配到的文件，支持软删除与硬删除。

删除模式（`--rm-mode`）：

- `soft`：软删除，在文件名末尾追加 `--soft-label`（默认 `.del`），不真正删除
- `hard`：硬删除，`os.Remove` 真正删除文件

`--soft-label`：软删除时追加到文件名末尾的标识，默认 `.del`。若文件名已以该标识结尾，跳过，避免重复追加。

`--text-pattern`：若指定，先对文件名（不含扩展名）做正则替换；替换后名字变化则按新名处理。软删除时在替换后的名字末尾追加 `--soft-label`；硬删除时仍删除原文件。正则无效会直接报错并跳过该文件。

`--dry-run`：仅预览，不落盘。

专属参数：

| 参数 | 说明 | 默认值 |
|---|---|---|
| `--rm-mode` | `soft` / `hard` | `soft` |
| `--soft-label` | 软删除标识（追加到文件名末尾） | `.del` |
| `--text-pattern` | 文件名正则替换（空则不改名） | 空（忽略） |
| `--dry-run` | 仅预览，不落盘 | `false` |

示例：

```bash
iunx --cmd file/rm -i images -e jpg --dry-run
iunx --cmd file/rm -i images -e jpg --soft-label ".deleted"
iunx --cmd file/rm -i images -e jpg --rm-mode hard
iunx --cmd file/rm -i images -e jpg --rm-mode soft --text-pattern "-copy"
```

---

### jpg/compress / png/compress

**jpg/compress**：对目标文件用 Go 标准库解码后按 `--quality` 重新编码，输出 `<基础名><compressed-suffix>.jpg`，不覆盖原文件。输入支持 `.jpg` 与 `.jpeg`（输出统一 `.jpg`）。自动跳过已以 `<compressed-suffix>` 结尾的产物。

**png/compress**：对目标文件用 Go 标准库解码后重新编码，输出 `<基础名><compressed-suffix>.png`。自动跳过已以 `<compressed-suffix>` 结尾的产物。

专属参数：

| 参数 | 说明 | 默认值 |
|---|---|---|
| `--quality` | JPEG 质量 1..100 | `80` |
| `--compressed-suffix` | 压缩后文件名后缀 | `-compressed` |
| `--dry-run` | 仅预览，不落盘 | `false` |

示例：

```bash
iunx --cmd jpg/compress -i images -e jpg,jpeg --quality 80
iunx --cmd jpg/compress -i images -e jpg --quality 60 --dry-run
iunx --cmd png/compress -i images -e png
```

---

### pdf2png

把 PDF 转为图片，依赖 `pdftocairo`。默认输出 PNG，可通过 `--format jpg|jpeg` 输出 JPEG。输出 `<基础名><converted-suffix>-<页码>.<png|jpg>`，不覆盖原 PDF。自动跳过已以 `<converted-suffix>` 结尾的产物。

**Windows 兼容说明**：`pdftocairo` 在 Windows 上无法可靠创建含非 ASCII 字符的输出路径（目录名或文件名）。本命令对含非 ASCII 的输出路径自动启用临时 ASCII 桥接：复制源 PDF 到 ASCII 临时目录下以程序名命名的子目录（如 `<Temp>\iunx\pdf2png`）→ `pdftocairo` 转换 → 拷贝产物到目标中文名 → 清理临时文件。临时目录选取优先级：

1. `--temp-dir`（若指定，且必须为纯 ASCII）
2. `os.TempDir()`（若为纯 ASCII）
3. 平台级兜底（Windows `C:\Windows\Temp`；其他 `/tmp`）

转换后会校验产物是否存在，避免「退出码 0 但无输出」的伪成功。

专属参数：

| 参数 | 说明 | 默认值 |
|---|---|---|
| `--format` | 输出格式：`png` / `jpg` / `jpeg` | `png` |
| `--dpi` | 渲染 DPI | `200` |
| `--converted-suffix` | 转换后文件名后缀 | `-converted` |
| `--temp-dir` | ASCII 临时目录（桥接用） | 系统临时目录 |
| `--dry-run` | 仅预览，不落盘 | `false` |

示例：

```bash
iunx --cmd pdf2png -i images -e pdf --format png --dpi 200
iunx --cmd pdf2png -i images -e pdf --format jpg --dpi 150 --dry-run
iunx --cmd pdf2png -i images -e pdf --format jpg --temp-dir "C:\temp\iunx"
```

---

### path / path/list

**path**：仅预览，按「前缀_编号.扩展名」输出重命名后应生成的新完整路径，不落盘。

**path/list**：列出当前目录下目标文件的现有完整路径，不重命名。

示例：

```bash
iunx --cmd path -i images -p iunx -s 1 -l 4
iunx --cmd path/list -i images -e jpg,png
```

---

### encode / decode

**encode**：用 AES-CTR 加密目标文件，输出 `<原文件名>.<safe-file-suffix>`。必须指定 `--password`。

**decode**：解密 `.enc` 文件（自动只处理 `--safe-file-suffix` 后缀），还原为原文件。必须指定 `--password`。`decode` 会自动把后缀过滤强制为 `--safe-file-suffix`，忽略 `-e`。

专属参数：

| 参数 | 说明 | 默认值 |
|---|---|---|
| `--password` | 加解密密码（必填） | 空 |
| `--safe-file-suffix` | 加密后缀 | `enc` |
| `--clean` | 加密后删原文 / 解密后删加密文件 | `false` |

示例：

```bash
iunx --cmd encode -i images -e jpg,png --password "secret" --clean
iunx --cmd decode -i images --password "secret" --clean
```

---

## 示例

```bash
# 1. 自动续号重命名（自动写 <目标目录>/uni.log）
iunx --cmd uni -i images -p iunx -l 4 -e jpg,png

# 2. 按日志反向恢复
iunx --cmd uni/undo -i images --dry-run
iunx --cmd uni/undo -i images --clean-log

# 3. 预览给文件名加前后缀
iunx --cmd name/edit/add -i images --prefix "2026-" --suffix "-done" --dry-run

# 4. 归档文件到归档目录（默认拷贝，按日期命名）
iunx --cmd file/todir -i images -e jpg,png --out-dir-name "archive-%Y%m%d" --dry-run
iunx --cmd file/todir -i images -e jpg,png --copy-mode move

# 5. 软删除匹配到的文件（追加 --soft-label，默认 .del）
iunx --cmd file/rm -i images -e jpg --dry-run
iunx --cmd file/rm -i images -e jpg --soft-label ".deleted"
iunx --cmd file/rm -i images -e jpg --rm-mode hard --text-pattern "-copy"

# 6. 压缩 JPEG（quality 80）
iunx --cmd jpg/compress -i images -e jpg,jpeg --quality 80

# 7. PDF 转 PNG（DPI 200）
iunx --cmd pdf2png -i images -e pdf --format png --dpi 200

# 8. PDF 转 PNG 并指定 ASCII 临时目录
iunx --cmd pdf2png -i images -e pdf --format jpg --temp-dir "C:\temp\iunx"

# 9. 加密并删除原文
iunx --cmd encode -i images --password "secret" --clean
```

---

## 常见问题

### 1. `--dry-run` 支持哪些命令？

编辑类（`name/edit/add`、`name/edit/del`）、删除（`file/rm`）、压缩（`jpg/compress`、`png/compress`）、转换（`pdf2png`）、归档（`file/todir`）、`uni/undo`。`uni`、`rename`、`encode`、`decode` 不支持 `--dry-run`。

### 2. `uni` 和 `rename` 有什么区别？

`uni` 会先扫描已存在的最大编号，从「最大+1」开始，永不覆盖；`rename` 从 `--index-start` 开始，不检测已有序号，可能覆盖同名文件。日常批量重命名优先用 `uni`。

### 3. `uni.log` 在哪？可以改路径吗？

默认在 `<目标目录>/uni.log`。可用 `--log-file` 指定其他路径。

### 4. `file/rm` 软删除后如何恢复？

软删除只是改名（默认追加 `.del`）。恢复时把 `.del` 去掉即可，例如：

```bash
# Linux/macOS
for f in *.del; do mv "$f" "${f%.del}"; done

# Windows PowerShell
Get-ChildItem *.del | ForEach-Object { Rename-Item $_.FullName ($_.Name -replace '\.del$','') }
```

### 5. 为什么 `file/rm` 没有处理我已软删除的文件？

`getImageFiles` 按扩展名过滤。`a.png.del` 的扩展名是 `.del`，若 `-e` 为 `png,jpg` 则不会匹配到它。若想让它进入目标列表并触发「跳过（已是软删除产物）」分支，用 `-e "*"` 或 `-e del`。

### 6. `pdf2png` 在 Windows 上对中文文件名失败？

已内置临时 ASCII 桥接：对含非 ASCII 的输出路径，自动复制源 PDF 到 ASCII 临时目录转换，再拷回目标中文名。若 `os.TempDir()` 本身含非 ASCII，会回退到平台级兜底（Windows `C:\Windows\Temp`）。也可用 `--temp-dir` 显式指定一个纯 ASCII 临时目录。

### 7. `pdf2png` 输出的字体警告 `No display font for 'Symbol'` / `'ArialUnicode'` 是什么？

Poppler 在 Windows 找字体时的噪音，不影响转换结果，可忽略。

### 8. `--out-dir-name` 的时间表达式怎么写？

用 `%Y`、`%y`、`%m`、`%d`、`%H`、`%M`、`%S`，例如 `archive-%Y%m%d`、`bak-%Y%m%d-%H%M%S`。执行时按当前时间格式化。

### 9. 加密用的密码如何保存？

`--password` 直接明文传入，不落盘。请自行注意 shell 历史记录泄露风险；生产环境建议通过环境变量或交互方式传入（当前版本未内置交互提示）。

### 10. 支持哪些平台？

Linux / macOS / Windows。`pdf2png` 的 `pdftocairo` 需自行安装；其他命令无外部依赖。

---

## 帮助

```bash
iunx --help            # 总帮助
iunx help <cmd>        # 指定命令的详细帮助
iunx --version         # 版本
iunx --author          # 作者
```

例如：

```bash
iunx help uni
iunx help file/todir
iunx help file/rm
iunx help pdf2png
iunx help encode
```