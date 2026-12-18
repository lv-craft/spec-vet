#!/usr/bin/env python3
"""Confere links internos (relativos) nos Markdown do repositório.

Links externos (http/https/mailto) e âncoras puras são ignorados:
o CI valida o que o repo controla, sem depender de rede.
"""

import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
LINK = re.compile(r"\[[^\]]*\]\(([^)]+)\)")


def main() -> int:
    broken = []
    for md in sorted(ROOT.rglob("*.md")):
        if ".git" in md.parts:
            continue
        for target in LINK.findall(md.read_text(encoding="utf-8")):
            target = target.strip().split("#")[0]
            if not target or target.startswith(("http://", "https://", "mailto:")):
                continue
            if not (md.parent / target).exists():
                broken.append(f"{md.relative_to(ROOT)} -> {target}")
    if broken:
        print("Links internos quebrados:")
        print("\n".join(broken))
        return 1
    print("Links internos OK.")
    return 0


if __name__ == "__main__":
    sys.exit(main())
