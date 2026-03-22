#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""
从 tt.md 读取每行 URL，按「原 URL + &event_type=84&event_time=毫秒时间戳」格式发起 GET 请求。
日志输出使用英文。
"""

from __future__ import annotations

import argparse
import sys
import time
import urllib.error
import urllib.request
from pathlib import Path


EVENT_TYPE = "84"


def build_url(base: str) -> str:
    """拼接查询参数：&event_type=84&event_time=<13 位毫秒时间戳>"""
    base = base.strip()
    event_time_ms = int(time.time() * 1000)
    return f"{base}&event_type={EVENT_TYPE}&event_time={event_time_ms}"


def load_urls(md_path: Path) -> list[str]:
    text = md_path.read_text(encoding="utf-8")
    urls: list[str] = []
    for line in text.splitlines():
        line = line.strip()
        if not line or line.startswith("#"):
            continue
        if line.startswith("http://") or line.startswith("https://"):
            urls.append(line)
    return urls


def main() -> int:
    parser = argparse.ArgumentParser(
        description="Read URLs from tt.md and GET with event_type/event_time."
    )
    parser.add_argument(
        "-f",
        "--file",
        type=Path,
        default=Path(__file__).resolve().parent / "tt.md",
        help="Path to tt.md (default: tt.md next to this script)",
    )
    parser.add_argument(
        "--dry-run",
        action="store_true",
        help="Only print URLs, do not send HTTP requests",
    )
    parser.add_argument(
        "--index",
        type=int,
        metavar="N",
        default=None,
        help="Only send the N-th URL (1-based), e.g. --index 15 to retry one line",
    )
    parser.add_argument(
        "--retries",
        type=int,
        default=5,
        help="On 503/502/504, retry up to this many times (default: 5)",
    )
    parser.add_argument(
        "--retry-delay",
        type=float,
        default=2.0,
        help="Seconds to wait between retries (default: 2.0)",
    )
    args = parser.parse_args()

    if not args.file.is_file():
        print(f"ERROR: file not found: {args.file}", file=sys.stderr)
        return 1

    urls = load_urls(args.file)
    if not urls:
        print("ERROR: no http(s) URLs found in file", file=sys.stderr)
        return 1

    if args.index is not None:
        if args.index < 1 or args.index > len(urls):
            print(f"ERROR: --index {args.index} out of range (1..{len(urls)})", file=sys.stderr)
            return 1
        urls = [urls[args.index - 1]]
        start_index = args.index
    else:
        start_index = 1

    print(f"INFO: loaded {len(urls)} URL(s) from {args.file}")

    ok = 0
    fail = 0
    for offset, base in enumerate(urls):
        i = start_index + offset
        full = build_url(base)
        if args.dry_run:
            print(f"[{i}] {full}")
            ok += 1
            continue
        attempt = 0
        while attempt <= args.retries:
            try:
                req = urllib.request.Request(
                    full,
                    method="GET",
                    headers={"User-Agent": "send_tt.py/1.0"},
                )
                with urllib.request.urlopen(req, timeout=30) as resp:
                    code = resp.getcode()
                print(f"[{i}] OK status={code}")
                ok += 1
                break
            except urllib.error.HTTPError as e:
                if e.code in (502, 503, 504) and attempt < args.retries:
                    attempt += 1
                    print(
                        f"[{i}] HTTP {e.code}, retry {attempt}/{args.retries} after {args.retry_delay}s...",
                        file=sys.stderr,
                    )
                    time.sleep(args.retry_delay)
                    full = build_url(base)
                    continue
                print(f"[{i}] FAIL HTTP {e.code}: {e.reason}", file=sys.stderr)
                fail += 1
                break
            except urllib.error.URLError as e:
                print(f"[{i}] FAIL URL error: {e.reason}", file=sys.stderr)
                fail += 1
                break
            except Exception as e:
                print(f"[{i}] FAIL {e!r}", file=sys.stderr)
                fail += 1
                break

    print(f"INFO: done ok={ok} fail={fail}")
    return 0 if fail == 0 else 2


if __name__ == "__main__":
    sys.exit(main())
