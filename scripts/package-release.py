#!/usr/bin/env python3
"""Build wheels, an npm bundle, native archives and a Homebrew formula."""

import argparse
import base64
import csv
import hashlib
import io
import json
import shutil
import subprocess
import tarfile
import tempfile
import zipfile
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
TARGETS = {
    "darwin-amd64": ("macosx_13_0_x86_64",),
    "darwin-arm64": ("macosx_13_0_arm64",),
    "linux-amd64": ("manylinux_2_17_x86_64", "musllinux_1_2_x86_64"),
    "linux-arm64": ("manylinux_2_17_aarch64", "musllinux_1_2_aarch64"),
    "windows-amd64": ("win_amd64",),
}


def sha256(path: Path) -> str:
    """Hash a release artifact."""
    return hashlib.sha256(path.read_bytes()).hexdigest()


class ReleasePackager:
    """Package prebuilt static Go executables without downloading dependencies."""

    def __init__(self, dist: Path, version: str, asset_base: str) -> None:
        self.dist = dist
        self.version = version
        self.python_version = version.replace("-rc.", "rc")
        self.asset_base = asset_base.rstrip("/")
        self.assets: list[Path] = []

    def binaries(self) -> dict[str, Path]:
        """Return the expected binary paths; fail if any are absent."""
        result = {
            target: self.dist / f"guardgo-{target}{'.exe' if target.startswith('windows') else ''}"
            for target in TARGETS
        }
        for binary in result.values():
            if not binary.is_file():
                raise FileNotFoundError(binary)
        return result

    def wheel(self, target: str, binary: Path) -> Path:
        """Create a platform-specific wheel with standard metadata and RECORD."""
        version = self.python_version
        platforms = TARGETS[target]
        tag = "py3-none-" + ".".join(platforms)
        wheel_tags = "".join(f"Tag: py3-none-{platform}\n" for platform in platforms)
        metadata = f"goguardian-{version}.dist-info"
        filename = self.dist / f"goguardian-{version}-{tag}.whl"
        binary_name = "guardgo.exe" if target.startswith("windows") else "guardgo"
        files = {
            f"{metadata}/licenses/LICENSE": (ROOT / "LICENSE").read_bytes(),
            f"{metadata}/licenses/THIRD_PARTY_NOTICES.txt": (ROOT / "packaging/THIRD_PARTY_NOTICES.txt").read_bytes(),
            "goguardian/__init__.py": (ROOT / "packaging/python/goguardian/__init__.py").read_bytes(),
            f"goguardian/{binary_name}": binary.read_bytes(),
            f"{metadata}/METADATA": (
                f"Metadata-Version: 2.4\nName: goguardian\nVersion: {version}\n"
                "Summary: Check project structure and team rules from the terminal or browser\n"
                "Author: UnicoLab\nRequires-Python: >=3.11\n"
                "License-Expression: MIT\nLicense-File: LICENSE\nLicense-File: THIRD_PARTY_NOTICES.txt\n"
                "Project-URL: Documentation, https://unicolab.github.io/goguardian/latest/docs/\n"
                "Project-URL: Source, https://github.com/UnicoLab/goguardian\n"
                "Project-URL: Issues, https://github.com/UnicoLab/goguardian/issues\n"
                "Description-Content-Type: text/markdown\n\n"
                + (ROOT / "packaging/python/README.md").read_text(encoding="utf-8")
            ).encode(),
            f"{metadata}/WHEEL": (
                f"Wheel-Version: 1.0\nGenerator: goguardian-packager\nRoot-Is-Purelib: false\n{wheel_tags}"
            ).encode(),
            f"{metadata}/entry_points.txt": b"[console_scripts]\nguardgo = goguardian:main\ngoguardian = goguardian:main\n",
        }
        record = io.StringIO(newline="")
        writer = csv.writer(record, lineterminator="\n")
        with zipfile.ZipFile(filename, "w", zipfile.ZIP_DEFLATED, compresslevel=6) as archive:
            for name, data in files.items():
                info = zipfile.ZipInfo(name, (2026, 1, 1, 0, 0, 0))
                info.create_system = 3
                info.external_attr = (0o100755 if name == f"goguardian/{binary_name}" else 0o100644) << 16
                info.compress_type = zipfile.ZIP_DEFLATED
                archive.writestr(info, data)
                hash_value = base64.urlsafe_b64encode(hashlib.sha256(data).digest()).rstrip(b"=").decode()
                writer.writerow((name, f"sha256={hash_value}", len(data)))
            writer.writerow((f"{metadata}/RECORD", "", ""))
            archive.writestr(f"{metadata}/RECORD", record.getvalue())
        return filename

    def native_archive(self, target: str, binary: Path) -> Path:
        """Create a portable archive for binary installation and Homebrew."""
        name = "guardgo.exe" if target.startswith("windows") else "guardgo"
        if target.startswith("windows"):
            out = self.dist / f"guardgo-{target}.zip"
            with zipfile.ZipFile(out, "w", zipfile.ZIP_DEFLATED) as archive:
                archive.write(binary, name)
                archive.write(ROOT / "LICENSE", "LICENSE")
                archive.write(ROOT / "packaging/THIRD_PARTY_NOTICES.txt", "THIRD_PARTY_NOTICES.txt")
        else:
            out = self.dist / f"guardgo-{target}.tar.gz"
            with tarfile.open(out, "w:gz") as archive:
                archive.add(binary, arcname=name)
                archive.add(ROOT / "LICENSE", arcname="LICENSE")
                archive.add(ROOT / "packaging/THIRD_PARTY_NOTICES.txt", arcname="THIRD_PARTY_NOTICES.txt")
        return out

    def npm(self, binaries: dict[str, Path]) -> Path:
        """Package all supported binaries without install scripts or network calls."""
        with tempfile.TemporaryDirectory(prefix="goguardian-npm-") as temp:
            stage = Path(temp)
            package = json.loads((ROOT / "packaging/npm/package.json").read_text())
            package["version"] = self.version
            (stage / "package.json").write_text(json.dumps(package, indent=2) + "\n")
            shutil.copy2(ROOT / "packaging/npm/cli.cjs", stage / "cli.cjs")
            (stage / "cli.cjs").chmod(0o755)
            shutil.copy2(ROOT / "README.md", stage / "README.md")
            shutil.copy2(ROOT / "LICENSE", stage / "LICENSE")
            shutil.copy2(ROOT / "packaging/THIRD_PARTY_NOTICES.txt", stage / "THIRD_PARTY_NOTICES.txt")
            (stage / "bin").mkdir()
            for binary in binaries.values():
                target = stage / "bin" / binary.name
                shutil.copy2(binary, target)
                target.chmod(0o755)
            result = subprocess.run(
                ["npm", "pack", "--ignore-scripts", "--offline", "--json", "--pack-destination", str(self.dist)],
                cwd=stage,
                capture_output=True,
                text=True,
                check=True,
            )
            return self.dist / json.loads(result.stdout)[0]["filename"]

    def formula(self, archives: dict[str, Path]) -> Path:
        """Generate a checksum-pinned formula (private assets need authentication)."""
        lines = [
            "class Guardgo < Formula",
            '  desc "Universal engineering governance for human and AI developers"',
            '  homepage "https://github.com/UnicoLab/goguardian"',
            '  license "MIT"',
            f'  version "{self.version}"',
        ]
        for system in ("macos", "linux"):
            lines.append(f"  on_{system} do")
            for arch, suffix in (("arm", "arm64"), ("intel", "amd64")):
                target = f"{'darwin' if system == 'macos' else 'linux'}-{suffix}"
                asset = archives[target]
                lines += [
                    f"    on_{arch} do",
                    f'      url "{self.asset_base}/{asset.name}"',
                    f'      sha256 "{sha256(asset)}"',
                    "    end",
                ]
            lines.append("  end")
        lines += [
            "  def install",
            '    bin.install "guardgo"',
            '    doc.install "LICENSE", "THIRD_PARTY_NOTICES.txt"',
            "  end",
            "  test do",
            f'    assert_match "{self.version}", shell_output("#{{bin}}/guardgo version")',
            "  end",
            "end",
        ]
        out = self.dist / "guardgo.rb"
        out.write_text("\n".join(lines) + "\n")
        return out

    def run(self) -> None:
        """Generate packages and a manifest of exactly the release assets."""
        binaries = self.binaries()
        archives = {target: self.native_archive(target, binary) for target, binary in binaries.items()}
        notices = self.dist / "THIRD_PARTY_NOTICES.txt"
        shutil.copy2(ROOT / "packaging/THIRD_PARTY_NOTICES.txt", notices)
        license_file = self.dist / "LICENSE"
        shutil.copy2(ROOT / "LICENSE", license_file)
        self.assets = [*binaries.values(), *archives.values(), license_file, notices]
        self.assets.extend(self.wheel(target, binary) for target, binary in binaries.items())
        self.assets.extend([self.npm(binaries), self.formula(archives)])
        manifest = self.dist / "SHA256SUMS"
        manifest.write_text("".join(f"{sha256(p)}  {p.name}\n" for p in sorted(self.assets)))
        print(f"Built {len(self.assets)} release assets; {manifest}")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--dist", type=Path, default=ROOT / "dist")
    parser.add_argument("--version", default=json.loads((ROOT / "packaging/npm/package.json").read_text())["version"])
    parser.add_argument("--asset-base")
    args = parser.parse_args()
    asset_base = args.asset_base or f"https://github.com/UnicoLab/goguardian/releases/download/v{args.version}"
    ReleasePackager(args.dist.resolve(), args.version, asset_base).run()
