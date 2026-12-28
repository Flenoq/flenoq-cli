#!/usr/bin/env python3
"""Generate a formula after release artifacts and checksums are available."""
from pathlib import Path
import re
import sys

if len(sys.argv) != 4:
    raise SystemExit("usage: homebrew.py VERSION OWNER/REPO CHECKSUMS")
version, repo, file = sys.argv[1:]
if not re.fullmatch(r"[0-9]+\.[0-9]+\.[0-9]+(?:-[A-Za-z0-9.-]+)?", version) or not re.fullmatch(r"[\w.-]+/[\w.-]+", repo):
    raise SystemExit("invalid version or repository")
sums = dict(line.split(maxsplit=1)[::-1] for line in Path(file).read_text().splitlines() if line.strip())
print('class Flenoq < Formula\n  desc "Flenoq command-line client"\n  homepage "https://github.com/' + repo + '"')
print('  version "' + version + '"')
for system, brew in (("darwin", "macos"), ("linux", "linux")):
    print(f"  on_{brew} do")
    for arch, condition in (("arm64", "arm"), ("amd64", "intel")):
        name = f"flenoq_{version}_{system}_{arch}.tar.gz"
        digest = sums.get(name, "")
        if not re.fullmatch(r"[0-9a-f]{64}", digest):
            raise SystemExit("missing checksum: " + name)
        print(f'    if Hardware::CPU.{condition}?\n      url "https://github.com/{repo}/releases/download/v{version}/{name}"\n      sha256 "{digest}"\n    end')
    print("  end")
print('  def install\n    bin.install "flenoq"\n  end\nend')
