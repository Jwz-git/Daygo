#!/usr/bin/env python3
"""Exercise Debian packaging with an anonymous executable, not a desktop session."""
import os
from pathlib import Path
import shutil
import subprocess
import tempfile
import textwrap
import unittest

ROOT = Path(__file__).resolve().parents[1]


class LinuxPackage(unittest.TestCase):
    def test_tag_packaging_contract(self):
        workflow = (ROOT / '.github/workflows/publish-release.yml').read_text()
        prepare = workflow.split('  prepare:\n', 1)[1].split('\n  macos:', 1)[0]
        check = textwrap.dedent(prepare.split('        run: |\n', 1)[1])
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            scripts = root / 'scripts'
            scripts.mkdir()
            gh = root / 'gh'
            gh.write_text('#!/bin/sh\ncase "$*" in *isDraft*|*isPrerelease*) echo false ;; esac\n')
            gh.chmod(0o755)
            output = root / 'output'
            env = dict(os.environ, PATH=str(root) + os.pathsep + os.environ['PATH'],
                       GITHUB_OUTPUT=str(output), RELEASE_TAG='v1.2.3', REPOSITORY='example/fixture')
            for multiarch, linux_script, expected in (
                (False, None, ('arm64', 'false', '')),
                (False, 'linux-', ('arm64', 'false', 'linux')),
                (True, 'ubuntu-24.04-', ('universal', 'true', 'ubuntu-24.04')),
            ):
                with self.subTest(multiarch=multiarch, linux_script=linux_script):
                    (scripts / 'generate-appcast.py').write_text('--windows-arm64' if multiarch else '--windows')
                    if linux_script is not None:
                        (scripts / 'package-linux.sh').write_text(linux_script)
                    output.write_text('')
                    subprocess.run(['bash', '-c', check], cwd=root, env=env, check=True)
                    values = dict(line.split('=', 1) for line in output.read_text().splitlines())
                    self.assertEqual(tuple(values[key] for key in ('mac_arch', 'windows_arm64', 'linux_platform')), expected)

    def test_release_asset_recovery(self):
        workflow = (ROOT / '.github/workflows/publish-release.yml').read_text()
        linux = workflow.split('  linux:\n', 1)[1]
        check = textwrap.dedent(linux.split('        run: |\n', 1)[1].split('\n      - ', 1)[0])
        asset = 'Daygo-1.2.3-ubuntu-24.04-amd64.deb'
        cases = [('', True), (asset, False), (asset + '.sha256', True),
                 (asset + '\n' + asset + '.sha256', False)]
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            gh = root / 'gh'
            gh.write_text('#!/bin/sh\nprintf "%s\\n" "$TEST_ASSETS"\nexit "${TEST_EXIT:-0}"\n')
            gh.chmod(0o755)
            output = root / 'output'
            env = dict(os.environ, PATH=str(root) + os.pathsep + os.environ['PATH'],
                       GITHUB_OUTPUT=str(output), VERSION='1.2.3', ARCH='amd64',
                       RELEASE_TAG='v1.2.3', REPOSITORY='example/fixture', LINUX_PLATFORM='ubuntu-24.04')
            for assets, build in cases:
                with self.subTest(assets=assets):
                    output.write_text('')
                    subprocess.run(['bash', '-c', check], env=dict(env, TEST_ASSETS=assets), check=True)
                    self.assertEqual(output.read_text().strip(), 'build=' + str(build).lower())
            output.write_text('')
            failed = subprocess.run(['bash', '-c', check], env=dict(env, TEST_ASSETS='', TEST_EXIT='1'))
            self.assertNotEqual(failed.returncode, 0)
            self.assertEqual(output.read_text(), '')

    def test_release_uploads_deb_only(self):
        workflow = (ROOT / '.github/workflows/publish-release.yml').read_text()
        linux = workflow.split('  linux:\n', 1)[1].split('\n  appcast:', 1)[0]
        upload = textwrap.dedent(linux.rsplit('        run: |\n', 1)[1])
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            gh = root / 'gh'
            gh.write_text('#!/bin/sh\nprintf "%s\\n" "$@"\n')
            gh.chmod(0o755)
            env = dict(os.environ, PATH=str(root) + os.pathsep + os.environ['PATH'],
                       VERSION='1.2.3', ARCH='arm64', RELEASE_TAG='v1.2.3', LINUX_PLATFORM='ubuntu-24.04')
            args = subprocess.check_output(['bash', '-c', upload], env=env, text=True)
            self.assertEqual(args.splitlines(), ['release', 'upload', 'v1.2.3',
                                                 'dist/Daygo-1.2.3-ubuntu-24.04-arm64.deb', '--clobber'])

    def test_package_and_invalid_version(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            (root / 'scripts').mkdir()
            (root / 'build').mkdir()
            shutil.copy(ROOT / 'scripts/package-linux.sh', root / 'scripts')
            shutil.copy(ROOT / 'build/appicon.png', root / 'build')
            shutil.copy(ROOT / 'LICENSE', root)
            builder = root / 'scripts/build-linux.sh'
            builder.write_text('''#!/bin/bash
set -eu
[[ "$DAYGO_VERSION" == 1.2.3 && "$DAYGO_DEV" == 0 ]]
mkdir -p build/bin
printf '#!/bin/sh\\nexit 0\\n' > build/bin/Daygo
chmod +x build/bin/Daygo
''')
            builder.chmod(0o755)
            env = dict(os.environ, DAYGO_DEV='1')
            script = root / 'scripts/package-linux.sh'
            invalid = subprocess.run(['bash', str(script), '1.2.3-bad'], env=env, capture_output=True)
            self.assertNotEqual(invalid.returncode, 0)
            self.assertFalse((root / 'build/bin').exists())
            subprocess.run(['bash', str(script), '1.2.3'], env=env, check=True, capture_output=True)
            arch = subprocess.check_output(['dpkg', '--print-architecture'], text=True).strip()
            package = root / f'dist/Daygo-1.2.3-ubuntu-24.04-{arch}.deb'
            self.assertEqual(list(package.parent.iterdir()), [package])
            for field, expected in [('Package', 'daygo'), ('Version', '1.2.3'), ('Architecture', arch)]:
                self.assertEqual(subprocess.check_output(['dpkg-deb', '-f', str(package), field], text=True).strip(), expected)
            dependencies = subprocess.check_output(['dpkg-deb', '-f', str(package), 'Depends'], text=True)
            self.assertIn('ffmpeg', [value.strip() for value in dependencies.strip().split(',')])
            target = root / 'extracted'
            subprocess.run(['dpkg-deb', '-x', str(package), str(target)], check=True)
            self.assertTrue(os.access(target / 'usr/bin/daygo', os.X_OK))
            desktop = target / 'usr/share/applications/io.github.jwz-git.Daygo.desktop'
            self.assertIn('Exec=daygo\n', desktop.read_text())
            subprocess.run(['desktop-file-validate', str(desktop)], check=True)
            self.assertTrue((target / 'usr/share/pixmaps/io.github.jwz-git.Daygo.png').is_file())
            self.assertFalse((target / 'home').exists())
            self.assertEqual((target / 'usr/share/doc/daygo/copyright').read_bytes(),
                             (ROOT / 'LICENSE').read_bytes())


if __name__ == '__main__':
    unittest.main()
