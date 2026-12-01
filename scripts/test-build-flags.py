#!/usr/bin/env python3
"""Check production/dev linker arguments without compiling or packaging an app."""
import json
import os
from pathlib import Path
import shutil
import subprocess
import tempfile
import unittest

ROOT = Path(__file__).resolve().parents[1]
VERSION_SYMBOL = "github.com/Jwz-git/Daygo/internal/app.appVersion"


class BuildFlags(unittest.TestCase):
    def run_build(self, development, version=None, test_tools=None):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            (root / "scripts").mkdir()
            for name in ("build-desktop.sh", "bootstrap-frontend.sh"):
                shutil.copyfile(ROOT / "scripts" / name, root / "scripts" / name)
            tools = root / "tools"
            tools.mkdir()
            log = root / "args.json"
            go = tools / "go"
            go.write_text("#!/usr/bin/env python3\nimport json,os,sys\n"
                          "if sys.argv[1:] == ['env','GOOS']: print('linux')\n"
                          "elif sys.argv[1:] == ['env','GOARCH']: print('amd64')\n"
                          "else: open(os.environ['DAYGO_FLAGS_LOG'],'w').write(json.dumps(sys.argv[1:]))\n")
            go.chmod(0o755)
            pkg = tools / "pkg-config"
            pkg.write_text("#!/bin/sh\nexit 0\n")
            pkg.chmod(0o755)
            env = dict(os.environ, PATH=str(tools) + os.pathsep + os.environ["PATH"],
                       DAYGO_SKIP_FRONTEND="1", DAYGO_DEV="1" if development else "0",
                       DAYGO_FLAGS_LOG=str(log))
            env.pop("DAYGO_LINUX_WEBKIT_TAG", None)
            env.pop("DAYGO_VERSION", None)
            env.pop("VITE_DAYGO_TEST_TOOLS", None)
            if version is not None:
                env["DAYGO_VERSION"] = version
            if test_tools is not None:
                env["VITE_DAYGO_TEST_TOOLS"] = test_tools
            result = subprocess.run(["bash", str(root / "scripts/build-desktop.sh")],
                                    env=env, capture_output=True, text=True, timeout=15)
            args = json.loads(log.read_text()) if log.exists() else None
            return result, args

    def linker_flags(self, args):
        return args[args.index("-ldflags") + 1].split() if "-ldflags" in args else []

    def test_shell_linker_flags(self):
        for development in (False, True):
            with self.subTest(development=development):
                result, args = self.run_build(development)
                self.assertEqual(result.returncode, 0, result.stdout + result.stderr)
                tags = args[args.index("-tags") + 1].split(",")
                self.assertEqual("production" in tags, not development)
                if development:
                    self.assertNotIn("-ldflags", args)
                else:
                    flags = self.linker_flags(args)
                    self.assertIn("-s", flags)
                    self.assertIn("-w", flags)
                    self.assertNotIn("-X", flags)

    def test_version_is_stamped_into_capabilities_symbol(self):
        for development in (False, True):
            with self.subTest(development=development):
                result, args = self.run_build(development, version="1.2.3")
                self.assertEqual(result.returncode, 0, result.stdout + result.stderr)
                flags = self.linker_flags(args)
                stamp = flags.index("-X")
                self.assertEqual(flags[stamp + 1], VERSION_SYMBOL + "=1.2.3")
                self.assertEqual("-s" in flags and "-w" in flags, not development)

    def test_test_tools_opt_in_keeps_go_test_bindings(self):
        # The frontend keeps the test page for VITE_DAYGO_TEST_TOOLS=1; the Go
        # bindings it calls are compiled out of production builds unless the
        # daygo_test_tools tag is present too.
        for value, expected in ((None, False), ("0", False), ("1", True)):
            with self.subTest(value=value):
                result, args = self.run_build(False, test_tools=value)
                self.assertEqual(result.returncode, 0, result.stdout + result.stderr)
                tags = args[args.index("-tags") + 1].split(",")
                self.assertIn("production", tags)
                self.assertEqual("daygo_test_tools" in tags, expected)

    def test_malformed_version_stops_before_compiling(self):
        for version in ("1.2 3", "1.2.3 -X other=1", "$(id)", ""):
            with self.subTest(version=version):
                result, args = self.run_build(False, version=version)
                if version == "":
                    # Empty means "not set": the placeholder stays, nothing is stamped.
                    self.assertEqual(result.returncode, 0, result.stdout + result.stderr)
                    self.assertNotIn("-X", self.linker_flags(args))
                    continue
                self.assertNotEqual(result.returncode, 0)
                self.assertIn("DAYGO_VERSION", result.stderr)
                self.assertIsNone(args)


if __name__ == "__main__":
    unittest.main()
