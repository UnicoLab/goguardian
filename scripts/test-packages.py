"""Install the matching release archive, wheel and npm package on the host."""
import json
import os
import platform
import re
import shutil
import stat
import subprocess
import sys
import tarfile
import tempfile
import zipfile
from pathlib import Path

root = Path(__file__).resolve().parents[1]
dist = root / "dist"
version = json.loads((root / "packaging/npm/package.json").read_text())["version"]
os_name = {"Darwin": "darwin", "Linux": "linux", "Windows": "windows"}[platform.system()]
arch = {"aarch64": "arm64", "arm64": "arm64", "x86_64": "amd64", "amd64": "amd64"}[platform.machine().lower()]
windows = os_name == "windows"
exe = ".exe" if windows else ""

if os_name == "darwin":
    for cpu, go_arch in (("arm64", "arm64"), ("x86_64", "amd64")):
        binary = dist / f"guardgo-darwin-{go_arch}"
        commands = subprocess.check_output(["otool", "-l", binary], text=True)
        minimum = re.search(r"^\s*minos (\d+)\.(\d+)", commands, re.MULTILINE)
        assert minimum, f"Missing minimum macOS version in {binary}"
        mac_tag = "_".join(minimum.groups())
        wheel = f"goguardian-{version.replace('-rc.', 'rc')}-py3-none-macosx_{mac_tag}_{cpu}.whl"
        assert (dist / wheel).is_file(), f"Expected a wheel matching the binary: {wheel}"

def check(*args):
    actual = subprocess.check_output(args, text=True).strip()
    if actual != version:
        raise ValueError(f"{args[0]} returned {actual!r}, expected {version}")

with tempfile.TemporaryDirectory() as work:
    tmp = Path(work)
    name = "guardgo" + exe
    native = tmp / name
    asset = dist / (f"guardgo-{os_name}-{arch}" + (".zip" if windows else ".tar.gz"))
    if windows:
        with zipfile.ZipFile(asset) as f:
            native.write_bytes(f.read(name))
            assert f.read("LICENSE") == (root / "LICENSE").read_bytes()
    else:
        with tarfile.open(asset) as f:
            native.write_bytes(f.extractfile(name).read())
            assert f.extractfile("LICENSE").read() == (root / "LICENSE").read_bytes()
        native.chmod(native.stat().st_mode | stat.S_IXUSR)
    check(native, "version")
    project = tmp / "bookshop"
    project.mkdir()
    subprocess.run([native, "setup", "--ci"], cwd=project, check=True, stdout=subprocess.DEVNULL)
    team = project / "team.yaml"
    team.write_text("version: 1\nproject: Bookshop\nrequired_paths: [README.md]\n")
    subprocess.run([native, "import", team], cwd=project, check=True, stdout=subprocess.DEVNULL)
    preview = [native, "report", "--draft"]
    assert subprocess.run(preview, cwd=project, stdout=subprocess.DEVNULL).returncode == 1
    (project / "README.md").write_text("# Bookshop\n")
    subprocess.run(preview, cwd=project, check=True, stdout=subprocess.DEVNULL)
    assert (project / ".guardgo/local/draft-report.html").is_file()
    subprocess.run([sys.executable, "-m", "venv", tmp / "env"], check=True)
    env_bin = tmp / "env" / ("Scripts" if windows else "bin")
    # Let pip's native wheel tags select the matching release file.
    subprocess.run([env_bin / ("python" + exe), "-m", "pip", "install", "--no-index",
                    "--no-deps", "--find-links", dist, f"goguardian=={version.replace('-rc.', 'rc')}"], check=True)
    for cmd in ["guardgo", "goguardian"]:
        check(env_bin / (cmd + exe), "version")
    npm = shutil.which("npm.cmd" if windows else "npm")
    subprocess.run([npm, "install", "--offline", "--ignore-scripts", "--no-audit", "--no-fund",
                    dist / f"unicolab-goguardian-{version}.tgz"], cwd=tmp, check=True)
    for cmd in ["guardgo", "goguardian"]:
        check(tmp / "node_modules" / ".bin" / (cmd + (".cmd" if windows else "")), "version")
    if os_name != "windows" and shutil.which("ruby"):
        subprocess.run(["ruby", "-c", dist / "guardgo.rb"], check=True)
print(f"Verified native, wheel and npm installations on {os_name}/{arch} for {version}")
