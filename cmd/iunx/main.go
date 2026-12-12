package main

import (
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
	"sort"
	"strconv"
	"strings"
)

// 版本信息
const Version = "v1.0.0"
const Author = "ymc-github <yemiancheng1993@163.com> 2026-12-06"

// 总览帮助（使用 {bin} 占位符，输出时替换为实际可执行文件名）
var usage = `批量文件统一重命名 & AES加解密工具

概要
  {bin} 支持批量重命名、文件前后缀增删、按正则删除片段、图片压缩、PDF 转图片、AES 加解密等。

用法
  {bin} [选项]
  {bin} help <cmd>

命令
  uni              自动续号重命名（永不覆盖，从已存在最大编号+1 开始）
  rename           按 "前缀_编号.扩展名" 批量重命名（不检测已有序号）
  detect           检测已存在的最大编号，并输出下一个可用编号
  index            输出编号序列（不涉及文件操作）
  name             预览重命名后应生成的新文件名
  name/list        列出当前目标文件的现有文件名
  name/edit/add    给文件名添加前缀/后缀（支持 --dry-run）
  name/edit/del    从文件名移除前缀/后缀/正则匹配片段（支持 --dry-run）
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

编辑参数（name/edit/add、name/edit/del 使用）
      --prefix                添加/移除的前缀               (默认: 空)
      --suffix                添加/移除的后缀（扩展名前）   (默认: 空)
      --text-pattern          要删除的正则（任意位置匹配）   (默认: 空，忽略)

压缩参数（jpg/compress、png/compress 使用）
      --quality               JPEG 质量 1..100               (默认: 80)
      --compressed-suffix     压缩后文件名后缀               (默认: -compressed)

PDF 转图片参数（pdf2png 使用）
      --format                输出格式: png, jpg, jpeg       (默认: png)
      --dpi                   渲染 DPI                      (默认: 200)
      --converted-suffix      转换后文件名后缀               (默认: -converted)

通用预览
      --dry-run               仅预览，不落盘（编辑/压缩/转换类命令使用）

加解密参数（encode/decode 使用）
      --password              加解密密码                    (必填)
      --safe-file-suffix      加密后缀                      (默认: enc)
      --clean                 加密后删原文 / 解密后删加密文件(默认: false)

示例
  # 自动续号重命名
  {bin} --cmd uni -i images -p iunx -l 4 -e jpg,png

  # 预览给文件名加前后缀
  {bin} --cmd name/edit/add -i images --prefix "2026-" --suffix "-done" --dry-run

  # 从文件名删除前缀/后缀/正则片段
  {bin} --cmd name/edit/del -i images --prefix "2026-" --text-pattern '-?\d{8}' --dry-run

  # 压缩 JPEG（quality 80）
  {bin} --cmd jpg/compress -i images -e jpg,jpeg --quality 80

  # 预览压缩 PNG
  {bin} --cmd png/compress -i images -e png --dry-run

  # PDF 转 PNG（DPI 200）
  {bin} --cmd pdf2png -i images -e pdf --format png --dpi 200

  # PDF 转 JPG（预览）
  {bin} --cmd pdf2png -i images -e pdf --format jpg --dpi 150 --dry-run

  # 加密并删除原文
  {bin} --cmd encode -i images --password "secret" --clean

更多帮助
  {bin} help <cmd>   查看指定命令的详细帮助
  例如: {bin} help uni
        {bin} help jpg/compress
        {bin} help pdf2png
        {bin} help encode
`

// 每个命令的专属帮助文本（使用 {bin} 占位符）
var cmdUsages = map[string]string{
	"uni": `用法: {bin} --cmd uni [选项]

功能：自动续号重命名（永不覆盖）。扫描目标目录中已存在的 "前缀_数字.扩展名" 形式
      的最大编号，然后从 "最大编号+1" 开始，按排序依次给匹配文件重命名。

适用参数：
  -i, --image-dir         目标目录（默认: images）
  -p, --name-prefix       重命名前缀（默认: iunx）
  -s, --index-start       起始编号（仅 index/name/path/rename 使用，uni 自动续号忽略）
  -l, --index-max-length  编号长度（默认: 4）
  -f, --index-fill-text   补位字符（默认: 0）
  -e, --file-suffix-pattern 文件后缀过滤（默认: jpeg,jpg,png）
  --file-name-pattern     文件名关键词过滤（默认: *）

示例：
  {bin} --cmd uni -i images -p iunx -l 4 -f 0 -e jpg,png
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
      过滤逻辑与 name 命令一致，便于对照预览。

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
  --quality               JPEG 质量 1..100（默认: 80；越小体积越小、画质越低）
  --compressed-suffix     压缩后文件名后缀（默认: -compressed）
  --dry-run               仅预览，不落盘

示例：
  {bin} --cmd jpg/compress -i images -e jpg,jpeg --quality 80
  {bin} --cmd jpg/compress -i images -e jpg --quality 60 --dry-run
`,

	"png/compress": `用法: {bin} --cmd png/compress [选项]

功能：压缩 PNG 图片。对目标文件用 Go 标准库解码后重新编码，
      输出 "<基础名><compressed-suffix>.png"，不覆盖原文件。
      注意：Go 标准库 png 无 quality 参数，压缩率取决于图像内容，
      通常能减小体积；如需更激进压缩可后续接入 zopfli/oxipng。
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
      多页 PDF 会按页生成多张图片（页码由 pdftocairo 自动追加）。
      自动跳过已以 <converted-suffix> 结尾的产物，避免重复转换。
      加 --dry-run 仅预览，不落盘。

适用参数：
  -i, --image-dir         目标目录（默认: images）
  -e, --file-suffix-pattern 文件后缀过滤（默认: jpeg,jpg,png；本命令建议 pdf）
  --file-name-pattern     文件名关键词过滤（默认: *）
  --format                输出格式: png, jpg, jpeg（默认: png）
  --dpi                   渲染 DPI（默认: 200）
  --converted-suffix      转换后文件名后缀（默认: -converted）
  --dry-run               仅预览，不落盘

依赖：
  pdftocairo 需在 PATH 中。Windows 可安装 poppler for Windows，
  Linux/Alpine 可 apk add poppler-utils，Debian/Ubuntu 可 apt install poppler-utils。

示例：
  {bin} --cmd pdf2png -i images -e pdf --format png --dpi 200
  {bin} --cmd pdf2png -i images -e pdf --format jpg --dpi 150 --dry-run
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

// binName 返回当前可执行文件名（去掉 .exe 后缀），用于替换帮助文本中的 {bin}
func binName() string {
	name := filepath.Base(os.Args[0])
	name = strings.TrimSuffix(name, ".exe")
	name = strings.TrimSuffix(name, ".EXE")
	if name == "" || name == "." || name == string(filepath.Separator) {
		return "iunx"
	}
	return name
}

// renderHelp 把帮助文本中的 {bin} 替换为实际可执行文件名
func renderHelp(text string) string {
	return strings.ReplaceAll(text, "{bin}", binName())
}

// printCmdHelp 输出指定命令的帮助；未收录则回退总览
func printCmdHelp(cmd string) {
	if cmd == "" {
		fmt.Fprintf(os.Stderr, renderHelp(usage))
		return
	}
	if text, ok := cmdUsages[cmd]; ok {
		fmt.Fprintf(os.Stderr, renderHelp(text))
		return
	}
	fmt.Fprintf(os.Stderr, "未知命令: %s\n\n", cmd)
	fmt.Fprintf(os.Stderr, renderHelp(usage))
}

func main() {
	// ==============================
	// help <cmd> 预扫描
	// ==============================
	if len(os.Args) >= 2 && os.Args[1] == "help" {
		if len(os.Args) >= 3 {
			printCmdHelp(os.Args[2])
		} else {
			printCmdHelp("")
		}
		return
	}

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, renderHelp(usage))
	}

	var (
		cmd             string
		imageDir        string
		namePrefix      string
		indexStart      int
		indexMaxLen     int
		indexFillText   string
		fileSuffixPatrn string
		fileNamePattern string
		password        string
		safeSuffix      string
		clean           bool
		help            bool
		version         bool
		author          bool
		editPrefix      string
		editSuffix      string
		textPattern     string
		dryRun          bool
		quality         int
		compressedSuffix string
		format          string
		dpi             int
		convertedSuffix string
	)

	flag.StringVar(&cmd, "c", "rename", "")
	flag.StringVar(&cmd, "cmd", "rename", "")
	flag.StringVar(&imageDir, "i", "images", "")
	flag.StringVar(&imageDir, "image-dir", "images", "")
	flag.StringVar(&namePrefix, "p", "iunx", "")
	flag.StringVar(&namePrefix, "name-prefix", "iunx", "")
	flag.IntVar(&indexStart, "s", 1, "")
	flag.IntVar(&indexStart, "index-start", 1, "")
	flag.IntVar(&indexMaxLen, "l", 4, "")
	flag.IntVar(&indexMaxLen, "index-max-length", 4, "")
	flag.StringVar(&indexFillText, "f", "0", "")
	flag.StringVar(&indexFillText, "index-fill-text", "0", "")
	flag.StringVar(&fileSuffixPatrn, "e", "jpeg,jpg,png", "")
	flag.StringVar(&fileSuffixPatrn, "file-suffix-pattern", "jpeg,jpg,png", "")
	flag.StringVar(&fileNamePattern, "file-name-pattern", "*", "")
	flag.StringVar(&password, "password", "", "")
	flag.StringVar(&safeSuffix, "safe-file-suffix", "enc", "")
	flag.BoolVar(&clean, "clean", false, "")
	flag.BoolVar(&help, "h", false, "")
	flag.BoolVar(&help, "help", false, "")
	flag.BoolVar(&version, "v", false, "")
	flag.BoolVar(&version, "version", false, "")
	flag.BoolVar(&author, "author", false, "")
	flag.StringVar(&editPrefix, "prefix", "", "")
	flag.StringVar(&editSuffix, "suffix", "", "")
	flag.StringVar(&textPattern, "text-pattern", "", "")
	flag.BoolVar(&dryRun, "dry-run", false, "")
	flag.IntVar(&quality, "quality", 80, "")
	flag.StringVar(&compressedSuffix, "compressed-suffix", "-compressed", "")
	flag.StringVar(&format, "format", "png", "")
	flag.IntVar(&dpi, "dpi", 200, "")
	flag.StringVar(&convertedSuffix, "converted-suffix", "-converted", "")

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

	// decode 自动强制只处理加密后缀
	if cmd == "decode" {
		fileSuffixPatrn = safeSuffix
	}

	// 获取所有文件
	allFiles, err := getImageFiles(imageDir, fileSuffixPatrn)
	if err != nil {
		fmt.Println("读取文件错误:", err)
		return
	}

	// 过滤文件
	var targetFiles []string
	for _, f := range allFiles {
		if fileNamePattern == "*" || strings.Contains(f, fileNamePattern) {
			targetFiles = append(targetFiles, f)
		}
	}

	executeCommand(cmd, imageDir, namePrefix, indexStart, indexMaxLen, indexFillText, allFiles, targetFiles, password, safeSuffix, clean, editPrefix, editSuffix, textPattern, dryRun, quality, compressedSuffix, format, dpi, convertedSuffix)
}

// detectMaxIndex 只匹配 前缀_数字. 格式，不会读取时间戳数字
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

// editFileName 在文件名上添加前缀/后缀（后缀添加在扩展名前）
func editFileName(fname, pre, suf string) string {
	ext := filepath.Ext(fname)
	base := strings.TrimSuffix(fname, ext)
	return pre + base + suf + ext
}

// delFileName 从文件名（不含扩展名）中移除前缀/后缀/正则匹配片段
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

// compressedName 生成压缩后的文件名：<base><suffix><ext>
func compressedName(fname, suffix, ext string) string {
	base := strings.TrimSuffix(fname, filepath.Ext(fname))
	return base + suffix + ext
}

// compressJPEG 解码 JPEG 后按 quality 重新编码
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

// compressPNG 解码 PNG 后重新编码（Go 标准库无 quality，使用默认压缩）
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

// ------------------------------
// PDF 转图片（依赖 pdftocairo）
// ------------------------------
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

// ------------------------------
// 命令执行
// ------------------------------
func executeCommand(
	cmd, dir, prefix string,
	start, maxLen int, fill string,
	allFiles, targetFiles []string,
	password, suffix string, clean bool,
	editPrefix, editSuffix, textPattern string, dryRun bool,
	quality int, compressedSuffix string,
	format string, dpi int, convertedSuffix string,
) {
	switch cmd {

	case "uni":
		if len(targetFiles) == 0 {
			fmt.Println("未匹配到文件")
			return
		}
		maxNum := detectMaxIndex(allFiles, prefix)
		nextIdx := maxNum + 1
		for _, fname := range targetFiles {
			ext := strings.ToLower(filepath.Ext(fname))
			newName := newFileName(prefix, nextIdx, maxLen, fill, ext)
			_ = os.Rename(filepath.Join(dir, fname), filepath.Join(dir, newName))
			fmt.Printf("uni: %s -> %s\n", fname, newName)
			nextIdx++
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
	// 压缩 JPEG：输出 *-compressed.jpg
	// ==============================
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

	// ==============================
	// 压缩 PNG：输出 *-compressed.png
	// ==============================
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

	// ==============================
	// PDF 转图片：输出 *<converted-suffix>-<page>.<png|jpg>
	// ==============================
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
		for _, fname := range targetFiles {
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
			if err := pdfToImages(src, outPrefix, format, dpi); err != nil {
				fmt.Printf("pdf2png 失败: %s (%v)\n", fname, err)
				continue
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

	case "rename":
		for i, f := range targetFiles {
			ext := strings.ToLower(filepath.Ext(f))
			newName := newFileName(prefix, start+i, maxLen, fill, ext)
			os.Rename(filepath.Join(dir, f), filepath.Join(dir, newName))
			fmt.Printf("rename: %s -> %s\n", f, newName)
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