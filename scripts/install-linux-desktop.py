#!/usr/bin/env python3
"""Register a built local Daygo executable with the current Linux desktop."""
import os
from pathlib import Path
import shutil
import subprocess
import sys

ROOT = Path(__file__).resolve().parents[1]
APP_ID = 'io.github.jwz-git.Daygo'


def main():
    binary = Path(sys.argv[1] if len(sys.argv) > 1 else ROOT / 'build/bin/Daygo').resolve()
    if not binary.is_file() or not os.access(binary, os.X_OK):
        raise SystemExit(f'Build the desktop executable first: {binary}')
    data = Path(os.environ.get('XDG_DATA_HOME') or Path.home() / '.local/share')
    if not data.is_absolute():
        raise SystemExit('XDG_DATA_HOME must be absolute')
    # Exec uses desktop-entry escaping, not shell quoting. The general string
    # unescape runs before Exec quoting; percent signs are field-code escapes.
    executable = str(binary).replace('%', '%%')
    for char in ('\\', '"', '`', '$'):
        executable = executable.replace(char, '\\' + char)
    executable = executable.replace('\\', '\\\\').replace('\n', '\\n').replace('\r', '\\r')
    applications = data / 'applications'
    icon = data / f'icons/{APP_ID}.png'
    applications.mkdir(parents=True, exist_ok=True)
    icon.parent.mkdir(parents=True, exist_ok=True)
    shutil.copyfile(ROOT / 'build/appicon.png', icon)
    icon_value = str(icon).replace('\\', '\\\\').replace('\n', '\\n').replace('\r', '\\r')
    entry = applications / f'{APP_ID}.desktop'
    entry.write_text('[Desktop Entry]\nType=Application\nName=Daygo\n'
                     f'Exec="{executable}"\nIcon={icon_value}\n'
                     f'StartupWMClass={APP_ID}\nTerminal=false\nCategories=Utility;\n', encoding='utf-8')
    for command in (['update-desktop-database', str(applications)],):
        if shutil.which(command[0]):
            subprocess.run(command, check=True)
    print(f'Registered {entry} → {binary}')


if __name__ == '__main__':
    main()
