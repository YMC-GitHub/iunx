package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// 版本信息
const Version = "v1.0.0"

var usage = `批量文件统一重命名 & AES加解密工具
用法: iunx [选项]

命令：
  -c, --cmd         执行命令: uni rename detect index name path encode decode
  -i, --image-dir   目标目录 (默认: images)
  -p, --name-prefix 重命名前缀 (默认: iunx)
  -s, --index-start 起始编号 (默认: 1)
  -l, --index-max-length 编号长度 (默认: 4)
  -f, --index-fill-text 补位字符 (默认: 0)
  -e, --file-suffix-pattern 文件后缀过滤 (默认: jpg,jpeg,png)
  --file-name-pattern 文件名关键词过滤 (默认: *)
  --password        加解密密码
  --safe-file-suffix 加密后缀 (默认: enc)
  --clean           加密后删原文 / 解密后删加密文件
  -h, --help        帮助
  -v, --version     版本
`

func main() {
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, usage)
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

	flag.Parse()

	if help || len(os.Args) == 1 {
		flag.Usage()
		return
	}
	if version {
		fmt.Println(Version)
		return
	}

	// ==============================
	// 【优化 1】decode 自动强制只处理加密后缀
	// ==============================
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

	executeCommand(cmd, imageDir, namePrefix, indexStart, indexMaxLen, indexFillText, allFiles, targetFiles, password, safeSuffix, clean)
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

// ------------------------------
// 命令执行
// ------------------------------
func executeCommand(
	cmd, dir, prefix string,
	start, maxLen int, fill string,
	allFiles, targetFiles []string,
	password, suffix string, clean bool,
) {
	switch cmd {

	// ==============================
	// 自动续号重命名（永不覆盖）
	// ==============================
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

	case "path":
		for i, f := range targetFiles {
			ext := strings.ToLower(filepath.Ext(f))
			fmt.Println(filepath.Join(dir, newFileName(prefix, start+i, maxLen, fill, ext)))
		}

	case "rename":
		for i, f := range targetFiles {
			ext := strings.ToLower(filepath.Ext(f))
			newName := newFileName(prefix, start+i, maxLen, fill, ext)
			os.Rename(filepath.Join(dir, f), filepath.Join(dir, newName))
			fmt.Printf("rename: %s -> %s\n", f, newName)
		}

	// ==============================
	// 加密 encode
	// ==============================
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
			// --clean = 加密后删除原文
			if clean {
				os.Remove(src)
				fmt.Printf("clean: 删除原文 %s\n", src)
			}
		}

	// ==============================
	// 解密 decode（自动只处理 .enc）
	// ==============================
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
			// --clean = 解密后删除加密文件
			if clean {
				os.Remove(src)
				fmt.Printf("clean: 删除加密文件 %s\n", src)
			}
		}

	default:
		fmt.Println("未知命令")
	}
}