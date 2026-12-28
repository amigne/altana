"""Writes the pages of the GitHub wiki from docs/users. It publishes nothing.

Usage: wiki.py OUTPUT_DIRECTORY
"""

import pathlib
import re
import shutil
import sys

source = pathlib.Path(__file__).resolve().parent.parent / "docs/users"
output = pathlib.Path(sys.argv[1])
output.mkdir(parents=True, exist_ok=True)
if [path for path in output.iterdir() if path.name != ".git"]:
    sys.exit(f"{output} is not empty")


def name(language, page):
    """A wiki has no directories: the language is part of the name."""
    return language if page == "README" else f"{language}-{page}"


for language in ("fr", "en"):
    for page in (source / language).glob("*.md"):
        content = re.sub(r"\]\(\.\./images/", "](images/", page.read_text())
        content = re.sub(
            r"\]\(([\w-]+)\.md(#[^)]*)?\)",
            lambda link, language=language: f"]({name(language, link[1])}{link[2] or ''})",
            content,
        )
        (output / f"{name(language, page.stem)}.md").write_text(content)
home = re.sub(r"\((fr|en)/README\.md\)", r"(\1)", (source / "README.md").read_text())
(output / "Home.md").write_text(home)
shutil.copytree(source / "images", output / "images")
