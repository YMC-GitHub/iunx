# iunx - Batch File Renaming & AES Encryption/Decryption Tool
An all-in-one batch file processing utility supporting auto-increment renaming, keyword filtering and AES-256 file encryption/decryption. Available for native execution and Docker container deployment.

## ✨ Core Features
1. **`uni` Smart auto-increment rename**: Auto fetch max existing index and increment sequentially to avoid overwriting files permanently
2. **`rename` Custom-start manual batch renaming**: Specify starting index manually
3. **`detect` Query maximum existing index**: Output pure numeric values for easy shell script parsing
4. **`index/name/path` Preview commands**: Preview serial numbers, target filenames or full absolute paths without modifying files
5. **`encode/decode` AES-256-CTR file encryption & decryption**: Secure symmetric file cipher
6. **`--file-name-pattern` Global filename keyword filter**: Apply filename filtering across all supported subcommands

## 📌 Full CLI Parameter Reference
| Short Flag | Long Flag | Description | Default Value |
|------------|-----------|-------------|---------------|
| `-c` | `--cmd` | Specify running subcommand: `uni/rename/detect/index/name/path/encode/decode` | `rename` |
| `-i` | `--image-dir` | Target working directory storing source files | `images` |
| `-p` | `--name-prefix` | Custom filename prefix for renaming | `iunx` |
| `-s` | `--index-start` | Manually defined starting numeric index | `1` |
| `-l` | `--index-max-length` | Total digit length for zero-padding serial numbers | `4` |
| `-f` | `--index-fill-text` | Fill character used for serial number padding | `0` |
| `-e` | `--file-suffix-pattern` | Suffix filter, comma-separated extension list | `jpg,jpeg,png` |
| - | `--file-name-pattern` | Filter files containing specified keyword; `*` matches all items | `*` |
| - | `--password` | Master passphrase for encryption & decryption (required for encode/decode) | N/A |
| - | `--safe-file-suffix` | Custom suffix appended to encrypted files | `enc` |
| - | `--clean` | Delete original source file after encode; delete encrypted `.enc` file after successful decode | `false` |
| `-h` | `--help` | Print full usage document and exit | N/A |
| `-v` | `--version` | Print application version and exit | N/A |

> Optimization Note: `decode` subcommand automatically filters files with defined encrypted suffix, no need to manually set `--file-suffix-pattern enc`.

## 🚀 Common Usage Examples
### 1. Auto-increment rename (No overwriting risk)
```bash
./bin/iunx -c uni -i /data --file-name-pattern "2026-06-03"
```

### 2. Detect maximum existing serial number in target folder
```bash
./bin/iunx -c detect -i /data
```

### 3. Manual batch rename with custom start index and prefix
```bash
./bin/iunx -c rename -i /data -s 100 -p myfile
```

### 4. Batch encrypt target files
```bash
./bin/iunx -c encode -i /data --password 123456
```

### 5. Decrypt + auto remove encrypted source file
```bash
./bin/iunx -c decode -i /data --password 123456 --clean
```

## 🐳 Docker Container Deployment Guide
### 1. Build Docker Images
```bash
# Compile binary and export executable to local bin folder
docker build --progress=plain -f Dockerfile.iunx --target export -o bin .

# Build runtime docker image for container execution
docker build --progress=plain -f Dockerfile.iunx --target runtime -t ymc/iunx .
```

### 2. Run inside Docker Container with directory mount
```bash
# Enter interactive container shell
docker run -it --rm -w /app -v "$(pwd):/app" -v "/mnt/i/capture4:/data" ymc/iunx bash

# Check help & version
iunx --help
iunx --version

# Auto increment rename with keyword filter
iunx -c uni -i /data --file-name-pattern "2026-06-03"

# Detect max index with custom prefix
iunx -c detect -i /data -p "iunx"

# Encrypt matched files with clean flag (delete origin after encryption)
iunx -c encode -i /data --password 123456 --clean # --safe-file-suffix "enc" --file-name-pattern "1605bg_0001" 

# Decrypt matched encrypted files and remove .enc after success
iunx -c decode -i /data --password 123456 --clean # --safe-file-suffix "enc" --file-name-pattern "bg_0001"

# Additional rename samples
iunx -c uni -i /data --file-name-pattern "001.mp4"
iunx -c uni -i /data --file-name-pattern "002.mp4"
iunx -c uni -i /data -p "bg"
```

### 3. Benefits of Containerized Runtime
- Prebuilt binary, no local Go compiler/environment installation required
- Consistent execution behavior across Linux/Windows/macOS platforms
- Isolated runtime environment without polluting host system filesystem

## 📁 Project Structure
```
iunx/
├── cmd/iunx/main.go    # Application entry source code
├── Dockerfile.iunx     # Multi-stage Docker build definition
├── README.md           # Chinese documentation
├── README.en.md        # English documentation
└── bin/                # Compiled static executable binaries
```

## 🛡️ Security Features
- `uni` logic avoids file overwriting: automatically scan existing prefixed files and start increment from max index +1
- File encryption powered by industry-standard **AES-256-CTR** symmetric cipher
- Precise file filtering via filename keyword matching to prevent unintended file operations
- All rename/encrypt/decrypt actions output runtime logs for audit and traceability