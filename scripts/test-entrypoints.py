#!/usr/bin/env python3
"""Run shell entrypoints in an anonymous checkout with tool doubles.

Never launch a GUI, stop a real process, install dependencies, or use user data.
Unlike bash -n, this exercises sourced helper names and argument forwarding.
"""
import os
from pathlib import Path
import shutil
import subprocess
import tempfile
import unittest

ROOT = Path(__file__).resolve().parents[1]


class ShellEntrypoints(unittest.TestCase):
    def check_entrypoint(self, name, gtk3=False, explicit=False):
        with tempfile.TemporaryDirectory(prefix="daygo-entrypoint-") as directory:
            root = Path(directory) / "anonymous checkout"
            scripts = root / "scripts"
            scripts.mkdir(parents=True)
            for source in (name, "bootstrap-frontend.sh"):
                shutil.copyfile(ROOT / "scripts" / source, scripts / source)
            frontend = root / "frontend" / "dist"
            frontend.mkdir(parents=True)
            (frontend / "index.html").write_text('<script src="assets/fixture.js"></script>')
            tools = root / "tools"
            tools.mkdir()
            log = root / "calls.log"
            env_log = root / "go-env.log"
            for tool in ("go", "npm", "pkill", "lsof", "sleep", "clang", "pkg-config"):
                stub = tools / tool
                stub.write_text('#!/bin/sh\nprintf "%s\\n" "' + tool + ' $*" >> "$DAYGO_ENTRY_LOG"\n')
                if tool == "pkg-config" and gtk3:
                    with stub.open("a") as stream:
                        stream.write('case "$*" in *gtk4*) exit 1 ;; esac\n')
                if tool == "go":
                    with stub.open("a") as stream:
                        stream.write('printf "%s\\n" "CGO=${CGO_ENABLED:-unset} $*" >> "$DAYGO_ENV_LOG"\n')
                stub.chmod(0o755)
            if name == "dev.sh":
                executable = root / "build/bin/Daygo.app/Contents/MacOS/Daygo"
                executable.parent.mkdir(parents=True)
                executable.touch()
                # Return a fixture PID only when lsof receives the checkout binary
                # as one path argument (the temporary checkout contains spaces).
                with (tools / "lsof").open("a") as stream:
                    stream.write('for path do :; done\n')
                    stream.write('[ "$path" = "$DAYGO_FIXTURE_EXECUTABLE" ] && echo 12345\n')
                bash_env = root / "bash-env"
                bash_env.write_text('kill() { echo "kill $*" >> "$DAYGO_ENTRY_LOG"; }\n')
            uname = tools / "uname"
            uname.write_text('#!/bin/sh\nprintf "Darwin\\n"\n')
            uname.chmod(0o755)
            env = dict(os.environ, PATH=str(tools) + os.pathsep + os.environ["PATH"],
                       DAYGO_ENTRY_LOG=str(log), DAYGO_ENV_LOG=str(env_log), CGO_ENABLED="1")
            if name == "dev.sh":
                env.update(BASH_ENV=str(bash_env), DAYGO_FIXTURE_EXECUTABLE=str(executable))
            env.pop("DAYGO_LINUX_WEBKIT_TAG", None)
            env.pop("DAYGO_WAILS_TAG", None)
            if explicit:
                env["DAYGO_LINUX_WEBKIT_TAG"] = "gtk3"
            result = subprocess.run(["bash", str(scripts / name), "-help"], cwd=root,
                                    env=env, text=True, capture_output=True, timeout=15)
            self.assertEqual(result.returncode, 0, result.stdout + result.stderr)
            calls = log.read_text().splitlines()
            if name == "dev.sh":
                self.assertFalse(any(line.startswith("pkill ") for line in calls), calls)
                lsof, = (line for line in calls if line.startswith("lsof "))
                self.assertIn(" -d txt ", lsof)
                self.assertIn(" -c /^Daygo$/ ", lsof)
                self.assertEqual([line for line in calls if line.startswith("kill ")], ["kill -TERM 12345"])
            cli = "go run " + ("-tags=gtk3 " if gtk3 or explicit else "") + "github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0"
            self.assertTrue(any(line.startswith(cli + " generate bindings ") for line in calls), calls)
            command = "build" if name == "build-linux.sh" else "dev"
            self.assertEqual(calls[-1], cli + " " + command + " -help")
            environments = env_log.read_text().splitlines()
            self.assertTrue(any(line.startswith("CGO=0 run ") and " generate bindings " in line
                                for line in environments), environments)
            self.assertTrue(environments[-1].startswith("CGO=1 run "), environments)

    def test_macos_dev(self):
        self.check_entrypoint("dev.sh")

    def test_linux_dev(self):
        self.check_entrypoint("dev-linux.sh")

    def test_linux_gtk3(self):
        for name in ("dev-linux.sh", "build-linux.sh"):
            for explicit in (False, True):
                with self.subTest(name=name, explicit=explicit):
                    self.check_entrypoint(name, gtk3=not explicit, explicit=explicit)

    def test_linux_build(self):
        self.check_entrypoint("build-linux.sh")


@unittest.skipUnless(shutil.which("git") and shutil.which("gofmt"), "git and gofmt are required")
class GofmtCheck(unittest.TestCase):
    """`gofmt -l` always exits 0; the gate has to turn its output into a failure.

    Covered: tracked and new files fail when unformatted, ignored scratch such
    as .tmp/ never counts, and a tracked file deleted from the work tree is not
    handed to gofmt.
    """

    UNFORMATTED = "package pkg\nfunc  Messy( ) {  }\n"

    def checkout(self, directory):
        root = Path(directory) / "anonymous checkout"
        (root / "scripts").mkdir(parents=True)
        shutil.copyfile(ROOT / "scripts" / "check-gofmt.sh", root / "scripts" / "check-gofmt.sh")
        (root / ".gitignore").write_text(".tmp/\n")
        package = root / "pkg"
        package.mkdir()
        (package / "clean.go").write_text("package pkg\n\nfunc Clean() {}\n")
        (package / "gone.go").write_text("package pkg\n\nfunc Gone() {}\n")
        (package / "messy.go").write_text(self.UNFORMATTED)
        scratch = root / ".tmp"
        scratch.mkdir()
        (scratch / "probe.go").write_text(self.UNFORMATTED.replace("pkg", "main"))
        subprocess.run(["git", "init", "-q"], cwd=root, check=True)
        subprocess.run(["git", "add", "."], cwd=root, check=True)
        (package / "gone.go").unlink()
        return root

    def run_check(self, root):
        return subprocess.run(["bash", str(root / "scripts" / "check-gofmt.sh")], cwd=root / "pkg",
                              text=True, capture_output=True, timeout=30)

    def test_rejects_tracked_and_new_files_but_not_ignored_scratch(self):
        with tempfile.TemporaryDirectory(prefix="daygo-gofmt-") as directory:
            root = self.checkout(directory)
            (root / "pkg" / "fresh.go").write_text(self.UNFORMATTED)

            result = self.run_check(root)

            self.assertEqual(result.returncode, 1, result.stdout + result.stderr)
            self.assertIn("pkg/messy.go", result.stderr)
            self.assertIn("pkg/fresh.go", result.stderr)
            self.assertNotIn(".tmp/probe.go", result.stdout + result.stderr)
            self.assertNotIn("gone.go", result.stdout + result.stderr)

    def test_passes_once_formatted(self):
        with tempfile.TemporaryDirectory(prefix="daygo-gofmt-") as directory:
            root = self.checkout(directory)
            subprocess.run(["gofmt", "-w", str(root / "pkg" / "messy.go")], check=True)

            result = self.run_check(root)

            self.assertEqual(result.returncode, 0, result.stdout + result.stderr)
            self.assertIn("gofmt: clean", result.stdout)


@unittest.skipUnless(shutil.which("git"), "git is required")
class CheckDocsScope(unittest.TestCase):
    """check-docs covers what Git tracks plus new non-ignored files.

    Ignored scratch such as .tmp/ is neither checked nor counted, so a local
    run reports the same file set as a clean CI checkout.
    """

    def checkout(self, directory):
        root = Path(directory) / "anonymous checkout"
        (root / "scripts").mkdir(parents=True)
        shutil.copyfile(ROOT / "scripts" / "check-docs.py", root / "scripts" / "check-docs.py")
        (root / ".gitignore").write_text(".tmp/\n")
        (root / "README.md").write_text("# Fixture\n\n[docs](docs/README.md)\n")
        (root / "AGENTS.md").write_text("# Agents\n")
        (root / "docs").mkdir()
        (root / "docs" / "README.md").write_text("# Docs\n\n[a](a.md#part)\n")
        (root / "docs" / "a.md").write_text("# A\n\n## Part\n")
        (root / ".tmp").mkdir()
        (root / ".tmp" / "scratch.md").write_text("# Scratch\n\n[gone](missing.md)\n")
        return root

    def run_check(self, root):
        return subprocess.run(["python3", str(root / "scripts" / "check-docs.py")], cwd=root,
                              text=True, capture_output=True, timeout=30)

    def test_ignored_scratch_is_not_checked_or_counted(self):
        with tempfile.TemporaryDirectory(prefix="daygo-docs-") as directory:
            root = self.checkout(directory)
            subprocess.run(["git", "init", "-q"], cwd=root, check=True)
            subprocess.run(["git", "add", "."], cwd=root, check=True)

            result = self.run_check(root)

            self.assertEqual(result.returncode, 0, result.stdout + result.stderr)
            self.assertIn("检查 4 个 markdown 文件，0 处问题", result.stdout)
            self.assertNotIn(".tmp", result.stdout + result.stderr)

    def test_new_unignored_file_is_still_checked(self):
        with tempfile.TemporaryDirectory(prefix="daygo-docs-") as directory:
            root = self.checkout(directory)
            subprocess.run(["git", "init", "-q"], cwd=root, check=True)
            subprocess.run(["git", "add", "."], cwd=root, check=True)
            (root / "docs" / "fresh.md").write_text("# Fresh\n")

            result = self.run_check(root)

            self.assertEqual(result.returncode, 1, result.stdout + result.stderr)
            self.assertIn("docs/fresh.md", result.stderr)


if __name__ == "__main__":
    unittest.main()
