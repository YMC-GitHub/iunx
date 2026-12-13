# iunx

Batch file renaming, image processing, and AES encryption tool.

`iunx` performs batch renaming with auto-incrementing indices, adds/removes
prefixes and suffixes, removes regex-matched fragments, compresses JPEG/PNG,
converts PDF to images, and encrypts/decrypts files with AES-CTR.

- Language: Go (single `main` package)
- Platform: Linux / WSL / Windows (PDF conversion requires `pdftocairo`)
- Binary fallback name: `iunx`

---

## Features

- **Auto-increment rename** — never overwrites; starts from the max existing
  index + 1, writes `uni.log` for undo
- **Undo** — reverse a `uni` run from `uni.log` (with `--dry-run` and
  `--clean-log`)
- **Batch rename** — `prefix_index.ext` (does not detect existing indices)
- **Detect / index / preview** — inspect max index, output index sequences,
  preview new names or full paths
- **Name editing** — add or remove prefixes/suffixes, remove regex-matched
  fragments
- **Image compression** — re-encode JPEG (with `--quality`) or PNG, output
  `*-compressed.*`
- **PDF to image** — convert PDFs via `pdftocairo` to PNG/JPEG, output
  `*-converted-<page>.*`
- **AES-CTR encryption** — encrypt/decrypt files with a password, optional
  cleanup of the source after processing
- **Dry-run everywhere** — preview editing, compression, conversion, and undo

---

## Installation

```bash
# Build from source
go build -o iunx .

# Or install into $GOBIN / $GOPATH/bin
go install .
```

PDF conversion requires `pdftocairo` (from poppler-utils):

```bash
# Alpine
apk add --no-cache poppler-utils

# Debian / Ubuntu
sudo apt install poppler-utils

# Windows
# Install poppler for Windows and add it to PATH
```

---

## Usage

```
iunx --cmd <command> [options]
iunx help <command>
```

### Commands

| Command | Description |
|---|---|
| `uni` | Auto-increment rename (never overwrites, writes `uni.log`) |
| `uni/undo` | Reverse `uni` from `uni.log` (supports `--dry-run`) |
| `rename` | Batch rename to `prefix_index.ext` (no existing-index detection) |
| `detect` | Print the max existing index and the next available index |
| `index` | Print the index sequence (no file operations) |
| `name` | Preview the new file names after renaming |
| `name/list` | List current target file names |
| `name/edit/add` | Add prefix/suffix to file names (`--dry-run` supported) |
| `name/edit/del` | Remove prefix/suffix/regex fragments (`--dry-run` supported) |
| `jpg/compress` | Compress JPEG (`--quality`, output `*-compressed.jpg`) |
| `png/compress` | Compress PNG (output `*-compressed.png`) |
| `pdf2png` | Convert PDF to images via `pdftocairo` (PNG/JPEG) |
| `path` | Preview the new full paths after renaming |
| `path/list` | List current target full paths |
| `encode` | AES-CTR encrypt target files (requires `--password`) |
| `decode` | Decrypt `.enc` files (requires `--password`, only encrypted suffix) |

### Shared options

| Option | Description | Default |
|---|---|---|
| `-i, --image-dir <dir>` | Target directory | `images` |
| `-e, --file-suffix-pattern <list>` | Comma-separated suffix filter | `jpeg,jpg,png` |
| `--file-name-pattern <kw>` | File name keyword filter | `*` |
| `-h, --help` | Show help | — |
| `-v, --version` | Show version | — |
| `--author` | Show author | — |

### Index options (used by `uni`/`rename`/`detect`/`index`/`name`/`path`)

| Option | Description | Default |
|---|---|---|
| `-p, --name-prefix <s>` | Rename prefix | `iunx` |
| `-s, --index-start <n>` | Start index | `1` |
| `-l, --index-max-length <n>` | Index width | `4` |
| `-f, --index-fill-text <s>` | Fill character | `0` |

### `uni.log` options (used by `uni`, `uni/undo`)

| Option | Description | Default |
|---|---|---|
| `--log-file <path>` | `uni` log path | `<target-dir>/uni.log` |
| `--clean-log` | Remove restored entries from the log after `undo` | `false` |

### Edit options (used by `name/edit/add`, `name/edit/del`)

| Option | Description | Default |
|---|---|---|
| `--prefix <s>` | Prefix to add/remove | empty |
| `--suffix <s>` | Suffix to add/remove (before extension) | empty |
| `--text-pattern <re>` | Regex to remove (any position) | empty (ignored) |

### Compression options (used by `jpg/compress`, `png/compress`)

| Option | Description | Default |
|---|---|---|
| `--quality <n>` | JPEG quality 1..100 | `80` |
| `--compressed-suffix <s>` | Output file name suffix | `-compressed` |

### PDF options (used by `pdf2png`)

| Option | Description | Default |
|---|---|---|
| `--format <fmt>` | Output format: `png`, `jpg`, `jpeg` | `png` |
| `--dpi <n>` | Render DPI | `200` |
| `--converted-suffix <s>` | Output file name suffix | `-converted` |

### Preview

| Option | Description | Default |
|---|---|---|
| `--dry-run` | Preview only, no writes (edit/compress/convert/undo) | `false` |

### Encryption options (used by `encode`, `decode`)

| Option | Description | Default |
|---|---|---|
| `--password <pwd>` | Password (required) | — |
| `--safe-file-suffix <s>` | Encrypted suffix | `enc` |
| `--clean` | Delete source after encrypt / delete encrypted file after decrypt | `false` |

---

## Examples

### Auto-increment rename

```bash
iunx --cmd uni -i images -p iunx -l 4 -e jpg,png
```

### Undo

```bash
# Preview
iunx --cmd uni/undo -i images --dry-run

# Apply
iunx --cmd uni/undo -i images

# Also prune restored entries from the log
iunx --cmd uni/undo -i images --clean-log
```

### Add prefix/suffix

```bash
# Preview
iunx --cmd name/edit/add -i images --prefix "2026-" --suffix "-done" --dry-run

# Apply
iunx --cmd name/edit/add -i images --prefix "2026-" --suffix "-done"
```

### Remove prefix/suffix/regex

```bash
iunx --cmd name/edit/del -i images --prefix "2026-" --suffix "-done" --text-pattern "-copy" --dry-run
iunx --cmd name/edit/del -i images --text-pattern '-?\d{8}' --dry-run
```

### Compress JPEG

```bash
iunx --cmd jpg/compress -i images -e jpg,jpeg --quality 80
iunx --cmd jpg/compress -i images -e jpg --quality 60 --dry-run
```

### Compress PNG

```bash
iunx --cmd png/compress -i images -e png
iunx --cmd png/compress -i images -e png --dry-run
```

### PDF to image

```bash
iunx --cmd pdf2png -i images -e pdf --format png --dpi 200
iunx --cmd pdf2png -i images -e pdf --format jpg --dpi 150 --dry-run
```

### Detect / index / preview

```bash
iunx --cmd detect -i images -p iunx
iunx --cmd index  -i images -s 1 -l 4 -f 0
iunx --cmd name   -i images -p iunx -s 1 -l 4
iunx --cmd path   -i images -p iunx -s 1 -l 4
```

### Encrypt / decrypt

```bash
# Encrypt and delete the source
iunx --cmd encode -i images --password "secret" --clean

# Decrypt and delete the encrypted file
iunx --cmd decode -i images --password "secret" --clean
```

### Help and version

```bash
iunx help
iunx help uni/undo
iunx --version
iunx --author
```

---

## Behavior details

### `uni` and `uni.log`

`uni` scans the target directory for files matching `prefix_<number>.<ext>`,
detects the **maximum existing index**, then renames matched files starting
from `max+1` in sorted order. Every rename is appended to `uni.log` as:

```
uni: <old> -> <new>
```

The log path defaults to `<target-dir>/uni.log` and can be overridden with
`--log-file`.

### `uni/undo`

Reads `uni.log` and reverses entries **in reverse order** (to handle chained
renames like `A→B, B→C`). It skips:

- Entries whose `new` file no longer exists.
- Entries whose `old` target already exists (conflict).

With `--dry-run`, nothing is renamed. With `--clean-log`, entries that were
successfully restored are removed from the log by rewriting it.

### `rename`

Renames matched files to `prefix_<index>.<ext>` starting from `--index-start`.
**It does not detect existing indices** and may overwrite same-named files —
use with care. For safe renaming, prefer `uni`.

### `detect`

Prints two lines:

```
<max existing index>
<next available index>
```

### `index`

Prints the index sequence (`start`, `start+1`, ...) formatted with
`--index-max-length` and `--index-fill-text`, without touching files.

### `name` / `path`

Print the **preview** of new file names / new full paths, respectively.
No files are renamed.

### `name/list` / `path/list`

List current target file names / full paths. No file operations.

### `name/edit/add`

Adds `--prefix` at the start and `--suffix` before the extension. At least one
of `--prefix` / `--suffix` must be set. With `--dry-run`, only previews.

### `name/edit/del`

Removes, in order:

1. `--prefix` from the start (`TrimPrefix`)
2. `--suffix` from the end of the base name (`TrimSuffix`)
3. `--text-pattern` globally (regex replace)

At least one of `--prefix` / `--suffix` / `--text-pattern` must be set.
With `--dry-run`, only previews.

### `jpg/compress` / `png/compress`

Decodes the image with the Go standard library and re-encodes it:

- JPEG: `jpeg.Encode` with `Quality = --quality`
- PNG: `png.Encoder` with default compression

Output names use `--compressed-suffix` and the original extension
(`.jpg` for JPEG input, `.png` for PNG). Files that already end with the
compressed suffix are skipped to avoid double compression.

### `pdf2png`

Requires `pdftocairo` in `PATH`. Outputs one image per page as
`<base><converted-suffix>-<page>.<png|jpg>`. Files already ending with the
converted suffix are skipped.

### `encode` / `decode`

- Key derivation: `SHA-256(password)` used as the AES key.
- Mode: AES-CTR with a random IV prepended to the output.
- Encrypted files are written as `<original>.<safe-file-suffix>`.
- `decode` forces the suffix filter to `--safe-file-suffix` (ignores `-e`).
- `--clean` deletes the source after encrypt / deletes the encrypted file
  after decrypt.

### `--dry-run`

In `--dry-run` mode:

- `uni/undo`, `name/edit/add`, `name/edit/del`, `jpg/compress`,
  `png/compress`, `pdf2png` only print what **would** happen.
- No files are renamed, compressed, converted, or deleted.

Note: `encode` / `decode` do not currently honor `--dry-run`; use with care.

---

## Exit codes

| Code | Meaning |
|---|---|
| `0` | Success |
| `1` | Invalid arguments (e.g. missing `--password`, no edit options) |

Individual per-file failures are printed inline and do not abort the run.

---

## Version

`v2026.12.13`

## Author

ymc-github <yemiancheng1993@163.com> (https://github.com/ymc-github)

---

## Notes

- `pdf2png` depends on `pdftocairo` (poppler-utils). Install it before use.
- `encode` / `decode` derive the key from `SHA-256(password)`; the same
  password must be used for decryption. There is no password verification —
  wrong passwords produce garbage output rather than an error.
- `--dry-run` is honored by edit/compress/convert/undo commands, but
  **not** by `encode` / `decode`.
- `uni` never overwrites: it starts from the detected max index + 1 and writes
  `uni.log` for later `uni/undo`.