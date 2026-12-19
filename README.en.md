# iunx

Batch file renaming & AES encryption/decryption tool.

`iunx` is a single-binary command-line tool focused on **batch file processing**: batch renaming, prefix/suffix add/remove, regex-based fragment removal, archiving, deletion, image compression, PDF-to-image conversion, AES encryption/decryption, and more — all through one entry point.

- Version: `v2026.12.20`
- Author: ymc-github <yemiancheng1993@163.com> (https://github.com/ymc-gitHub)
- Platforms: Linux / macOS / Windows (Windows has dedicated handling for PDF-to-image)

---

## Table of Contents

- [Installation](#installation)
- [Quick Start](#quick-start)
- [Command Overview](#command-overview)
- [Common Flags](#common-flags)
- [Command Reference](#command-reference)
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
- [Examples](#examples)
- [FAQ](#faq)
- [Help](#help)

---

## Installation

### Download

Download the binary for your platform from the releases page:

- Linux: `iunx`
- Windows: `iunx.exe`
- macOS: `iunx`

Put it on your `PATH`:

```bash
# Linux/macOS
chmod +x iunx
sudo mv iunx /usr/local/bin/

# Windows: add the directory containing iunx.exe to PATH
```

### Build from source

Requires Go 1.20+ (or whatever `go.mod` specifies).

```bash
# Linux/macOS
go build -ldflags="-w -s" -o iunx .

# Windows
go build -ldflags="-w -s" -o iunx.exe .
```

### External dependency (only for pdf2png)

`pdf2png` depends on Poppler's `pdftocairo`:

- Debian/Ubuntu: `sudo apt install poppler-utils`
- Alpine: `apk add poppler-utils`
- Windows: install poppler for Windows or unpin's `poppler-utils`; make sure `pdftocairo.exe` is on `PATH`
- macOS: `brew install poppler`

Other commands have no external dependencies.

---

## Quick Start

```bash
# Auto-increment rename (writes <target-dir>/uni.log)
iunx --cmd uni -i images -p iunx -l 4 -e jpg,png

# Preview new file names after rename
iunx --cmd name -i images -p iunx -s 1 -l 4

# Preview adding prefix/suffix
iunx --cmd name/edit/add -i images --prefix "2026-" --suffix "-done" --dry-run

# Archive into a date-named directory
iunx --cmd file/todir -i images -e jpg,png --out-dir-name "archive-%Y%m%d" --dry-run

# Soft-delete matched files (append .del)
iunx --cmd file/rm -i images -e jpg --dry-run

# Compress JPEG
iunx --cmd jpg/compress -i images -e jpg,jpeg --quality 80

# PDF to PNG
iunx --cmd pdf2png -i images -e pdf --format png --dpi 200

# Encrypt and delete originals
iunx --cmd encode -i images --password "secret" --clean
```

---

## Command Overview

| Command | Description |
|---|---|
| `uni` | Auto-increment rename (never overwrites; starts from existing max index + 1) |
| `uni/undo` | Revert `uni` renames using `uni.log` (supports `--dry-run`) |
| `rename` | Batch rename as `<prefix>_<index>.<ext>` (does not check existing indexes) |
| `detect` | Detect the max existing index and print the next available index |
| `index` | Print the index sequence (no file operations) |
| `name` | Preview new file names after rename |
| `name/list` | List current names of target files |
| `name/edit/add` | Add prefix/suffix to file names (supports `--dry-run`) |
| `name/edit/del` | Remove prefix/suffix/regex fragment from file names (supports `--dry-run`) |
| `file/todir` | Archive matched files into an archive directory (copy/move, `--dry-run`) |
| `file/rm` | Delete matched files (soft/hard, `--soft-label`, `--text-pattern`, `--dry-run`) |
| `jpg/compress` | Compress JPEG (re-encode by `--quality`, output `*-compressed.jpg`) |
| `png/compress` | Compress PNG (re-encode, output `*-compressed.png`) |
| `pdf2png` | PDF to images (via `pdftocairo`, png/jpg, output `*-converted.*`) |
| `path` | Preview new full paths after rename |
| `path/list` | List current full paths of target files |
| `encode` | AES-CTR encrypt target files (requires `--password`) |
| `decode` | Decrypt `.enc` files (requires `--password`; only encrypted suffixes) |

---

## Common Flags

| Flag | Description | Default |
|---|---|---|
| `-i, --image-dir` | Target directory | `images` |
| `-e, --file-suffix-pattern` | File suffix filter, comma-separated | `jpeg,jpg,png` |
| `--file-name-pattern` | Filename keyword filter | `*` |
| `-h, --help` | Show help | |
| `-v, --version` | Show version | |
| `--author` | Show author | |

> `-e *` disables suffix filtering; `--file-name-pattern` uses substring matching (`*` means all).

---

## Command Reference

### uni / uni/undo

**uni**: Auto-increment rename, never overwrites. Scans the directory for the max index of `<prefix>_<number>.<ext>`, then renames matched files starting from `max+1` in sorted order. Appends `old -> new` lines to `<target-dir>/uni.log`; use `uni/undo` to revert.

**uni/undo**: Reads `uni.log` and reverts `new -> old` in reverse order. Skips missing files and conflicting targets. Supports `--dry-run` (preview only) and `--clean-log` (remove reverted entries from the log on success).

Flags:

| Flag | Description | Default |
|---|---|---|
| `-p, --name-prefix` | Rename prefix | `iunx` |
| `-s, --index-start` | Start index (ignored by `uni` auto-increment) | `1` |
| `-l, --index-max-length` | Index width | `4` |
| `-f, --index-fill-text` | Padding character | `0` |
| `--log-file` | `uni` log path | `<target-dir>/uni.log` |
| `--clean-log` | Remove reverted entries from log on `undo` success | `false` |
| `--dry-run` | Preview only, no writes | `false` |

Examples:

```bash
iunx --cmd uni -i images -p iunx -l 4 -f 0 -e jpg,png
iunx --cmd uni/undo -i images --dry-run
iunx --cmd uni/undo -i images --clean-log
```

---

### rename / detect / index

**rename**: Batch rename as `<prefix>_<index>.<ext>`, starting from `--index-start`. **Does not check existing indexes** and may overwrite files — use with care.

**detect**: Detect the max existing index of `<prefix>_<number>.<ext>`. Prints two lines: line 1 = current max; line 2 = next available.

**index**: Print the index sequence based on target file count; no file operations.

Flags: `-p/--name-prefix`, `-s/--index-start`, `-l/--index-max-length`, `-f/--index-fill-text`.

Examples:

```bash
iunx --cmd rename -i images -p iunx -s 1 -l 4
iunx --cmd detect -i images -p iunx
iunx --cmd index -i images -s 1 -l 4 -f 0
```

---

### name / name/list

**name**: Preview only — print new file names after rename as `<prefix>_<index>.<ext>`, no writes.

**name/list**: List current names of target files, no rename.

Examples:

```bash
iunx --cmd name -i images -p iunx -s 1 -l 4
iunx --cmd name/list -i images -e jpg,png
```

---

### name/edit/add / name/edit/del

**name/edit/add**: Add prefix/suffix to file names. Suffix is inserted before the extension. Executes rename by default; use `--dry-run` to preview.

**name/edit/del**: Remove prefix/suffix/regex fragment from the filename (without extension). Order: `TrimPrefix` → `TrimSuffix` → global `--text-pattern` replacement. At least one of `--prefix` / `--suffix` / `--text-pattern` must be specified.

Flags:

| Flag | Description | Default |
|---|---|---|
| `--prefix` | Prefix to add/remove (exact match at start) | empty |
| `--suffix` | Suffix to add/remove (before extension, exact match at end) | empty |
| `--text-pattern` | Regex to remove, any position | empty (ignored) |
| `--dry-run` | Preview only, no writes | `false` |

Examples:

```bash
iunx --cmd name/edit/add -i images -e jpg,png --prefix "2026-" --suffix "-done" --dry-run
iunx --cmd name/edit/del -i images --prefix "2026-" --suffix "-done" --text-pattern "-copy" --dry-run
iunx --cmd name/edit/del -i images --text-pattern '-?\d{8}' --dry-run
```

---

### file/todir

Archive matched files into an archive directory. The archive directory name is given by `--out-dir-name`; its parent is given by `--out-dir` (defaults to `-i`). `--out-dir-name` supports time placeholders (`%Y`, `%y`, `%m`, `%d`, `%H`, `%M`, `%S`), formatted at execution time. The archive directory is created if missing; existing target files are skipped to avoid overwrite.

Archive mode (`--copy-mode`):

- `copy`: copy files to archive, keep originals (default)
- `move`: move files to archive, remove originals

Flags:

| Flag | Description | Default |
|---|---|---|
| `--out-dir` | Parent of archive directory | same as `-i` |
| `--out-dir-name` | Archive directory name, supports time placeholders | `archive-%Y%m%d` |
| `--copy-mode` | `copy` / `move` | `copy` |
| `--dry-run` | Preview only, no writes | `false` |

Time placeholders:

| Placeholder | Meaning |
|---|---|
| `%Y` | 4-digit year (e.g. 2026) |
| `%y` | 2-digit year (e.g. 26) |
| `%m` | 2-digit month (01..12) |
| `%d` | 2-digit day (01..31) |
| `%H` | 2-digit hour (00..23) |
| `%M` | 2-digit minute (00..59) |
| `%S` | 2-digit second (00..59) |

Examples:

```bash
iunx --cmd file/todir -i images -e jpg,png --out-dir-name "archive-%Y%m%d" --dry-run
iunx --cmd file/todir -i images -e jpg --copy-mode move
iunx --cmd file/todir -i images -e jpg --out-dir /tmp/backup --out-dir-name "bak-%Y%m%d-%H%M%S" --copy-mode copy
```

---

### file/rm

Delete matched files. Supports soft-delete and hard-delete.

Delete mode (`--rm-mode`):

- `soft`: soft-delete — append `--soft-label` (default `.del`) to the filename, do not remove
- `hard`: hard-delete — `os.Remove` the file

`--soft-label`: the suffix appended on soft-delete, default `.del`. Files already ending with it are skipped to avoid double-append.

`--text-pattern`: if set, regex-replace the filename base (without extension); if the name changes, use the new name. Soft-delete appends `--soft-label` to the new name; hard-delete still removes the original file. Invalid regex aborts with an error.

`--dry-run`: preview only, no writes.

Flags:

| Flag | Description | Default |
|---|---|---|
| `--rm-mode` | `soft` / `hard` | `soft` |
| `--soft-label` | Soft-delete suffix (appended to filename) | `.del` |
| `--text-pattern` | Regex replace on filename (no-op if empty) | empty (ignored) |
| `--dry-run` | Preview only, no writes | `false` |

Examples:

```bash
iunx --cmd file/rm -i images -e jpg --dry-run
iunx --cmd file/rm -i images -e jpg --soft-label ".deleted"
iunx --cmd file/rm -i images -e jpg --rm-mode hard
iunx --cmd file/rm -i images -e jpg --rm-mode soft --text-pattern "-copy"
```

---

### jpg/compress / png/compress

**jpg/compress**: Decode with Go standard library and re-encode with `--quality`, output `<base><compressed-suffix>.jpg`, keep original. Accepts `.jpg` and `.jpeg` (output always `.jpg`). Skips files already ending with `<compressed-suffix>`.

**png/compress**: Decode and re-encode, output `<base><compressed-suffix>.png`. Skips files already ending with `<compressed-suffix>`.

Flags:

| Flag | Description | Default |
|---|---|---|
| `--quality` | JPEG quality 1..100 | `80` |
| `--compressed-suffix` | Output suffix | `-compressed` |
| `--dry-run` | Preview only, no writes | `false` |

Examples:

```bash
iunx --cmd jpg/compress -i images -e jpg,jpeg --quality 80
iunx --cmd jpg/compress -i images -e jpg --quality 60 --dry-run
iunx --cmd png/compress -i images -e png
```

---

### pdf2png

Convert PDF to images via `pdftocairo`. Outputs PNG by default; use `--format jpg|jpeg` for JPEG. Output `<base><converted-suffix>-<page>.<png|jpg>`, keep the original PDF. Skips files already ending with `<converted-suffix>`.

**Windows compatibility note**: `pdftocairo` on Windows cannot reliably create output paths containing non-ASCII characters (directory name or filename). This command automatically enables a temporary ASCII bridge for non-ASCII output paths: copy source PDF to an ASCII temp dir under `<binName>/pdf2png` (e.g. `<Temp>\iunx\pdf2png`) → `pdftocairo` convert → copy output back to the target name → clean up temp files. Temp root priority:

1. `--temp-dir` (if set and pure ASCII)
2. `os.TempDir()` (if pure ASCII)
3. Platform fallback (Windows `C:\Windows\Temp`; others `/tmp`)

After conversion, it verifies output exists to avoid false success (exit 0 but no output).

Flags:

| Flag | Description | Default |
|---|---|---|
| `--format` | Output format: `png` / `jpg` / `jpeg` | `png` |
| `--dpi` | Render DPI | `200` |
| `--converted-suffix` | Output suffix | `-converted` |
| `--temp-dir` | ASCII temp dir (for the bridge) | system temp dir |
| `--dry-run` | Preview only, no writes | `false` |

Examples:

```bash
iunx --cmd pdf2png -i images -e pdf --format png --dpi 200
iunx --cmd pdf2png -i images -e pdf --format jpg --dpi 150 --dry-run
iunx --cmd pdf2png -i images -e pdf --format jpg --temp-dir "C:\temp\iunx"
```

---

### path / path/list

**path**: Preview only — print new full paths after rename as `<prefix>_<index>.<ext>`, no writes.

**path/list**: List current full paths of target files, no rename.

Examples:

```bash
iunx --cmd path -i images -p iunx -s 1 -l 4
iunx --cmd path/list -i images -e jpg,png
```

---

### encode / decode

**encode**: AES-CTR encrypt target files, output `<original>.<safe-file-suffix>`. `--password` is required.

**decode**: Decrypt `.enc` files (only `--safe-file-suffix` suffixes are processed), restore originals. `--password` is required. `decode` forces the suffix filter to `--safe-file-suffix`, ignoring `-e`.

Flags:

| Flag | Description | Default |
|---|---|---|
| `--password` | Encryption/decryption password (required) | empty |
| `--safe-file-suffix` | Encrypted suffix | `enc` |
| `--clean` | Delete original after encode / delete encrypted file after decode | `false` |

Examples:

```bash
iunx --cmd encode -i images -e jpg,png --password "secret" --clean
iunx --cmd decode -i images --password "secret" --clean
```

---

## Examples

```bash
# 1. Auto-increment rename (writes <target-dir>/uni.log)
iunx --cmd uni -i images -p iunx -l 4 -e jpg,png

# 2. Revert via log
iunx --cmd uni/undo -i images --dry-run
iunx --cmd uni/undo -i images --clean-log

# 3. Preview adding prefix/suffix
iunx --cmd name/edit/add -i images --prefix "2026-" --suffix "-done" --dry-run

# 4. Archive files into a date-named directory (copy by default)
iunx --cmd file/todir -i images -e jpg,png --out-dir-name "archive-%Y%m%d" --dry-run
iunx --cmd file/todir -i images -e jpg,png --copy-mode move

# 5. Soft-delete matched files (append --soft-label, default .del)
iunx --cmd file/rm -i images -e jpg --dry-run
iunx --cmd file/rm -i images -e jpg --soft-label ".deleted"
iunx --cmd file/rm -i images -e jpg --rm-mode hard --text-pattern "-copy"

# 6. Compress JPEG (quality 80)
iunx --cmd jpg/compress -i images -e jpg,jpeg --quality 80

# 7. PDF to PNG (DPI 200)
iunx --cmd pdf2png -i images -e pdf --format png --dpi 200

# 8. PDF to PNG with an explicit ASCII temp dir
iunx --cmd pdf2png -i images -e pdf --format jpg --temp-dir "C:\temp\iunx"

# 9. Encrypt and delete originals
iunx --cmd encode -i images --password "secret" --clean
```

---

## FAQ

### 1. Which commands support `--dry-run`?

Edit commands (`name/edit/add`, `name/edit/del`), delete (`file/rm`), compress (`jpg/compress`, `png/compress`), convert (`pdf2png`), archive (`file/todir`), and `uni/undo`. `uni`, `rename`, `encode`, `decode` do not support `--dry-run`.

### 2. What's the difference between `uni` and `rename`?

`uni` scans for the max existing index and starts from `max+1`, never overwriting. `rename` starts from `--index-start` without checking existing indexes, and may overwrite files. Prefer `uni` for day-to-day batch renaming.

### 3. Where is `uni.log`? Can I change it?

Default: `<target-dir>/uni.log`. Override with `--log-file`.

### 4. How do I recover after a soft delete with `file/rm`?

Soft delete is just a rename (appends `.del` by default). Strip the suffix to recover:

```bash
# Linux/macOS
for f in *.del; do mv "$f" "${f%.del}"; done

# Windows PowerShell
Get-ChildItem *.del | ForEach-Object { Rename-Item $_.FullName ($_.Name -replace '\.del$','') }
```

### 5. Why didn't `file/rm` process files I already soft-deleted?

`getImageFiles` filters by extension. `a.png.del` has extension `.del`, so it won't match `-e png,jpg`. To have it included and hit the "skip (already soft-deleted)" branch, use `-e "*"` or `-e del`.

### 6. Why does `pdf2png` fail on Chinese filenames on Windows?

A temporary ASCII bridge is built in: for non-ASCII output paths, the source PDF is copied to an ASCII temp dir, converted, then copied back to the target name. If `os.TempDir()` itself is non-ASCII, it falls back to the platform default (Windows `C:\Windows\Temp`). You can also pass `--temp-dir` with an explicit pure-ASCII temp directory.

### 7. What are the font warnings `No display font for 'Symbol'` / `'ArialUnicode'` in `pdf2png` output?

Noise from Poppler's font lookup on Windows. They do not affect the conversion result and can be ignored.

### 8. How do I write time placeholders in `--out-dir-name`?

Use `%Y`, `%y`, `%m`, `%d`, `%H`, `%M`, `%S`, e.g. `archive-%Y%m%d`, `bak-%Y%m%d-%H%M%S`. They are formatted at execution time.

### 9. How is the encryption password stored?

`--password` is passed in plain text and not written to disk. Be mindful of shell history leakage; for production, pass it via environment variables or an interactive prompt (not built in yet).

### 10. Which platforms are supported?

Linux, macOS, Windows. `pdf2png` requires `pdftocairo`; other commands have no external dependencies.

---

## Help

```bash
iunx --help            # General help
iunx help <cmd>        # Detailed help for a specific command
iunx --version         # Version
iunx --author          # Author
```

For example:

```bash
iunx help uni
iunx help file/todir
iunx help file/rm
iunx help pdf2png
iunx help encode
```