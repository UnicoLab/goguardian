"""GoGuardian binary distribution; no separate Python governance engine."""

import os
import subprocess
import sys
from pathlib import Path


def main() -> None:
    """Run the bundled platform-native executable and preserve its exit status.

    Example:
        ```python
        # Normally invoked as `guardgo check` after installing the wheel.
        from goguardian import main
        main()
        ```
    """
    binary = Path(__file__).parent / ("guardgo.exe" if os.name == "nt" else "guardgo")
    if not binary.is_file():
        raise SystemExit("GoGuardian executable missing from wheel")
    arguments = [str(binary), *sys.argv[1:]]
    if os.name != "nt":
        os.execv(binary, arguments)
    raise SystemExit(subprocess.run(arguments, check=False).returncode)
