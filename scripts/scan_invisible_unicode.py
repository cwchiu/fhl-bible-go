#!/usr/bin/env python3
"""Scan source trees for invisible-Unicode payloads (GlassWorm-style).

Stdlib only, Python 3.8+. Windows / Linux / macOS.

Why: GlassWorm-class attacks encode a payload in Unicode variation
selectors inside what looks like an empty string; editors and web
review render it as blank, so human review cannot see it. This scans
the byte/codepoint layer instead.

Severity tiers (tuned to keep false positives low in real code):
  HIGH   Variation Selectors Supplement U+E0100-E01EF, Tags
         U+E0000-E007F. Almost never legitimate in source code.
  MEDIUM Variation Selectors U+FE00-FE0D (FE0E/FE0F excluded: they are
         the normal text/emoji presentation selectors), bidi controls
         U+202A-202E / U+2066-2069 (Trojan Source), zero-width and
         word-joiner U+200B, U+200E, U+200F, U+2060-2064, and a BOM
         U+FEFF anywhere except file start.
         U+200C/U+200D (ZWNJ/ZWJ) are NOT flagged: ZWJ is required by
         many emoji sequences and ZWNJ by several scripts.

Exit code: 1 if any finding at or above --fail-on (default: high),
else 0. Use --fail-on medium in CI once the tree is known clean.

Usage:
  python scan_invisible_unicode.py [PATH ...] [--fail-on high|medium|never]
                                   [--exclude DIRNAME ...] [--max-file-mb N]
Defaults: scan current directory; skip .git, node_modules, vendor,
.venv, dist, build, target, __pycache__; skip files > 5 MB and files
that look binary (NUL byte in first 8 KB) or are not valid UTF-8.
"""
import argparse
import os
import sys
import unicodedata

SKIP_DIRS = {".git", "node_modules", "vendor", ".venv", "venv", "dist",
             "build", "target", "__pycache__", ".idea", ".vscode"}


def classify(cp, at_file_start):
    """Return (severity, label) or None."""
    if 0xE0100 <= cp <= 0xE01EF:
        return "HIGH", "variation selector supplement (GlassWorm payload range)"
    if 0xE0000 <= cp <= 0xE007F:
        return "HIGH", "tags character (invisible payload range)"
    if 0xFE00 <= cp <= 0xFE0D:
        return "MEDIUM", "variation selector"
    if 0x202A <= cp <= 0x202E or 0x2066 <= cp <= 0x2069:
        return "MEDIUM", "bidi control (Trojan Source)"
    if cp in (0x200B, 0x200E, 0x200F) or 0x2060 <= cp <= 0x2064:
        return "MEDIUM", "zero-width / word joiner"
    if cp == 0xFEFF and not at_file_start:
        return "MEDIUM", "BOM not at file start"
    return None


def scan_file(path):
    """Yield (line, col, codepoint, severity, label)."""
    with open(path, "rb") as fh:
        raw = fh.read()
    if b"\x00" in raw[:8192]:
        return  # binary
    try:
        text = raw.decode("utf-8")
    except UnicodeDecodeError:
        return  # not UTF-8 text; out of scope for this check
    line, col = 1, 0
    for i, ch in enumerate(text):
        if ch == "\n":
            line, col = line + 1, 0
            continue
        col += 1
        hit = classify(ord(ch), at_file_start=(i == 0))
        if hit:
            yield line, col, ord(ch), hit[0], hit[1]


def iter_files(roots, skip_dirs, max_bytes):
    for root in roots:
        if os.path.isfile(root):
            yield root
            continue
        for dirpath, dirnames, filenames in os.walk(root):
            dirnames[:] = [d for d in dirnames if d not in skip_dirs]
            for name in sorted(filenames):
                path = os.path.join(dirpath, name)
                try:
                    if os.path.getsize(path) <= max_bytes:
                        yield path
                except OSError:
                    continue


def main(argv=None):
    ap = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    ap.add_argument("paths", nargs="*", default=["."])
    ap.add_argument("--fail-on", choices=["high", "medium", "never"],
                    default="high")
    ap.add_argument("--exclude", action="append", default=[],
                    help="extra directory name to skip (repeatable)")
    ap.add_argument("--max-file-mb", type=float, default=5.0)
    args = ap.parse_args(argv)

    skip = SKIP_DIRS | set(args.exclude)
    counts = {"HIGH": 0, "MEDIUM": 0}
    files = 0
    for path in iter_files(args.paths, skip, int(args.max_file_mb * 1024 * 1024)):
        files += 1
        try:
            findings = list(scan_file(path))
        except OSError as exc:
            print(f"WARN cannot read {path}: {exc}", file=sys.stderr)
            continue
        for line, col, cp, sev, label in findings:
            counts[sev] += 1
            name = unicodedata.name(chr(cp), "UNNAMED")
            print(f"{path}:{line}:{col}: {sev} U+{cp:04X} {name} -- {label}")
    print(f"scanned {files} files: {counts['HIGH']} HIGH, "
          f"{counts['MEDIUM']} MEDIUM", file=sys.stderr)
    if args.fail_on == "never":
        return 0
    if counts["HIGH"]:
        return 1
    if args.fail_on == "medium" and counts["MEDIUM"]:
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
