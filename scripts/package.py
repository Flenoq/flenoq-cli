#!/usr/bin/env python3
"""Build standalone archives and checksums; never publish anything."""
import hashlib
import os
from pathlib import Path
import re
import subprocess
import sys
import tarfile
import zipfile

version = sys.argv[1] if len(sys.argv) == 2 else ""
if not re.fullmatch(r"[0-9]+\.[0-9]+\.[0-9]+(?:-[A-Za-z0-9.-]+)?", version):
    raise SystemExit("usage: package.py VERSION")
out = Path("dist")
out.mkdir(exist_ok=True)
archives = []
for system in ("darwin", "linux", "windows"):
    for arch in ("amd64", "arm64"):
        name = "flenoq.exe" if system == "windows" else "flenoq"
        build = out / "build" / f"{system}_{arch}"
        build.mkdir(parents=True, exist_ok=True)
        binary = build / name
        env = dict(os.environ, GOOS=system, GOARCH=arch, CGO_ENABLED="0")
        subprocess.run(["go", "build", "-trimpath", "-ldflags", f"-s -w -X github.com/Flenoq/flenoq-cli/internal/buildinfo.Version={version}", "-o", str(binary),
                        "./cmd/flenoq"], check=True, env=env)
        stem = f"flenoq_{version}_{system}_{arch}"
        if system == "windows":
            archive = out / (stem + ".zip")
            with zipfile.ZipFile(archive, "w", zipfile.ZIP_DEFLATED) as z:
                z.write(binary, name)
        else:
            archive = out / (stem + ".tar.gz")
            with tarfile.open(archive, "w:gz") as t:
                t.add(binary, arcname=name)
        archives.append(archive)
        binary.unlink()
        build.rmdir()
(out / "build").rmdir()
with (out / "checksums.txt").open("w") as f:
    for archive in archives:
        f.write(f"{hashlib.sha256(archive.read_bytes()).hexdigest()}  {archive.name}\n")
