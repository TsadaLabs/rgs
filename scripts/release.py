"""Offline preflight for a local snapshot. Never push, tag or publish."""
import argparse
import gzip
import hashlib
import json
from pathlib import Path
import re
import secrets
import shutil
import subprocess
import tarfile
import tempfile

ROOT = Path(__file__).resolve().parents[1]
OUTPUT = ROOT / "coverage-release"
ALLOWED = {".go", ".ts", ".vue", ".js", ".mjs", ".json", ".jsonl", ".md", ".css",
           ".csv", ".sql", ".html", ".svg", ".yaml", ".yml", ".sh", ".py"}
EXACT = {"LICENSE", "sdk/ts/LICENSE", ".env.example", ".dockerignore", ".gitignore", "go.mod", "go.sum",
         "examples/storm-of-aether/cover.jpg", "examples/storm-of-aether/cover-v2.jpg", "Makefile", "deploy/Dockerfile", "apps/admin/Dockerfile"}
EXACT.update(f"examples/{game}/mascot.webp" for game in
             ("dice", "flip", "limbo", "plinko", "rock-paper-scissors", "wheel"))
EXACT.update("examples/crazy-cat-time/assets/" + name for name in
             ("studio.webp", "host.webp", "logo.webp", "dive.webp", "gag.webp", "boxes.webp", "guests.webp"))
EXACT.update("examples/meowntal/assets/" + name for name in
             ("rooms.webp", "run.webp", "loot.webp", "logo.webp", "chief.webp"))
EXACT.update("examples/jammin-cats/assets/" + name for name in
             ("city.webp", "cast.webp", "logo.webp", "singers.webp"))
EXACT.update("examples/book-of-raw-tuna/assets/" + name for name in
             ("temple.webp", "cast.webp", "logo.webp", "icons.webp", "book.webp"))
EXACT.update("examples/wanted-dead-or-a-mice/assets/" + name for name in
             ("saloon.webp", "cast.webp", "logo.webp", "icons.webp"))
EXACT.update("examples/treat-bonanza/assets/" + name for name in
             ("bonus.webp", "candy.webp", "logo.webp", "sweets.webp"))
EXACT.update("examples/storm-of-aether/assets/" + name for name in
             ("sky.png", "relics.png", "sky.mp3", "spark.mp3", "bolt.mp3", "crest.png", "cat.png",
              "vase.png", "paw.png", "smash.mp3",
              "eclipse.png", "eclipse.mp3", "rush.mp3", "reward.mp3"))
PRIVATE = re.compile(rb"-----BEGIN [A-Z ]*PRIVATE KEY-----|(?:ghp_|github_pat_|sk_live_)[A-Za-z0-9_]{20,}|"
                     rb"postgres(?:ql)?://[^\s/]+:[^\s/]+@|/(?:Users|home)/[^/\s]+/|"
                     rb"(?i:authorization:\s*bearer\s+[\w.-]{20,})")


SPDX = "AGPL-3.0-only"
# Unmodified GNU document. The version choice is in the project notices.
LICENSE_HASH = "0d96a4ff68ad6d4b6f1f30f713b18d5184912ba8dd389f86aa7710db079abcb0"
LEGAL = ("LICENSE", "COPYRIGHT.md", "CODE_OF_CONDUCT.md", "DISCLAIMER.md", "THIRD_PARTY_NOTICES.md")


def license_check(root):
    for name in ("LICENSE", "sdk/ts/LICENSE"):
        if hashlib.sha256((root / name).read_bytes()).hexdigest() != LICENSE_HASH:
            raise SystemExit("Unexpected GNU license document: " + name)
    for name in ("sdk/ts/package.json", "apps/admin/package.json", "apps/admin/package-lock.json"):
        data = json.loads((root / name).read_text())
        pkg = data["packages"][""] if "packages" in data else data
        if pkg.get("license") != SPDX or ("packages" not in data and pkg.get("private") is not True):
            raise SystemExit("Check package licensing: " + name)
    for name in ("README.md", "COPYRIGHT.md", "THIRD_PARTY_NOTICES.md", "docs/licensing.md",
                 "CONTRIBUTING.md", "COMMERCIAL.md", "sdk/ts/README.md", "sdk/ts/browser/index.js",
                 "api/game.yaml", "api/operator.yaml", "api/wallet.yaml", "api/igsp.yaml", "deploy/Dockerfile"):
        if SPDX not in (root / name).read_text():
            raise SystemExit("Missing license identifier: " + name)
    if "Discussion draft only" not in (root / "CLA.md").read_text():
        raise SystemExit("CLA status requires review")
    for name in (*LEGAL[1:], "README.md", "CLA.md", "SUPPORT.md", "GOVERNANCE.md",
                 "COMMERCIAL.md", "CONTRIBUTING.md", "docs/licensing.md", "docs/release.md"):
        doc = root / name
        for link in re.findall(r'\]\(([^)#]+)', doc.read_text()):
            if not link.startswith("https://") and not link.startswith("http://"):
                path = (doc.parent / link).resolve()
                if not path.is_relative_to(root.resolve()) or not path.exists():
                    raise SystemExit("Broken local reference: " + name + " -> " + link)
    print("License documents and package declarations verified")


def source_archive(src, dest):
    # Include only the preflighted snapshot. Strip host identities and timestamps.
    path = dest / "open-rgs-source.tar.gz"
    with path.open("xb") as raw, gzip.GzipFile(filename="", mode="wb", fileobj=raw, mtime=0) as gz:
        with tarfile.open(fileobj=gz, mode="w") as archive:
            for file in sorted(src.rglob("*")):
                if not file.is_file():
                    continue
                name = file.relative_to(src).as_posix()
                entry = tarfile.TarInfo("open-rgs/" + name)
                entry.size = file.stat().st_size
                entry.mode = 0o755 if file.stat().st_mode & 0o111 else 0o644
                with file.open("rb") as data:
                    archive.addfile(entry, data)
    with tarfile.open(path) as archive:
        for entry in archive:
            original = src / entry.name.removeprefix("open-rgs/")
            if archive.extractfile(entry).read() != original.read_bytes():
                raise SystemExit("Source archive mismatch: " + entry.name)


def stage(target):
    names = subprocess.check_output(
        ["git", "ls-files", "--cached", "--others", "--exclude-standard", "-z"], cwd=ROOT)
    for raw in names.split(b"\0"):
        if not raw:
            continue
        name = raw.decode()
        if Path(name).name == "AGENTS.md":
            continue
        src = ROOT / name
        if not src.is_file() or src.is_symlink() or not src.resolve().is_relative_to(ROOT):
            raise SystemExit("Unexpected path in source tree")
        if name not in EXACT and (src.suffix not in ALLOWED or src.name.startswith(".env")):
            raise SystemExit("Unreviewed file type in source tree")
        if PRIVATE.search(src.read_bytes()):
            raise SystemExit("Possible private data detected in " + name)
        dest = target / name
        dest.parent.mkdir(parents=True, exist_ok=True)
        shutil.copy(src, dest)


def inventory(src, dest):
    legal = dest / "legal"
    for name in LEGAL:
        if (legal / name).read_bytes() != (src / name).read_bytes():
            raise SystemExit("Distribution notice mismatch: " + name)
    for name in ("go-notices.txt", "npm-notices.txt", "client-notices.txt"):
        if not (legal / name).stat().st_size:
            raise SystemExit("Missing notices: " + name)
    if (dest / "admin/legal/client-notices.txt").read_bytes() != (legal / "client-notices.txt").read_bytes():
        raise SystemExit("Missing client notices in admin bundle")
    installed = json.loads((legal / "npm-inventory.json").read_text())
    missing = [x["path"] for x in installed if not x["files"]]
    client = [x for x in installed if x["inClient"]]
    if not client or any(not x["files"] for x in client):
        raise SystemExit("Incomplete client license review")
    (legal / "review.json").write_text(json.dumps({"npmWithoutStandaloneNotice": missing}, indent=2) + "\n")
    print(f"Client notices: {len(client)}. Installed packages to review: {len(missing)}")
    go_text = (legal / "go-notices.txt").read_text()
    items = set()
    declarations = {}
    for line in (dest / "buildinfo.txt").read_text().splitlines():
        fields = line.split()
        if fields and fields[0] == "dep":
            if f"=== {fields[1]}@{fields[2]}/LICENSE ===" not in go_text:
                raise SystemExit("Review linked Go module notices: " + fields[1])
            items.add(("go", fields[1], fields[2]))
    if not items:
        raise SystemExit("Missing linked module metadata")
    lock = json.loads((src / "apps/admin/package-lock.json").read_text())
    for path, data in lock["packages"].items():
        if path:
            key = ("npm", path.split("node_modules/")[-1], data["version"])
            items.add(key)
            if data.get("license"):
                declarations[key] = [{"expression": data["license"]}]
    bom = {"bomFormat": "CycloneDX", "specVersion": "1.5", "version": 1,
           "metadata": {"component": {"type": "application", "name": "Open RGS",
                                      "licenses": [{"license": {"id": SPDX}}]}},
           "components": [{"type": "library", "name": name, "version": version,
                           "bom-ref": f"{kind}:{name}@{version}",
                           **({"licenses": declarations[kind, name, version]}
                              if (kind, name, version) in declarations else {})}
                          for kind, name, version in sorted(items)]}
    (dest / "sbom.json").write_text(json.dumps(bom, indent=2) + "\n")
    files = sorted(x for x in dest.rglob("*") if x.is_file())
    with (dest / "SHA256SUMS").open("x") as f:
        for x in files:
            f.write(hashlib.sha256(x.read_bytes()).hexdigest() + "  " + str(x.relative_to(dest)) + "\n")
    for line in (dest / "SHA256SUMS").read_text().splitlines():
        digest, name = line.split("  ", 1)
        if digest != hashlib.sha256((dest / name).read_bytes()).hexdigest():
            raise SystemExit("Checksum mismatch")
    print(f"Verified {len(files)} files, {len(items)} dependencies")


def main():
    args = argparse.ArgumentParser()
    args.add_argument("--license-check", action="store_true")
    if args.parse_args().license_check:
        license_check(ROOT)
        return
    OUTPUT.mkdir(exist_ok=True)
    with tempfile.TemporaryDirectory(dir=OUTPUT) as work:
        src = Path(work)
        stage(src)
        license_check(src)
        dest = Path(tempfile.mkdtemp(prefix="build-", dir=OUTPUT))
        source_archive(src, dest)

        def run(*args):
            subprocess.run(args, cwd=src, check=True)

        try:
            run("make", "check", "contracts", "test-db", "test-wallet", "e2e", "test-recovery",
                "admin-check", "test-onboarding", "test-restore", "load-smoke")
        except subprocess.CalledProcessError:
            # The test checkout is disposable. Retain only synthetic measurements.
            for report in (src / "coverage-load").glob("run.*"):
                if report.is_file() and not report.is_symlink() and report.stat().st_size:
                    shutil.copyfile(report, dest / ("failed-" + report.name + ".json"))
                    print("Failed smoke diagnostics:", dest.relative_to(ROOT))
            raise
        project = "open-rgs-release-" + secrets.token_hex(10)
        compose = ["docker", "compose", "-p", project, "-f", "deploy/compose.yaml"]
        try:
            run("make", "COMPOSE=" + " ".join(compose), "RGS_PORT=0", "build", "up", "smoke")
        finally:
            run(*compose, "down", "--volumes", "--rmi", "local")
        run("docker", "build", "-f", "deploy/Dockerfile", "--target", "artifacts",
            "--output", "type=local,dest=" + str(dest), ".")
        inventory(src, dest)
        print("Local verification bundle:", dest.relative_to(ROOT))


if __name__ == "__main__":
    main()
