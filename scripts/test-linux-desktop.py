#!/usr/bin/env python3
"""Verify local desktop registration without modifying the user's desktop."""
import os
from pathlib import Path
import subprocess
import tempfile
import unittest

ROOT = Path(__file__).resolve().parents[1]


class DesktopEntry(unittest.TestCase):
    def test_install(self):
        with tempfile.TemporaryDirectory(prefix='daygo desktop ') as directory:
            root = Path(directory)
            binary = root / 'Daygo % test'
            binary.write_text('#!/bin/sh\nexit 0\n')
            binary.chmod(0o755)
            data = root / 'data'
            env = dict(os.environ, XDG_DATA_HOME=str(data))
            result = subprocess.run(['python3', str(ROOT / 'scripts/install-linux-desktop.py'),
                                     str(binary)], env=env, capture_output=True, text=True)
            self.assertEqual(result.returncode, 0, result.stderr)
            entry = data / 'applications/io.github.jwz-git.Daygo.desktop'
            content = entry.read_text()
            self.assertIn(f'Exec="{str(binary).replace("%", "%%")}"\n', content)
            self.assertIn('StartupWMClass=io.github.jwz-git.Daygo\n', content)
            self.assertIn(f'Icon={data}/icons/io.github.jwz-git.Daygo.png\n', content)
            self.assertEqual((data / 'icons/io.github.jwz-git.Daygo.png').read_bytes(),
                             (ROOT / 'build/appicon.png').read_bytes())


if __name__ == '__main__':
    unittest.main()
