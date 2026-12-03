#!/usr/bin/env python3
"""Create the shared Sparkle/WinSparkle appcast from already signed assets."""

from __future__ import annotations

import argparse
import datetime as dt
import html
from pathlib import Path


def enclosure(url: str, path: Path, signature: str, os_name: str) -> str:
    attrs = {
        "url": url,
        "length": str(path.stat().st_size),
        "type": "application/octet-stream",
        "sparkle:edSignature": signature,
        "sparkle:os": os_name,
    }
    if os_name.startswith("windows"):
        # Older clients use WinSparkle's default launcher. The installer must
        # still wait for their asynchronous shutdown and recover the old path.
        attrs["sparkle:installerArguments"] = "/DAYGO_UPDATE"
    rendered = " ".join(f'{key}="{html.escape(value, quote=True)}"' for key, value in attrs.items())
    return f"      <enclosure {rendered} />"


def item(version: str, published: str, enclosures: list[str]) -> list[str]:
    escaped = html.escape(version)
    return [
        f"    <item><title>Daygo {escaped}</title>",
        f"      <pubDate>{published}</pubDate>",
        f"      <sparkle:version>{escaped}</sparkle:version>",
        f"      <sparkle:shortVersionString>{escaped}</sparkle:shortVersionString>",
        f"      <link>https://github.com/Jwz-git/Daygo/releases/tag/v{escaped}</link>",
        *enclosures,
        "    </item>",
    ]


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("--version", required=True)
    parser.add_argument("--mac", type=Path, required=True)
    parser.add_argument("--mac-signature", required=True)
    parser.add_argument("--windows", type=Path, required=True)
    parser.add_argument("--windows-signature", required=True)
    parser.add_argument("--windows-arm64", type=Path)
    parser.add_argument("--windows-arm64-signature")
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    if bool(args.windows_arm64) != bool(args.windows_arm64_signature):
        parser.error("--windows-arm64 and --windows-arm64-signature must be supplied together")

    base = f"https://github.com/Jwz-git/Daygo/releases/download/v{args.version}"
    published = dt.datetime.now(dt.timezone.utc).strftime("%a, %d %b %Y %H:%M:%S %z")
    rows = [
        '<?xml version="1.0" encoding="utf-8"?>',
        '<rss version="2.0" xmlns:sparkle="http://www.andymatuschak.org/xml-namespaces/sparkle">',
        "  <channel>",
        "    <title>Daygo updates</title>",
    ]
    rows += item(args.version, published, [enclosure(f"{base}/{args.mac.name}", args.mac, args.mac_signature, "macos")])
    windows_os = "windows-x64" if args.windows_arm64 else "windows"
    windows_enclosures = [enclosure(f"{base}/{args.windows.name}", args.windows, args.windows_signature, windows_os)]
    if args.windows_arm64:
        windows_enclosures.append(enclosure(f"{base}/{args.windows_arm64.name}", args.windows_arm64,
                                            args.windows_arm64_signature, "windows-arm64"))
    rows += item(args.version, published, windows_enclosures)
    rows += ["  </channel>", "</rss>", ""]
    args.output.write_text("\n".join(rows), encoding="utf-8")


if __name__ == "__main__":
    main()
