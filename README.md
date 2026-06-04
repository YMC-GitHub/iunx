# iunx - 批量文件重命名 & 加解密工具
**一站式文件批量处理工具**，支持自动续号重命名、关键词过滤、AES-256文件加密/解密，支持本地运行 + 容器化部署。


##  ✨ 核心功能
1. **`uni` 智能自动续号重命名**（永不覆盖）
2. **`rename` 手动指定编号重命名**
3. **`detect` 检测目录最大编号**（脚本友好，纯数字输出）
4. **`index/name/path` 预览编号/文件名/路径**
5. **`encode/decode` AES-256 文件加密解密**
6. **`--file-name-pattern` 全局关键词过滤**（所有命令通用）


## 📌 完整参数说明（完整版）
| 短参数 | 长参数 | 说明 | 默认值 |
|-------|-------|------|--------|
| -c | --cmd | 命令：uni/rename/detect/index/name/path/encode/decode | rename |
| -i | --image-dir | 目标文件目录 | images |
| -p | --name-prefix | 重命名前缀 | iunx |
| -s | --index-start | 手动起始编号 | 1 |
| -l | --index-max-length | 编号长度（补0） | 4 |
| -f | --index-fill-text | 补位字符 | 0 |
| -e | --file-suffix-pattern | 文件后缀过滤 | jpg,jpeg,png |
| | --file-name-pattern | 文件名关键词过滤 | *（全部） |
| | --password | 加密/解密密码 | - |
| | --safe-file-suffix | 加密文件后缀 | enc |
| | --clean | 加密删原文 / 解密删加密文件 | false |
| -h | --help | 帮助 | - |
| -v | --version | 版本 | - |


## 🚀 最常用命令示例
### 1. 自动续号重命名（永不覆盖）
```bash
./bin/iunx -c uni -i /data --file-name-pattern "2026-06-03"
```

### 2. 检测目录最大编号
```bash
./bin/iunx -c detect -i /data
```

### 3. 手动批量重命名
```bash
./bin/iunx -c rename -i /data -s 100 -p myfile
```

### 4. 文件加密
```bash
./bin/iunx -c encode -i /data --password 123456
```

### 5. 文件解密 + 删除原加密文件
```bash
./bin/iunx -c decode -i /data --password 123456 --clean
```

## 🐳 容器化运行（完整教程）
### 1. 构建镜像
```bash
# 构建 可执行文件 并导出到 bin/ 目录下
docker build --progress=plain -f Dockerfile.iunx --target export -o bin .

# 构建镜像 容器运行时
docker build --progress=plain -f Dockerfile.iunx --target runtime -t ymc/iunx .

```

### 2. 容器内运行命令（挂载目录）
```bash
docker run -it --rm -w /app -v "$(pwd):/app" -v "/mnt/i/capture4:/data" ymc/iunx bash
# docker run -it --rm -w /app -v "$(pwd):/app" -v "/mnt/i/capture2:/data" ymc/iunx bash


iunx --help

iunx --version

# 自动续号重命名
iunx -c uni -i /data --file-name-pattern "2026-06-03"

# 检测编号
iunx -c detect -i /data -p "iunx"

# 加密
iunx -c encode -i /data --password 123456 --safe-file-suffix "enc" --file-name-pattern "1605"

# 解密
iunx -c decode -i /data --password 123456 --file-suffix-pattern "enc" --clean

iunx -c uni -i /data --file-name-pattern "001.mp4"
iunx -c uni -i /data --file-name-pattern "002.mp4"
iunx -c uni -i /data --file-name-pattern "003.mp4"
iunx -c uni -i /data --file-name-pattern "004.mp4"
iunx -c uni -i /data --file-name-pattern "005.mp4"
# iunx -c uni -i /data
# iunx -c uni -i /data -p "bg"

iunx -c encode -i /data --password 123456 --clean --file-name-pattern "bg_0001"  --safe-file-suffix "enc"
iunx -c decode -i /data --password 123456 --clean --file-name-pattern "bg_0001" --file-suffix-pattern "enc" 
```

### 3. 容器化优势
- 无需安装 Go 环境
- 跨平台一致运行
- 安全隔离，不污染系统

---

## 📁 项目结构
```
iunx/
├── cmd/iunx/main.go    # 主程序
├── Dockerfile.iunx     # 容器构建文件
├── README.md           # 文档
└── bin/                # 编译后二进制
```



## 🛡️ 安全特性
- **uni 命令绝对不覆盖**：自动检测最大编号 +1 开始
- 加密使用 **AES-256-CTR** 高强度加密
- 全局关键词过滤，精准操作文件
- 所有操作日志可追溯
