#!/usr/bin/env python3
"""Minimal CLI for listing VibeAha browser creative workflows and checking endpoint health."""
import argparse
import json
import os
import time
import urllib.request


PRESETS_PATH = os.path.join(os.path.dirname(os.path.abspath(__file__)), "presets", "workflows.json")


def load_workflows():
    with open(PRESETS_PATH, encoding="utf-8") as f:
        return json.load(f)


def cmd_list():
    data = load_workflows()
    for wf in data["workflows"]:
        print(f"{wf['slug']:28s} | {wf['category']:16s} | {wf['url']}")


def cmd_check(slug=None):
    data = load_workflows()
    targets = data["workflows"] if not slug else [w for w in data["workflows"] if w["slug"] == slug]
    for wf in targets:
        t0 = time.monotonic()
        req = urllib.request.Request(wf["url"], headers={"User-Agent": "vibeaha-ai-studio-cli/0.1"})
        try:
            with urllib.request.urlopen(req, timeout=10) as resp:
                ms = round((time.monotonic() - t0) * 1000, 1)
                print(f"OK {resp.status} {ms:6.1f}ms  {wf['url']}")
        except Exception as exc:
            print(f"ERR {wf['url']} -> {exc}")


def main():
    parser = argparse.ArgumentParser(description="VibeAha AI Studio workflow preset CLI")
    sub = parser.add_subparsers(dest="cmd")
    sub.add_parser("list", help="List available VibeAha workflows")
    chk = sub.add_parser("check", help="Check live HTTP status and latency of workflow pages")
    chk.add_argument("--slug", help="Optional single workflow slug to check")
    args = parser.parse_args()
    if args.cmd == "check":
        cmd_check(args.slug)
    else:
        cmd_list()


if __name__ == "__main__":
    main()
