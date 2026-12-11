"""Verify first paint, isolated home startup, and recovery in a real browser."""
import argparse
from contextlib import contextmanager
import os
from pathlib import Path
import shutil
import subprocess
import tempfile

from playwright.sync_api import expect, sync_playwright


@contextmanager
def studio(binary, cwd, env):
    proc = subprocess.Popen(
        [binary, "studio", "--serve"], cwd=cwd, env=env, text=True,
        stdout=subprocess.PIPE, stderr=subprocess.PIPE,
    )
    try:
        url = proc.stdout.readline().strip()
        assert url.startswith("http://127.0.0.1:")
        yield url
    finally:
        proc.terminate()
        proc.wait(timeout=10)


def check(binary, page, base):
    home, scratch = base / "home", base / "tmp"
    home.mkdir()
    scratch.mkdir()
    env = dict(os.environ, HOME=str(home), USERPROFILE=str(home), TMPDIR=str(scratch))
    subprocess.run(["git", "init", "-q", home], check=True, env=env)
    (home / ".guardgo.json").write_text("Private home policy. Never load this.")
    project = home / "my-project"
    project.mkdir()
    before = set(home.iterdir())
    with studio(binary, home, env) as url:
        page.goto(url)
        expect(page.locator(".banner")).to_contain_text("temporary playground")
        page.locator("#test-now").click()
        expect(page.locator("#scan-findings")).to_contain_text("CONTRIBUTING.md")
        sample, = scratch.glob("goguardian-playground-*")
        (sample / "CONTRIBUTING.md").write_text("# Contributing\n")
        page.locator("#test-now").click()
        expect(page.locator("#scan-findings")).not_to_contain_text("CONTRIBUTING.md")
    assert not sample.exists() and set(home.iterdir()) == before

    # Hold Git discovery until the browser has actually displayed the loading
    # screen. The project is inside the fake home Git repository.
    shim = base / "bin"
    shim.mkdir()
    ready = base / "continue"
    env.update(GUARDGO_TEST_READY=str(ready), GUARDGO_TEST_GIT=shutil.which("git"),
               PATH=str(shim) + os.pathsep + env["PATH"])
    git = shim / "git"
    git.write_text('#!/bin/sh\nwhile [ ! -f "$GUARDGO_TEST_READY" ]; do sleep 0.05; done\nexec "$GUARDGO_TEST_GIT" "$@"\n')
    git.chmod(0o700)
    policy = project / ".guardgo.json"
    policy.write_text("invalid json")
    with studio(binary, project, env) as url:
        try:
            page.goto(url, wait_until="commit", timeout=10000)
            expect(page.get_by_role("heading", name="Opening Policy Studio")).to_be_visible()
        finally:
            ready.touch()
        expect(page.get_by_role("heading", name="Studio couldn’t open this project")).to_be_visible()
        expect(page.locator("#studio-opening")).to_be_hidden()
        policy.write_text('{"version":1,"project":"Recovered project"}')
        page.get_by_role("link", name="Try again").click()
        expect(page.locator("#project")).to_have_text("Recovered project")
        expect(page.get_by_role("heading", name="Your project at a glance")).to_be_visible()
        expect(page.locator("#studio-opening")).to_be_hidden()
        if os.name == "posix" and os.geteuid() != 0:
            restricted = project / "unreadable"
            restricted.mkdir(mode=0o700)
            restricted.chmod(0)
            try:
                page.reload()
                expect(page.get_by_role("heading", name="Studio needs access to this project")).to_be_visible()
            finally:
                restricted.chmod(0o700)
            page.get_by_role("link", name="Try again").click()
            expect(page.locator("#home-guide")).to_be_visible()


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--binary", type=Path, default=Path(__file__).resolve().parents[1] / "bin/guardgo")
    args = parser.parse_args()
    with tempfile.TemporaryDirectory() as work, sync_playwright() as pw:
        browser = pw.chromium.launch()
        check(args.binary.resolve(), browser.new_page(), Path(work))
        browser.close()
    print("PASS · first paint before Git, isolated playground, test and fix, cleanup, scope and recovery")
