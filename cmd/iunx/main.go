package main

import (
	"bufio"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"flag"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"
)

// 版本信息
const Version = "v2026.12.20"
const Author = "ymc-github <yemiancheng1993@163.com> (https://github.com/ymc-gitHub)"

var usage = `批量文件统一重命名 & AES加解密工具

概要
  {bin} 支持批量重命名、文件前后缀增删、按正则删除片段、归档、删除、图片压缩、PDF 转图片、AES 加解密等。

用法
  {bin} [选项]
  {bin} help <cmd>

命令
  uni              自动续号重命名（永不覆盖，从已存在最大编号+1 开始）
  uni/undo         按 uni.log 反向恢复 uni 的重命名（支持 --dry-run）
  rename           按 "前缀_编号.扩展名" 批量重命名（不检测已有序号）
  detect           检测已存在的最大编号，并输出下一个可用编号
  index            输出编号序列（不涉及文件操作）
  name             预览重命名后应生成的新文件名
  name/list        列出当前目标文件的现有文件名
  name/edit/add    给文件名添加前缀/后缀（支持 --dry-run）
  name/edit/del    从文件名移除前缀/后缀/正则匹配片段（支持 --dry-run）
  file/todir       归档匹配到的文件到归档目录（支持 copy/move、--dry-run）
  file/rm          删除匹配到的文件（支持 soft/hard、--soft-label、--text-pattern、--dry-run）
  jpg/compress     压缩 JPEG（按 --quality 重编码，输出 *-compressed.jpg）
  png/compress     压缩 PNG（重新编码，输出 *-compressed.png）
  pdf2png          PDF 转图片（依赖 pdftocairo，支持 png/jpg，输出 *-converted.*）
  path             预览重命名后应生成的新完整路径
  path/list        列出当前目标文件的现有完整路径
  encode           AES-CTR 加密目标文件（需 --password）
  decode           解密 .enc 文件（需 --password，自动只处理加密后缀）

共用参数
  -i, --image-dir             目标目录                      (默认: images)
  -e, --file-suffix-pattern   文件后缀过滤，逗号分隔        (默认: jpeg,jpg,png)
      --file-name-pattern     文件名关键词过滤              (默认: *)
  -h, --help                  显示帮助
  -v, --version               显示版本
      --author                显示作者

编号参数（uni/rename/detect/index/name/path 使用）
  -p, --name-prefix           重命名前缀                    (默认: iunx)
  -s, --index-start           起始编号                      (默认: 1)
  -l, --index-max-length      编号长度                      (默认: 4)
  -f, --index-fill-text       补位字符                      (默认: 0)

uni 日志参数（uni、uni/undo 使用）
      --log-file              uni 日志路径（默认: <目标目录>/uni.log）
      --clean-log             undo 成功后从日志移除已恢复条目

编辑参数（name/edit/add、name/edit/del 使用）
      --prefix                添加/移除的前缀               (默认: 空)
      --suffix                添加/移除的后缀（扩展名前）   (默认: 空)
      --text-pattern          要删除的正则（任意位置匹配）   (默认: 空，忽略)

归档参数（file/todir 使用）
      --out-dir               归档目录的父目录              (默认: 与 -i 相同)
      --out-dir-name          归档目录名，支持时间表达式    (默认: archive-%Y%m%d)
      --copy-mode             归档模式: copy / move         (默认: copy)

删除参数（file/rm 使用）
      --rm-mode               删除模式: soft / hard         (默认: soft)
      --soft-label            软删除标识（追加到文件名末尾）(默认: .del)
      --text-pattern          文件名正则替换（空则不改名）   (默认: 空，忽略)

压缩参数（jpg/compress、png/compress 使用）
      --quality               JPEG 质量 1..100               (默认: 80)
      --compressed-suffix     压缩后文件名后缀               (默认: -compressed)

PDF 转图片参数（pdf2png 使用）
      --format                输出格式: png, jpg, jpeg       (默认: png)
      --dpi                   渲染 DPI                      (默认: 200)
      --converted-suffix      转换后文件名后缀               (默认: -converted)
      --temp-dir              ASCII 临时目录（桥接用）       (默认: 系统临时目录)

通用预览
      --dry-run               仅预览，不落盘（编辑/删除/压缩/转换/undo/归档类命令使用）

加解密参数（encode/decode 使用）
      --password              加解密密码                    (必填)
      --safe-file-suffix      加密后缀                      (默认: enc)
      --clean                 加密后删原文 / 解密后删加密文件(默认: false)

示例
  # 自动续号重命名（自动写 <目标目录>/uni.log）
  {bin} --cmd uni -i images -p iunx -l 4 -e jpg,png

  # 按日志反向恢复
  {bin} --cmd uni/undo -i images --dry-run
  {bin} --cmd uni/undo -i images --clean-log

  # 预览给文件名加前后缀
  {bin} --cmd name/edit/add -i images --prefix "2026-" --suffix "-done" --dry-run

  # 归档文件到归档目录（默认拷贝，按日期命名）
  {bin} --cmd file/todir -i images -e jpg,png --out-dir-name "archive-%Y%m%d" --dry-run
  {bin} --cmd file/todir -i images -e jpg,png --copy-mode move

  # 软删除匹配到的文件（追加 --soft-label，默认 .del）
  {bin} --cmd file/rm -i images -e jpg --dry-run
  {bin} --cmd file/rm -i images -e jpg --soft-label ".deleted"
  {bin} --cmd file/rm -i images -e jpg --rm-mode hard --text-pattern "-copy"

  # 压缩 JPEG（quality 80）
  {bin} --cmd jpg/compress -i images -e jpg,jpeg --quality 80

  # PDF 转 PNG（DPI 200）
  {bin} --cmd pdf2png -i images -e pdf --format png --dpi 200

  # PDF 转 PNG 并指定 ASCII 临时目录
  {bin} --cmd pdf2png -i images -e pdf --format jpg --temp-dir "C:\temp\iunx"

  # 加密并删除原文
  {bin} --cmd encode -i images --password "secret" --clean

更多帮助
  {bin} help <cmd>   查看指定命令的详细帮助
  例如: {bin} help uni
        {bin} help uni/undo
        {bin} help file/todir
        {bin} help file/rm
        {bin} help pdf2png
        {bin} help encode
`

var cmdUsages = map[string]string{
	"uni": `用法: {bin} --cmd uni [选项]

功能：自动续号重命名（永不覆盖）。扫描目标目录中已存在的 "前缀_数字.扩展名" 形式
      的最大编号，然后从 "最大编号+1" 开始，按排序依次给匹配文件重命名。
      执行时自动把 "旧名 -> 新名" 追加写入 <目标目录>/uni.log（可用 --log-file 覆盖），
      之后可用 uni/undo 反向恢复。

适用参数：
  -i, --image-dir         目标目录（默认: images）
  -p, --name-prefix       重命名前缀（默认: iunx）
  -s, --index-start       起始编号（uni 自动续号忽略）
  -l, --index-max-length  编号长度（默认: 4）
  -f, --index-fill-text   补位字符（默认: 0）
  -e, --file-suffix-pattern 文件后缀过滤（默认: jpeg,jpg,png）
  --file-name-pattern     文件名关键词过滤（默认: *）
  --log-file              uni 日志路径（默认: <目标目录>/uni.log）

示例：
  {bin} --cmd uni -i images -p iunx -l 4 -f 0 -e jpg,png
`,

	"uni/undo": `用法: {bin} --cmd uni/undo [选项]

功能：读取 uni.log，逆序把 "新名 -> 旧名" 恢复，撤销 uni 的重命名。
      默认读取 <目标目录>/uni.log（可用 --log-file 指定）。
      支持 --dry-run 仅预览；--clean-log 在成功后从日志移除已恢复条目。
      自动跳过不存在的文件、目标名已存在的冲突条目，并打印原因。

适用参数：
  -i, --image-dir         目标目录（默认: images）
  --log-file              uni 日志路径（默认: <目标目录>/uni.log）
  --clean-log             undo 成功后从日志移除已恢复条目
  --dry-run               仅预览，不落盘

示例：
  {bin} --cmd uni/undo -i images --dry-run
  {bin} --cmd uni/undo -i images
  {bin} --cmd uni/undo -i images --clean-log
`,

	"rename": `用法: {bin} --cmd rename [选项]

功能：按 "前缀_编号.扩展名" 批量重命名（从 --index-start 开始，不检测已有序号，
      可能覆盖同名文件，请谨慎使用）。

适用参数：
  -i, --image-dir         目标目录（默认: images）
  -p, --name-prefix       重命名前缀（默认: iunx）
  -s, --index-start       起始编号（默认: 1）
  -l, --index-max-length  编号长度（默认: 4）
  -f, --index-fill-text   补位字符（默认: 0）
  -e, --file-suffix-pattern 文件后缀过滤（默认: jpeg,jpg,png）
  --file-name-pattern     文件名关键词过滤（默认: *）

示例：
  {bin} --cmd rename -i images -p iunx -s 1 -l 4
`,

	"detect": `用法: {bin} --cmd detect [选项]

功能：检测目标目录中 "前缀_数字.扩展名" 已存在的最大编号，并输出：
      第一行 = 当前最大编号；第二行 = 下一个可用编号。

适用参数：
  -i, --image-dir         目标目录（默认: images）
  -p, --name-prefix       重命名前缀（默认: iunx）
  -e, --file-suffix-pattern 文件后缀过滤（默认: jpeg,jpg,png）

示例：
  {bin} --cmd detect -i images -p iunx
`,

	"index": `用法: {bin} --cmd index [选项]

功能：按目标文件数量输出编号序列（从 --index-start 开始，按 --index-max-length 与
      --index-fill-text 格式化），不涉及文件操作。

适用参数：
  -i, --image-dir         目标目录（默认: images）
  -s, --index-start       起始编号（默认: 1）
  -l, --index-max-length  编号长度（默认: 4）
  -f, --index-fill-text   补位字符（默认: 0）
  -e, --file-suffix-pattern 文件后缀过滤（默认: jpeg,jpg,png）
  --file-name-pattern     文件名关键词过滤（默认: *）

示例：
  {bin} --cmd index -i images -s 1 -l 4 -f 0
`,

	"name": `用法: {bin} --cmd name [选项]

功能：仅预览，按 "前缀_编号.扩展名" 输出重命名后应生成的新文件名，不落盘。

适用参数：
  -i, --image-dir         目标目录（默认: images）
  -p, --name-prefix       重命名前缀（默认: iunx）
  -s, --index-start       起始编号（默认: 1）
  -l, --index-max-length  编号长度（默认: 4）
  -f, --index-fill-text   补位字符（默认: 0）
  -e, --file-suffix-pattern 文件后缀过滤（默认: jpeg,jpg,png）
  --file-name-pattern     文件名关键词过滤（默认: *）

示例：
  {bin} --cmd name -i images -p iunx -s 1 -l 4
`,

	"name/list": `用法: {bin} --cmd name/list [选项]

功能：列出当前目录下目标文件的现有文件名（不重命名，仅展示）。

适用参数：
  -i, --image-dir         目标目录（默认: images）
  -e, --file-suffix-pattern 文件后缀过滤（默认: jpeg,jpg,png）
  --file-name-pattern     文件名关键词过滤（默认: *）

示例：
  {bin} --cmd name/list -i images -e jpg,png
`,

	"name/edit/add": `用法: {bin} --cmd name/edit/add [选项]

功能：给文件名添加前缀/后缀（后缀添加在扩展名前，不破坏扩展名）。
      默认实际执行重命名；加 --dry-run 仅预览。

适用参数：
  -i, --image-dir         目标目录（默认: images）
  -e, --file-suffix-pattern 文件后缀过滤（默认: jpeg,jpg,png）
  --file-name-pattern     文件名关键词过滤（默认: *）
  --prefix                要添加的前缀（为空则不加）
  --suffix                要添加的后缀（添加在扩展名前，为空则不加）
  --dry-run               仅预览，不落盘

示例：
  {bin} --cmd name/edit/add -i images -e jpg,png --prefix "2026-" --suffix "-done" --dry-run
  {bin} --cmd name/edit/add -i images -e jpg,png --prefix "2026-" --suffix "-done"
`,

	"name/edit/del": `用法: {bin} --cmd name/edit/del [选项]

功能：从文件名（不含扩展名）中移除前缀/后缀/正则匹配片段。
      顺序：先前缀 TrimPrefix、再后缀 TrimSuffix、最后 --text-pattern 全局替换。
      默认实际执行重命名；加 --dry-run 仅预览。
      --prefix / --suffix / --text-pattern 至少指定一个。

适用参数：
  -i, --image-dir         目标目录（默认: images）
  -e, --file-suffix-pattern 文件后缀过滤（默认: jpeg,jpg,png）
  --file-name-pattern     文件名关键词过滤（默认: *）
  --prefix                要移除的前缀（精确匹配开头）
  --suffix                要移除的后缀（精确匹配扩展名前结尾）
  --text-pattern          要删除的正则表达式，任意位置匹配，为空则忽略
  --dry-run               仅预览，不落盘

示例：
  {bin} --cmd name/edit/del -i images --prefix "2026-" --suffix "-done" --text-pattern "-copy" --dry-run
  {bin} --cmd name/edit/del -i images --text-pattern '-?\d{8}' --dry-run
`,

	"file/todir": `用法: {bin} --cmd file/todir [选项]

功能：把匹配到的文件归档到归档目录。归档目录由 --out-dir-name 指定名字，
      其父目录由 --out-dir 指定；若 --out-dir 未指定则使用 -i 的目录。
      --out-dir-name 支持时间表达式（如 %Y%m%d、%Y-%m-%d、%H%M%S 等），
      会在执行时按当前时间格式化。若归档目录不存在会自动创建。
      目标目录中已存在同名文件时跳过该文件，避免覆盖。
      加 --dry-run 仅预览，不落盘。

归档模式（--copy-mode）：
  copy    拷贝文件到归档目录，原目录保持不变（默认）
  move    移动文件到归档目录，原目录文件被移除

适用参数：
  -i, --image-dir         目标目录（默认: images）
  -e, --file-suffix-pattern 文件后缀过滤（默认: jpeg,jpg,png）
  --file-name-pattern     文件名关键词过滤（默认: *）
  --out-dir               归档目录的父目录（默认: 与 -i 相同）
  --out-dir-name          归档目录名（支持时间表达式，默认: archive-%Y%m%d）
  --copy-mode             归档模式: copy / move（默认: copy）
  --dry-run               仅预览，不落盘

时间表达式占位符：
  %Y  四位年份（如 2026）
  %y  两位年份（如 26）
  %m  两位月份（01..12）
  %d  两位日期（01..31）
  %H  两位小时（00..23）
  %M  两位分钟（00..59）
  %S  两位秒（00..59）

示例：
  {bin} --cmd file/todir -i images -e jpg,png --out-dir-name "archive-%Y%m%d" --dry-run
  {bin} --cmd file/todir -i images -e jpg --copy-mode move
  {bin} --cmd file/todir -i images -e jpg --out-dir /tmp/backup --out-dir-name "bak-%Y%m%d-%H%M%S" --copy-mode copy
`,

	"file/rm": `用法: {bin} --cmd file/rm [选项]

功能：删除匹配到的文件。支持软删除与硬删除两种模式。

删除模式（--rm-mode）：
  soft    软删除：在文件名末尾追加 --soft-label（默认 ".del"），不真正删除
  hard    硬删除：os.Remove 真正删除文件

--soft-label：
  软删除时追加到文件名末尾的标识，默认 ".del"。
  若文件名已以该标识结尾，跳过，避免重复追加。

--text-pattern：
  若指定，先对文件名（不含扩展名）做正则替换；替换后名字变化则按新名处理。
  软删除时在替换后的名字末尾追加 --soft-label；硬删除时仍删除原文件。
  正则无效会直接报错并跳过该文件。

加 --dry-run 仅预览，不落盘。

适用参数：
  -i, --image-dir         目标目录（默认: images）
  -e, --file-suffix-pattern 文件后缀过滤（默认: jpeg,jpg,png）
  --file-name-pattern     文件名关键词过滤（默认: *）
  --rm-mode               删除模式: soft / hard（默认: soft）
  --soft-label            软删除标识（追加到文件名末尾，默认: .del）
  --text-pattern          文件名正则替换（空则不改名）
  --dry-run               仅预览，不落盘

示例：
  {bin} --cmd file/rm -i images -e jpg --dry-run
  {bin} --cmd file/rm -i images -e jpg --soft-label ".deleted"
  {bin} --cmd file/rm -i images -e jpg --rm-mode hard
  {bin} --cmd file/rm -i images -e jpg --rm-mode soft --text-pattern "-copy"
`,

	"jpg/compress": `用法: {bin} --cmd jpg/compress [选项]

功能：压缩 JPEG 图片。对目标文件用 Go 标准库解码后按 --quality 重新编码，
      输出 "<基础名><compressed-suffix>.jpg"，不覆盖原文件。
      输入支持 .jpg 与 .jpeg（输出统一为 .jpg）。
      自动跳过已以 <compressed-suffix> 结尾的产物，避免重复压缩。
      加 --dry-run 仅预览，不落盘。

适用参数：
  -i, --image-dir         目标目录（默认: images）
  -e, --file-suffix-pattern 文件后缀过滤（默认: jpeg,jpg,png；本命令建议 jpg,jpeg）
  --file-name-pattern     文件名关键词过滤（默认: *）
  --quality               JPEG 质量 1..100（默认: 80）
  --compressed-suffix     压缩后文件名后缀（默认: -compressed）
  --dry-run               仅预览，不落盘

示例：
  {bin} --cmd jpg/compress -i images -e jpg,jpeg --quality 80
  {bin} --cmd jpg/compress -i images -e jpg --quality 60 --dry-run
`,

	"png/compress": `用法: {bin} --cmd png/compress [选项]

功能：压缩 PNG 图片。对目标文件用 Go 标准库解码后重新编码，
      输出 "<基础名><compressed-suffix>.png"，不覆盖原文件。
      自动跳过已以 <compressed-suffix> 结尾的产物，避免重复压缩。
      加 --dry-run 仅预览，不落盘。

适用参数：
  -i, --image-dir         目标目录（默认: images）
  -e, --file-suffix-pattern 文件后缀过滤（默认: jpeg,jpg,png；本命令建议 png）
  --file-name-pattern     文件名关键词过滤（默认: *）
  --compressed-suffix     压缩后文件名后缀（默认: -compressed）
  --dry-run               仅预览，不落盘

示例：
  {bin} --cmd png/compress -i images -e png
  {bin} --cmd png/compress -i images -e png --dry-run
`,

	"pdf2png": `用法: {bin} --cmd pdf2png [选项]

功能：把 PDF 转为图片。依赖外部工具 pdftocairo（poppler-utils）。
      默认输出 PNG，可通过 --format jpg|jpeg 输出 JPEG。
      输出 "<基础名><converted-suffix>-<页码>.<png|jpg>"，不覆盖原 PDF。
      自动跳过已以 <converted-suffix> 结尾的产物，避免重复转换。
      加 --dry-run 仅预览，不落盘。

Windows 兼容说明：
      pdftocairo 在 Windows 上无法可靠创建含非 ASCII 字符的输出路径（目录名或文件名）。
      本命令对含非 ASCII 的输出路径自动启用临时 ASCII 桥接：
      复制源 PDF 到 ASCII 临时目录下以程序名命名的子目录（如 <Temp>\\iunx\\pdf2png）
      -> pdftocairo 转换 -> 拷贝产物到目标中文名 -> 清理临时文件。
      临时目录选取优先级：
        1. --temp-dir（若指定，且必须为纯 ASCII）
        2. os.TempDir()（若为纯 ASCII）
        3. 平台级兜底（Windows: C:\\Windows\\Temp；其他: /tmp）
      转换后会校验产物是否存在，避免"退出码 0 但无输出"的伪成功。

适用参数：
  -i, --image-dir         目标目录（默认: images）
  -e, --file-suffix-pattern 文件后缀过滤（默认: jpeg,jpg,png；本命令建议 pdf）
  --file-name-pattern     文件名关键词过滤（默认: *）
  --format                输出格式: png, jpg, jpeg（默认: png）
  --dpi                   渲染 DPI（默认: 200）
  --converted-suffix      转换后文件名后缀（默认: -converted）
  --temp-dir              ASCII 临时目录（桥接用，默认: 系统临时目录）
  --dry-run               仅预览，不落盘

依赖：
  pdftocairo 需在 PATH 中。Windows 可安装 poppler for Windows 或 unpin poppler-utils，
  Linux/Alpine 可 apk add poppler-utils，Debian/Ubuntu 可 apt install poppler-utils。

示例：
  {bin} --cmd pdf2png -i images -e pdf --format png --dpi 200
  {bin} --cmd pdf2png -i images -e pdf --format jpg --dpi 150 --dry-run
  {bin} --cmd pdf2png -i images -e pdf --format jpg --temp-dir "C:\\temp\\iunx"
`,

	"path": `用法: {bin} --cmd path [选项]

功能：仅预览，按 "前缀_编号.扩展名" 输出重命名后应生成的新完整路径，不落盘。

适用参数：
  -i, --image-dir         目标目录（默认: images）
  -p, --name-prefix       重命名前缀（默认: iunx）
  -s, --index-start       起始编号（默认: 1）
  -l, --index-max-length  编号长度（默认: 4）
  -f, --index-fill-text   补位字符（默认: 0）
  -e, --file-suffix-pattern 文件后缀过滤（默认: jpeg,jpg,png）
  --file-name-pattern     文件名关键词过滤（默认: *）

示例：
  {bin} --cmd path -i images -p iunx -s 1 -l 4
`,

	"path/list": `用法: {bin} --cmd path/list [选项]

功能：列出当前目录下目标文件的现有完整路径（不重命名，仅展示）。

适用参数：
  -i, --image-dir         目标目录（默认: images）
  -e, --file-suffix-pattern 文件后缀过滤（默认: jpeg,jpg,png）
  --file-name-pattern     文件名关键词过滤（默认: *）

示例：
  {bin} --cmd path/list -i images -e jpg,png
`,

	"encode": `用法: {bin} --cmd encode --password <pwd> [选项]

功能：用 AES-CTR 加密目标文件，输出 "<原文件名>.<safe-file-suffix>"。
      必须指定 --password。

适用参数：
  -i, --image-dir         目标目录（默认: images）
  -e, --file-suffix-pattern 文件后缀过滤（默认: jpeg,jpg,png）
  --file-name-pattern     文件名关键词过滤（默认: *）
  --password              加解密密码（必填）
  --safe-file-suffix      加密后缀（默认: enc）
  --clean                 加密后删除原文

示例：
  {bin} --cmd encode -i images -e jpg,png --password "secret" --clean
`,

	"decode": `用法: {bin} --cmd decode --password <pwd> [选项]

功能：解密 ".enc" 文件（自动只处理 --safe-file-suffix 后缀），还原为原文件。
      必须指定 --password。

适用参数：
  -i, --image-dir         目标目录（默认: images）
  --file-name-pattern     文件名关键词过滤（默认: *）
  --password              加解密密码（必填）
  --safe-file-suffix      加密后缀（默认: enc）
  --clean                 解密后删除加密文件

注意：decode 会自动把后缀过滤强制为 --safe-file-suffix，忽略 -e。

示例：
  {bin} --cmd decode -i images --password "secret" --clean
`,
}

// binName 返回当前可执行文件名（去掉 .exe 后缀）
func binName() string {
	name := filepath.Base(os.Args[0])
	name = strings.TrimSuffix(name, ".exe")
	name = strings.TrimSuffix(name, ".EXE")
	if name == "" || name == "." || name == string(filepath.Separator) {
		return "iunx"
	}
	return name
}

func renderHelp(text string) string {
	return strings.ReplaceAll(text, "{bin}", binName())
}

func printCmdHelp(cmd string) {
	if cmd == "" {
		fmt.Fprint(os.Stderr, renderHelp(usage))
		return
	}
	if text, ok := cmdUsages[cmd]; ok {
		fmt.Fprint(os.Stderr, renderHelp(text))
		return
	}
	fmt.Fprintf(os.Stderr, "未知命令: %s\n\n", cmd)
	fmt.Fprint(os.Stderr, renderHelp(usage))
}

// Options 聚合 executeCommand 的全部参数。
type Options struct {
	Cmd              string
	ImageDir         string
	FileSuffixPatrn  string
	FileNamePattern  string
	DryRun           bool
	NamePrefix       string
	IndexStart       int
	IndexMaxLen      int
	IndexFillText    string
	LogFile          string
	CleanLog         bool
	EditPrefix       string
	EditSuffix       string
	TextPattern      string
	OutDir           string
	OutDirName       string
	CopyMode         string
	RmMode           string
	SoftLabel        string
	Quality          int
	CompressedSuffix string
	Format           string
	DPI              int
	ConvertedSuffix  string
	TempDir          string
	Password         string
	SafeSuffix       string
	Clean            bool
	AllFiles         []string
	TargetFiles      []string
}

func main() {
	if len(os.Args) >= 2 && os.Args[1] == "help" {
		if len(os.Args) >= 3 {
			printCmdHelp(os.Args[2])
		} else {
			printCmdHelp("")
		}
		return
	}

	flag.Usage = func() {
		fmt.Fprint(os.Stderr, renderHelp(usage))
	}

	var (
		opt     Options
		help    bool
		version bool
		author  bool
	)

	flag.StringVar(&opt.Cmd, "c", "rename", "")
	flag.StringVar(&opt.Cmd, "cmd", "rename", "")
	flag.StringVar(&opt.ImageDir, "i", "images", "")
	flag.StringVar(&opt.ImageDir, "image-dir", "images", "")
	flag.StringVar(&opt.NamePrefix, "p", "iunx", "")
	flag.StringVar(&opt.NamePrefix, "name-prefix", "iunx", "")
	flag.IntVar(&opt.IndexStart, "s", 1, "")
	flag.IntVar(&opt.IndexStart, "index-start", 1, "")
	flag.IntVar(&opt.IndexMaxLen, "l", 4, "")
	flag.IntVar(&opt.IndexMaxLen, "index-max-length", 4, "")
	flag.StringVar(&opt.IndexFillText, "f", "0", "")
	flag.StringVar(&opt.IndexFillText, "index-fill-text", "0", "")
	flag.StringVar(&opt.FileSuffixPatrn, "e", "jpeg,jpg,png", "")
	flag.StringVar(&opt.FileSuffixPatrn, "file-suffix-pattern", "jpeg,jpg,png", "")
	flag.StringVar(&opt.FileNamePattern, "file-name-pattern", "*", "")
	flag.StringVar(&opt.Password, "password", "", "")
	flag.StringVar(&opt.SafeSuffix, "safe-file-suffix", "enc", "")
	flag.BoolVar(&opt.Clean, "clean", false, "")
	flag.BoolVar(&help, "h", false, "")
	flag.BoolVar(&help, "help", false, "")
	flag.BoolVar(&version, "v", false, "")
	flag.BoolVar(&version, "version", false, "")
	flag.BoolVar(&author, "author", false, "")
	flag.StringVar(&opt.EditPrefix, "prefix", "", "")
	flag.StringVar(&opt.EditSuffix, "suffix", "", "")
	flag.StringVar(&opt.TextPattern, "text-pattern", "", "")
	flag.BoolVar(&opt.DryRun, "dry-run", false, "")
	flag.IntVar(&opt.Quality, "quality", 80, "")
	flag.StringVar(&opt.CompressedSuffix, "compressed-suffix", "-compressed", "")
	flag.StringVar(&opt.Format, "format", "png", "")
	flag.IntVar(&opt.DPI, "dpi", 200, "")
	flag.StringVar(&opt.ConvertedSuffix, "converted-suffix", "-converted", "")
	flag.StringVar(&opt.TempDir, "temp-dir", "", "")
	flag.StringVar(&opt.LogFile, "log-file", "", "")
	flag.BoolVar(&opt.CleanLog, "clean-log", false, "")
	flag.StringVar(&opt.OutDir, "out-dir", "", "")
	flag.StringVar(&opt.OutDirName, "out-dir-name", "archive-%Y%m%d", "")
	flag.StringVar(&opt.CopyMode, "copy-mode", "copy", "")
	flag.StringVar(&opt.RmMode, "rm-mode", "soft", "")
	flag.StringVar(&opt.SoftLabel, "soft-label", ".del", "")

	flag.Parse()

	if help || len(os.Args) == 1 {
		flag.Usage()
		return
	}
	if version {
		fmt.Println(Version)
		return
	}
	if author {
		fmt.Println(Author)
		return
	}

	if opt.Cmd == "decode" {
		opt.FileSuffixPatrn = opt.SafeSuffix
	}

	allFiles, err := getImageFiles(opt.ImageDir, opt.FileSuffixPatrn)
	if err != nil {
		fmt.Println("读取文件错误:", err)
		return
	}
	opt.AllFiles = allFiles

	for _, f := range allFiles {
		if opt.FileNamePattern == "*" || strings.Contains(f, opt.FileNamePattern) {
			opt.TargetFiles = append(opt.TargetFiles, f)
		}
	}

	executeCommand(opt)
}

func detectMaxIndex(files []string, prefix string) int {
	maxNum := 0
	reg := regexp.MustCompile(`^` + regexp.QuoteMeta(prefix) + `_(\d+)\.`)
	for _, f := range files {
		m := reg.FindStringSubmatch(f)
		if len(m) < 2 {
			continue
		}
		n, _ := strconv.Atoi(m[1])
		if n > maxNum {
			maxNum = n
		}
	}
	return maxNum
}

func formatNumber(n int, width int, fill string) string {
	str := strconv.Itoa(n)
	for len(str) < width {
		str = fill + str
	}
	return str
}

func newFileName(prefix string, idx int, maxLen int, fill string, ext string) string {
	return fmt.Sprintf("%s_%s%s", prefix, formatNumber(idx, maxLen, fill), ext)
}

func getImageFiles(dir string, exts string) ([]string, error) {
	var files []string
	extSet := make(map[string]bool)
	for _, e := range strings.Split(exts, ",") {
		extSet["."+strings.ToLower(strings.TrimSpace(e))] = true
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		ext := strings.ToLower(filepath.Ext(entry.Name()))
		if exts == "*" || extSet[ext] {
			files = append(files, entry.Name())
		}
	}

	sort.Strings(files)
	return files, nil
}

// isASCIIPath 判断路径是否只含 ASCII 可打印字符（0x20-0x7E）。
// pdftocairo 在 Windows 上无法可靠创建含非 ASCII 的输出路径。
func isASCIIPath(p string) bool {
	for _, r := range p {
		if r < 0x20 || r > 0x7E {
			return false
		}
	}
	return true
}

// pdfTempDir 返回用于 pdftocairo 桥接的临时子目录：
// <root>/<binName 的 ASCII 安全名>/pdf2png，并在需要时创建。
//
// root 选取优先级：
//  1. override（--temp-dir）；若指定但含非 ASCII，直接返回错误
//  2. os.TempDir()（若其路径为纯 ASCII）
//  3. 平台级 ASCII 临时目录（Windows: C:\Windows\Temp；其他: /tmp）
//  4. 都不可用则返回错误
//
// 子目录名取可执行文件名（去掉 .exe），若含非 ASCII 则回退为 "iunx"。
func pdfTempDir(override string) (string, error) {
	base := binName()
	if !isASCIIPath(base) {
		base = "iunx"
	}

	// 优先使用 --temp-dir；显式指定但非 ASCII 时直接报错，不静默回退
	if override != "" {
		if !isASCIIPath(override) {
			return "", fmt.Errorf("--temp-dir 含非 ASCII 字符，无法用于 pdftocairo 桥接: %q", override)
		}
		sub := filepath.Join(override, base, "pdf2png")
		if err := os.MkdirAll(sub, 0755); err != nil {
			return "", fmt.Errorf("创建 --temp-dir 子目录失败 (%s): %w", sub, err)
		}
		return sub, nil
	}

	// 候选根目录，按优先级排列
	var roots []string
	if td := os.TempDir(); td != "" && isASCIIPath(td) {
		roots = append(roots, td)
	}
	if runtime.GOOS == "windows" {
		roots = append(roots, `C:\Windows\Temp`)
	} else {
		roots = append(roots, "/tmp")
	}

	var lastErr error
	for _, root := range roots {
		if !isASCIIPath(root) {
			continue
		}
		sub := filepath.Join(root, base, "pdf2png")
		if err := os.MkdirAll(sub, 0755); err != nil {
			lastErr = err
			continue
		}
		return sub, nil
	}
	if lastErr != nil {
		return "", fmt.Errorf("无法创建 ASCII 临时目录: %w", lastErr)
	}
	return "", fmt.Errorf("无法找到可用的 ASCII 临时目录（os.TempDir()=%q）", os.TempDir())
}

// ------------------------------
// uni.log 读写
// ------------------------------
func uniLogPath(dir, logFile string) string {
	if logFile != "" {
		return logFile
	}
	return filepath.Join(dir, "uni.log")
}

func appendUniLog(logPath, oldName, newName string) error {
	f, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = fmt.Fprintf(f, "uni: %s -> %s\n", oldName, newName)
	return err
}

type uniLogEntry struct {
	Old string
	New string
}

func readUniLog(logPath string) ([]uniLogEntry, error) {
	f, err := os.Open(logPath)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var entries []uniLogEntry
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for sc.Scan() {
		line := strings.TrimRight(sc.Text(), "\r")
		if !strings.HasPrefix(line, "uni: ") {
			continue
		}
		body := strings.TrimPrefix(line, "uni: ")
		idx := strings.Index(body, " -> ")
		if idx < 0 {
			continue
		}
		oldName := body[:idx]
		newName := body[idx+len(" -> "):]
		if oldName == "" || newName == "" {
			continue
		}
		entries = append(entries, uniLogEntry{Old: oldName, New: newName})
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	return entries, nil
}

func rewriteUniLog(logPath string, entries []uniLogEntry) error {
	tmp := logPath + ".tmp"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	w := bufio.NewWriter(f)
	for _, e := range entries {
		fmt.Fprintf(w, "uni: %s -> %s\n", e.Old, e.New)
	}
	if err := w.Flush(); err != nil {
		f.Close()
		os.Remove(tmp)
		return err
	}
	f.Close()
	return os.Rename(tmp, logPath)
}

// ------------------------------
// AES 加解密
// ------------------------------
func generateKey(pwd string) []byte {
	h := sha256.Sum256([]byte(pwd))
	return h[:]
}

func encryptFile(inPath, outPath string, key []byte) error {
	inf, err := os.Open(inPath)
	if err != nil {
		return err
	}
	defer inf.Close()

	outf, err := os.Create(outPath)
	if err != nil {
		return err
	}
	defer outf.Close()

	block, _ := aes.NewCipher(key)
	iv := make([]byte, aes.BlockSize)
	io.ReadFull(rand.Reader, iv)
	outf.Write(iv)

	stream := cipher.NewCTR(block, iv)
	io.Copy(&cipher.StreamWriter{S: stream, W: outf}, inf)
	return nil
}

func decryptFile(inPath, outPath string, key []byte) error {
	inf, err := os.Open(inPath)
	if err != nil {
		return err
	}
	defer inf.Close()

	outf, err := os.Create(outPath)
	if err != nil {
		return err
	}
	defer outf.Close()

	iv := make([]byte, aes.BlockSize)
	io.ReadFull(inf, iv)

	block, _ := aes.NewCipher(key)
	stream := cipher.NewCTR(block, iv)
	io.Copy(outf, &cipher.StreamReader{S: stream, R: inf})
	return nil
}

func editFileName(fname, pre, suf string) string {
	ext := filepath.Ext(fname)
	base := strings.TrimSuffix(fname, ext)
	return pre + base + suf + ext
}

func delFileName(fname, pre, suf, pattern string) (string, error) {
	ext := filepath.Ext(fname)
	base := strings.TrimSuffix(fname, ext)

	if pre != "" {
		base = strings.TrimPrefix(base, pre)
	}
	if suf != "" {
		base = strings.TrimSuffix(base, suf)
	}
	if pattern != "" {
		reg, err := regexp.Compile(pattern)
		if err != nil {
			return "", err
		}
		base = reg.ReplaceAllString(base, "")
	}

	return base + ext, nil
}

func compressedName(fname, suffix, ext string) string {
	base := strings.TrimSuffix(fname, filepath.Ext(fname))
	return base + suffix + ext
}

func compressJPEG(inPath, outPath string, quality int) error {
	inf, err := os.Open(inPath)
	if err != nil {
		return err
	}
	defer inf.Close()

	img, _, err := image.Decode(inf)
	if err != nil {
		return fmt.Errorf("decode: %w", err)
	}

	outf, err := os.Create(outPath)
	if err != nil {
		return err
	}
	defer outf.Close()

	if quality < 1 {
		quality = 1
	}
	if quality > 100 {
		quality = 100
	}
	return jpeg.Encode(outf, img, &jpeg.Options{Quality: quality})
}

func compressPNG(inPath, outPath string) error {
	inf, err := os.Open(inPath)
	if err != nil {
		return err
	}
	defer inf.Close()

	img, _, err := image.Decode(inf)
	if err != nil {
		return fmt.Errorf("decode: %w", err)
	}

	outf, err := os.Create(outPath)
	if err != nil {
		return err
	}
	defer outf.Close()

	enc := png.Encoder{CompressionLevel: png.DefaultCompression}
	return enc.Encode(outf, img)
}

func pdfToImages(pdfPath, outPrefix, format string, dpi int) error {
	if _, err := exec.LookPath("pdftocairo"); err != nil {
		return fmt.Errorf("未找到 pdftocairo，请先安装 poppler-utils（Windows 可装 poppler for Windows）: %w", err)
	}

	formatFlag := "-png"
	low := strings.ToLower(format)
	if low == "jpg" || low == "jpeg" {
		formatFlag = "-jpeg"
	}

	if dpi < 1 {
		dpi = 200
	}

	cmd := exec.Command(
		"pdftocairo",
		formatFlag,
		"-r", strconv.Itoa(dpi),
		pdfPath,
		outPrefix,
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%w\noutput: %s", err, string(out))
	}
	return nil
}

// formatTimePattern 将常见时间占位符替换为实际时间值
// 支持：%Y(年4位) %y(年2位) %m(月2位) %d(日2位) %H(时2位) %M(分2位) %S(秒2位)
func formatTimePattern(pattern string, t time.Time) string {
	replacer := strings.NewReplacer(
		"%Y", fmt.Sprintf("%04d", t.Year()),
		"%y", fmt.Sprintf("%02d", t.Year()%100),
		"%m", fmt.Sprintf("%02d", int(t.Month())),
		"%d", fmt.Sprintf("%02d", t.Day()),
		"%H", fmt.Sprintf("%02d", t.Hour()),
		"%M", fmt.Sprintf("%02d", t.Minute()),
		"%S", fmt.Sprintf("%02d", t.Second()),
	)
	return replacer.Replace(pattern)
}

// copyFile 拷贝文件（用于归档 copy 模式与 ASCII 桥接）
func copyFile(src, dst string) error {
	inf, err := os.Open(src)
	if err != nil {
		return err
	}
	defer inf.Close()

	info, err := inf.Stat()
	if err != nil {
		return err
	}

	outf, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, info.Mode())
	if err != nil {
		return err
	}
	defer outf.Close()

	_, err = io.Copy(outf, inf)
	return err
}

// dirHasPrefixExt 检查目录下是否存在以 prefix 开头、以 ext 结尾的文件。
func dirHasPrefixExt(dir, prefix, ext string) bool {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	lowExt := strings.ToLower(ext)
	for _, e := range entries {
		n := e.Name()
		if strings.HasPrefix(n, prefix) && strings.HasSuffix(strings.ToLower(n), lowExt) {
			return true
		}
	}
	return false
}

// ------------------------------
// 命令执行
// ------------------------------
func executeCommand(opt Options) {
	cmd := opt.Cmd
	dir := opt.ImageDir
	prefix := opt.NamePrefix
	start := opt.IndexStart
	maxLen := opt.IndexMaxLen
	fill := opt.IndexFillText
	allFiles := opt.AllFiles
	targetFiles := opt.TargetFiles
	password := opt.Password
	suffix := opt.SafeSuffix
	clean := opt.Clean
	editPrefix := opt.EditPrefix
	editSuffix := opt.EditSuffix
	textPattern := opt.TextPattern
	dryRun := opt.DryRun
	quality := opt.Quality
	compressedSuffix := opt.CompressedSuffix
	format := opt.Format
	dpi := opt.DPI
	convertedSuffix := opt.ConvertedSuffix
	tempDir := opt.TempDir
	logFile := opt.LogFile
	cleanLog := opt.CleanLog
	outDir := opt.OutDir
	outDirName := opt.OutDirName
	copyMode := opt.CopyMode
	rmMode := opt.RmMode
	softLabel := opt.SoftLabel

	switch cmd {

	case "uni":
		if len(targetFiles) == 0 {
			fmt.Println("未匹配到文件")
			return
		}
		maxNum := detectMaxIndex(allFiles, prefix)
		nextIdx := maxNum + 1
		logPath := uniLogPath(dir, logFile)
		for _, fname := range targetFiles {
			ext := strings.ToLower(filepath.Ext(fname))
			newName := newFileName(prefix, nextIdx, maxLen, fill, ext)
			oldPath := filepath.Join(dir, fname)
			newPath := filepath.Join(dir, newName)
			if err := os.Rename(oldPath, newPath); err != nil {
				fmt.Printf("uni 失败: %s -> %s (%v)\n", fname, newName, err)
				continue
			}
			fmt.Printf("uni: %s -> %s\n", fname, newName)
			if err := appendUniLog(logPath, fname, newName); err != nil {
				fmt.Printf("uni 日志写入失败: %v\n", err)
			}
			nextIdx++
		}
		fmt.Printf("uni 日志: %s\n", logPath)

	case "uni/undo":
		logPath := uniLogPath(dir, logFile)
		entries, err := readUniLog(logPath)
		if err != nil {
			fmt.Printf("读取 uni 日志失败: %v\n", err)
			return
		}
		if len(entries) == 0 {
			fmt.Println("uni 日志为空，无需恢复")
			return
		}

		var kept []uniLogEntry
		var done, skipped int

		for i := len(entries) - 1; i >= 0; i-- {
			e := entries[i]
			newPath := filepath.Join(dir, e.New)
			oldPath := filepath.Join(dir, e.Old)

			if _, err := os.Stat(newPath); err != nil {
				fmt.Printf("uni/undo: 跳过（不存在）%s\n", e.New)
				skipped++
				continue
			}
			if _, err := os.Stat(oldPath); err == nil {
				fmt.Printf("uni/undo: 跳过（目标已存在）%s -> %s\n", e.New, e.Old)
				skipped++
				continue
			}

			if dryRun {
				fmt.Printf("uni/undo(dry-run): %s -> %s\n", e.New, e.Old)
				kept = append(kept, e)
				done++
				continue
			}

			if err := os.Rename(newPath, oldPath); err != nil {
				fmt.Printf("uni/undo 失败: %s -> %s (%v)\n", e.New, e.Old, err)
				skipped++
				continue
			}
			fmt.Printf("uni/undo: %s -> %s\n", e.New, e.Old)
			done++
			if !cleanLog {
				kept = append(kept, e)
			}
		}

		if cleanLog && !dryRun {
			var remain []uniLogEntry
			for _, e := range entries {
				newPath := filepath.Join(dir, e.New)
				oldPath := filepath.Join(dir, e.Old)
				if _, errN := os.Stat(newPath); errN != nil {
					if _, errO := os.Stat(oldPath); errO == nil {
						continue
					}
				}
				remain = append(remain, e)
			}
			if err := rewriteUniLog(logPath, remain); err != nil {
				fmt.Printf("重写 uni 日志失败: %v\n", err)
			} else {
				fmt.Printf("uni 日志已更新: %s（保留 %d 条）\n", logPath, len(remain))
			}
		}

		fmt.Printf("uni/undo 完成: 恢复 %d 条，跳过 %d 条\n", done, skipped)

	case "rename":
		for i, f := range targetFiles {
			ext := strings.ToLower(filepath.Ext(f))
			newName := newFileName(prefix, start+i, maxLen, fill, ext)
			os.Rename(filepath.Join(dir, f), filepath.Join(dir, newName))
			fmt.Printf("rename: %s -> %s\n", f, newName)
		}

	case "detect":
		maxNum := detectMaxIndex(allFiles, prefix)
		fmt.Println(maxNum)
		fmt.Println(maxNum + 1)

	case "index":
		for i := range targetFiles {
			fmt.Println(formatNumber(start+i, maxLen, fill))
		}

	case "name":
		for i, f := range targetFiles {
			ext := strings.ToLower(filepath.Ext(f))
			fmt.Println(newFileName(prefix, start+i, maxLen, fill, ext))
		}

	case "name/list":
		for _, f := range targetFiles {
			fmt.Println(f)
		}

	case "name/edit/add":
		if editPrefix == "" && editSuffix == "" {
			fmt.Println("错误：请至少指定 --prefix 或 --suffix")
			return
		}
		if len(targetFiles) == 0 {
			fmt.Println("未匹配到文件")
			return
		}
		for _, fname := range targetFiles {
			newName := editFileName(fname, editPrefix, editSuffix)
			if dryRun {
				fmt.Printf("name/edit/add(dry-run): %s -> %s\n", fname, newName)
				continue
			}
			if newName == fname {
				fmt.Printf("name/edit/add: %s 未变化，跳过\n", fname)
				continue
			}
			if err := os.Rename(filepath.Join(dir, fname), filepath.Join(dir, newName)); err != nil {
				fmt.Printf("name/edit/add 失败: %s -> %s (%v)\n", fname, newName, err)
				continue
			}
			fmt.Printf("name/edit/add: %s -> %s\n", fname, newName)
		}

	case "name/edit/del":
		if editPrefix == "" && editSuffix == "" && textPattern == "" {
			fmt.Println("错误：请至少指定 --prefix、--suffix 或 --text-pattern 之一")
			return
		}
		if len(targetFiles) == 0 {
			fmt.Println("未匹配到文件")
			return
		}
		for _, fname := range targetFiles {
			newName, err := delFileName(fname, editPrefix, editSuffix, textPattern)
			if err != nil {
				fmt.Printf("name/edit/del 失败: %s (正则错误: %v)\n", fname, err)
				continue
			}
			if dryRun {
				fmt.Printf("name/edit/del(dry-run): %s -> %s\n", fname, newName)
				continue
			}
			if newName == fname {
				fmt.Printf("name/edit/del: %s 未变化，跳过\n", fname)
				continue
			}
			if err := os.Rename(filepath.Join(dir, fname), filepath.Join(dir, newName)); err != nil {
				fmt.Printf("name/edit/del 失败: %s -> %s (%v)\n", fname, newName, err)
				continue
			}
			fmt.Printf("name/edit/del: %s -> %s\n", fname, newName)
		}

	// ==============================
	// file/todir：归档匹配到的文件到归档目录
	// ==============================
	case "file/todir":
		if len(targetFiles) == 0 {
			fmt.Println("未匹配到文件")
			return
		}
		mode := strings.ToLower(strings.TrimSpace(copyMode))
		if mode == "" {
			mode = "copy"
		}
		if mode != "copy" && mode != "move" {
			fmt.Printf("错误：--copy-mode 只支持 copy 或 move，当前为 %q\n", copyMode)
			return
		}

		parentDir := dir
		if outDir != "" {
			parentDir = outDir
		}
		now := time.Now()
		dirName := formatTimePattern(outDirName, now)
		if dirName == "" {
			dirName = "archive"
		}
		archiveDir := filepath.Join(parentDir, dirName)

		actionName := "拷贝"
		actionVerb := "copy"
		if mode == "move" {
			actionName = "移动"
			actionVerb = "move"
		}

		if dryRun {
			fmt.Printf("file/todir(dry-run): 归档目录 = %s (mode=%s)\n", archiveDir, mode)
			for _, fname := range targetFiles {
				dst := filepath.Join(archiveDir, fname)
				fmt.Printf("file/todir(dry-run)[%s]: %s -> %s\n", actionVerb, fname, dst)
			}
			return
		}

		if err := os.MkdirAll(archiveDir, 0755); err != nil {
			fmt.Printf("创建归档目录失败: %v\n", err)
			return
		}
		count := 0
		for _, fname := range targetFiles {
			src := filepath.Join(dir, fname)
			dst := filepath.Join(archiveDir, fname)
			if _, err := os.Stat(dst); err == nil {
				fmt.Printf("file/todir: 跳过（目标已存在）%s -> %s\n", src, dst)
				continue
			}
			if mode == "copy" {
				if err := copyFile(src, dst); err != nil {
					fmt.Printf("file/todir 拷贝失败: %s -> %s (%v)\n", src, dst, err)
					continue
				}
				fmt.Printf("file/todir[copy]: %s -> %s\n", src, dst)
			} else {
				if err := os.Rename(src, dst); err != nil {
					fmt.Printf("file/todir 移动失败: %s -> %s (%v)\n", src, dst, err)
					continue
				}
				fmt.Printf("file/todir[move]: %s -> %s\n", src, dst)
			}
			count++
		}
		fmt.Printf("file/todir 完成: %s %d 个文件到 %s (mode=%s)\n", actionName, count, archiveDir, mode)

	// ==============================
	// file/rm：删除匹配到的文件（soft / hard）
	// ==============================
	case "file/rm":
		if len(targetFiles) == 0 {
			fmt.Println("未匹配到文件")
			return
		}
		mode := strings.ToLower(strings.TrimSpace(rmMode))
		if mode == "" {
			mode = "soft"
		}
		if mode != "soft" && mode != "hard" {
			fmt.Printf("错误：--rm-mode 只支持 soft 或 hard，当前为 %q\n", rmMode)
			return
		}

		// 软删除标识，空值兜底回退 ".del"
		delSuffix := softLabel
		if delSuffix == "" {
			delSuffix = ".del"
		}

		// 预编译 --text-pattern，避免每个文件重复编译
		var textReg *regexp.Regexp
		if textPattern != "" {
			reg, err := regexp.Compile(textPattern)
			if err != nil {
				fmt.Printf("错误：--text-pattern 正则无效: %v\n", err)
				return
			}
			textReg = reg
		}

		actionName := "软删除"
		if mode == "hard" {
			actionName = "硬删除"
		}

		if dryRun {
			fmt.Printf("file/rm(dry-run): mode=%s soft-label=%s\n", mode, delSuffix)
		}

		count := 0
		for _, fname := range targetFiles {
			// 软删除：已是 delSuffix 结尾的跳过，避免重复
			if mode == "soft" && strings.HasSuffix(strings.ToLower(fname), strings.ToLower(delSuffix)) {
				if dryRun {
					fmt.Printf("file/rm(dry-run): 跳过（已是软删除产物）%s\n", fname)
				} else {
					fmt.Printf("file/rm: 跳过（已是软删除产物）%s\n", fname)
				}
				continue
			}

			// --text-pattern：对文件名做正则替换；若替换后变化，按新名处理
			newName := fname
			if textReg != nil {
				ext := filepath.Ext(fname)
				base := strings.TrimSuffix(fname, ext)
				replaced := textReg.ReplaceAllString(base, "")
				newName = replaced + ext
			}

			src := filepath.Join(dir, fname)

			if mode == "soft" {
				// 软删除：在原文件（或替换后的新名）末尾追加 delSuffix
				targetName := newName + delSuffix
				dst := filepath.Join(dir, targetName)
				if dryRun {
					fmt.Printf("file/rm(dry-run)[soft]: %s -> %s\n", fname, targetName)
					count++
					continue
				}
				// 若替换后名字与原名不同，先重命名再做软删除
				if newName != fname {
					renamed := filepath.Join(dir, newName)
					if err := os.Rename(src, renamed); err != nil {
						fmt.Printf("file/rm 重命名失败: %s -> %s (%v)\n", fname, newName, err)
						continue
					}
					src = renamed
				}
				if _, err := os.Stat(dst); err == nil {
					fmt.Printf("file/rm: 跳过（目标已存在）%s -> %s\n", filepath.Base(src), targetName)
					continue
				}
				if err := os.Rename(src, dst); err != nil {
					fmt.Printf("file/rm 软删除失败: %s -> %s (%v)\n", fname, targetName, err)
					continue
				}
				fmt.Printf("file/rm[soft]: %s -> %s\n", fname, targetName)
			} else {
				// 硬删除：真正删除原文件
				if dryRun {
					fmt.Printf("file/rm(dry-run)[hard]: %s\n", fname)
					count++
					continue
				}
				if err := os.Remove(src); err != nil {
					fmt.Printf("file/rm 硬删除失败: %s (%v)\n", fname, err)
					continue
				}
				fmt.Printf("file/rm[hard]: %s\n", fname)
			}
			count++
		}
		fmt.Printf("file/rm 完成: %s %d 个文件 (mode=%s)\n", actionName, count, mode)

	case "jpg/compress":
		if len(targetFiles) == 0 {
			fmt.Println("未匹配到文件")
			return
		}
		skipSuffix := strings.ToLower(compressedSuffix) + ".jpg"
		for _, fname := range targetFiles {
			low := strings.ToLower(fname)
			if strings.HasSuffix(low, skipSuffix) {
				fmt.Printf("jpg/compress: %s 已是压缩产物，跳过\n", fname)
				continue
			}
			src := filepath.Join(dir, fname)
			newName := compressedName(fname, compressedSuffix, ".jpg")
			dst := filepath.Join(dir, newName)

			if dryRun {
				fmt.Printf("jpg/compress(dry-run): %s -> %s (quality=%d)\n", fname, newName, quality)
				continue
			}
			if newName == fname {
				fmt.Printf("jpg/compress: %s 输出名与原文件相同，跳过\n", fname)
				continue
			}
			if err := compressJPEG(src, dst, quality); err != nil {
				fmt.Printf("jpg/compress 失败: %s (%v)\n", fname, err)
				continue
			}
			fmt.Printf("jpg/compress: %s -> %s (quality=%d)\n", fname, newName, quality)
		}

	case "png/compress":
		if len(targetFiles) == 0 {
			fmt.Println("未匹配到文件")
			return
		}
		skipSuffix := strings.ToLower(compressedSuffix) + ".png"
		for _, fname := range targetFiles {
			low := strings.ToLower(fname)
			if strings.HasSuffix(low, skipSuffix) {
				fmt.Printf("png/compress: %s 已是压缩产物，跳过\n", fname)
				continue
			}
			src := filepath.Join(dir, fname)
			newName := compressedName(fname, compressedSuffix, ".png")
			dst := filepath.Join(dir, newName)

			if dryRun {
				fmt.Printf("png/compress(dry-run): %s -> %s\n", fname, newName)
				continue
			}
			if newName == fname {
				fmt.Printf("png/compress: %s 输出名与原文件相同，跳过\n", fname)
				continue
			}
			if err := compressPNG(src, dst); err != nil {
				fmt.Printf("png/compress 失败: %s (%v)\n", fname, err)
				continue
			}
			fmt.Printf("png/compress: %s -> %s\n", fname, newName)
		}

	case "pdf2png":
		if len(targetFiles) == 0 {
			fmt.Println("未匹配到文件")
			return
		}
		lowFmt := strings.ToLower(format)
		outExt := ".png"
		if lowFmt == "jpg" || lowFmt == "jpeg" {
			outExt = ".jpg"
		}
		skipSuffix := strings.ToLower(convertedSuffix) + outExt
		for i, fname := range targetFiles {
			low := strings.ToLower(fname)
			if strings.HasSuffix(low, skipSuffix) {
				fmt.Printf("pdf2png: %s 已是转换产物，跳过\n", fname)
				continue
			}
			src := filepath.Join(dir, fname)
			basePrefix := strings.TrimSuffix(fname, filepath.Ext(fname))
			outPrefix := filepath.Join(dir, basePrefix+convertedSuffix)

			if dryRun {
				fmt.Printf("pdf2png(dry-run): %s -> %s-<page>%s (format=%s, dpi=%d)\n",
					fname, outPrefix, outExt, format, dpi)
				continue
			}

			targetBase := basePrefix + convertedSuffix

			if isASCIIPath(outPrefix) {
				// 纯 ASCII：直接转换
				if err := pdfToImages(src, outPrefix, format, dpi); err != nil {
					fmt.Printf("pdf2png 失败: %s (%v)\n", fname, err)
					continue
				}
				if !dirHasPrefixExt(dir, targetBase, outExt) {
					fmt.Printf("pdf2png 失败: %s (未生成任何输出文件)\n", fname)
					continue
				}
			} else {
				// 含非 ASCII：临时 ASCII 桥接。
				// pdftocairo 要求整个输出路径都是 ASCII，
				// 临时文件放到 <ASCII temp>/<binName>/pdf2png。
				tmpDir, err := pdfTempDir(tempDir)
				if err != nil {
					fmt.Printf("pdf2png 失败: %s (创建临时目录: %v)\n", fname, err)
					continue
				}
				tmpBaseName := fmt.Sprintf("iunx_pdf_%d", i)
				tmpBase := filepath.Join(tmpDir, tmpBaseName)
				tmpPDF := tmpBase + ".pdf"

				if err := copyFile(src, tmpPDF); err != nil {
					fmt.Printf("pdf2png 失败: %s (临时拷贝: %v)\n", fname, err)
					continue
				}
				err = pdfToImages(tmpPDF, tmpBase, format, dpi)
				os.Remove(tmpPDF)
				if err != nil {
					fmt.Printf("pdf2png 失败: %s (%v)\n", fname, err)
					continue
				}

				// 扫描临时目录下的产物，拷贝到 dir 里的目标中文名，然后删临时文件
				entries, _ := os.ReadDir(tmpDir)
				moved := 0
				for _, e := range entries {
					name := e.Name()
					if !strings.HasPrefix(name, tmpBaseName) {
						continue
					}
					if !strings.HasSuffix(strings.ToLower(name), outExt) {
						continue
					}
					rest := strings.TrimPrefix(name, tmpBaseName)
					var targetName string
					if strings.HasPrefix(rest, "-") {
						targetName = targetBase + rest
					} else if strings.HasPrefix(rest, ".") {
						targetName = targetBase + "-1" + rest
					} else {
						continue
					}
					srcTmp := filepath.Join(tmpDir, name)
					dstTmp := filepath.Join(dir, targetName)
					if err := copyFile(srcTmp, dstTmp); err != nil {
						fmt.Printf("pdf2png 拷贝失败: %s -> %s (%v)\n", name, targetName, err)
						continue
					}
					os.Remove(srcTmp)
					moved++
				}
				if moved == 0 || !dirHasPrefixExt(dir, targetBase, outExt) {
					fmt.Printf("pdf2png 失败: %s (未生成任何输出文件)\n", fname)
					continue
				}
			}
			fmt.Printf("pdf2png: %s -> %s-<page>%s (format=%s, dpi=%d)\n",
				fname, outPrefix, outExt, format, dpi)
		}

	case "path":
		for i, f := range targetFiles {
			ext := strings.ToLower(filepath.Ext(f))
			fmt.Println(filepath.Join(dir, newFileName(prefix, start+i, maxLen, fill, ext)))
		}

	case "path/list":
		for _, f := range targetFiles {
			fmt.Println(filepath.Join(dir, f))
		}

	case "encode":
		if password == "" {
			fmt.Println("错误：请输入 --password")
			return
		}
		key := generateKey(password)
		encExt := "." + suffix
		for _, f := range targetFiles {
			if strings.HasSuffix(f, encExt) {
				continue
			}
			src := filepath.Join(dir, f)
			dst := src + encExt
			if err := encryptFile(src, dst, key); err != nil {
				fmt.Printf("encode 失败: %s\n", err)
				continue
			}
			fmt.Printf("encode: %s -> %s\n", src, dst)
			if clean {
				os.Remove(src)
				fmt.Printf("clean: 删除原文 %s\n", src)
			}
		}

	case "decode":
		if password == "" {
			fmt.Println("错误：请输入 --password")
			return
		}
		key := generateKey(password)
		encExt := "." + suffix
		for _, f := range targetFiles {
			if !strings.HasSuffix(f, encExt) {
				continue
			}
			src := filepath.Join(dir, f)
			dst := strings.TrimSuffix(src, encExt)
			if err := decryptFile(src, dst, key); err != nil {
				fmt.Printf("decode 失败: %s\n", err)
				continue
			}
			fmt.Printf("decode: %s -> %s\n", src, dst)
			if clean {
				os.Remove(src)
				fmt.Printf("clean: 删除加密文件 %s\n", src)
			}
		}

	default:
		fmt.Println("未知命令")
	}
}