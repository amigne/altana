"""Checks the links of the Markdown files, and that the user documentation is the same in both languages.

Usage: documentation.py DIRECTORY
"""

import pathlib
import re
import sys

root = pathlib.Path(sys.argv[1]).resolve()
problems = []


def text(path):
    """The file without its blocks of code."""
    return re.sub(r"^```.*?^```$", "", path.read_text(), flags=re.MULTILINE | re.DOTALL)


def anchors(path):
    """The anchors that GitHub gives to the headings."""
    titles = re.findall(r"^#+ (.*)", text(path), re.MULTILINE)
    return {re.sub(r"[^\w -]", "", title.lower()).replace(" ", "-") for title in titles}


def check_links(path):
    for link in re.findall(r"\]\(([^)\s]+)\)", text(path)):
        if re.match(r"[a-z]+:", link):
            continue
        file, _, anchor = link.partition("#")
        target = (path.parent / file).resolve() if file else path
        if not target.exists():
            problems.append(f"{path.relative_to(root)}: {link} does not exist")
        elif anchor and anchor not in anchors(target):
            problems.append(f"{path.relative_to(root)}: {link} has no such heading")


def shape(path):
    """What two translations have in common: headings, items, rows, pictures, code and settings."""
    content = path.read_text()
    lines = re.findall(r"^(#+ |\s*- |\s*\d+\. |\||```)", content, re.MULTILINE)
    return lines, len(re.findall(r"!\[", content)), sorted(re.findall(r"`[A-Z][A-Z_]{3,}`", content))


ignored = {"node_modules", ".venv", "test-results", ".git"}
for markdown in root.rglob("*.md"):
    if not ignored & set(markdown.relative_to(root).parts):
        check_links(markdown)

french, english = root / "docs/users/fr", root / "docs/users/en"
pages = {page.name for language in (french, english) for page in language.glob("*.md")}
for name in sorted(pages):
    if not (french / name).exists() or not (english / name).exists():
        problems.append(f"docs/users: {name} exists in one language only")
    elif shape(french / name) != shape(english / name):
        problems.append(f"docs/users: {name} is not the same in both languages")
if not pages:
    problems.append("docs/users has no page")

print("\n".join(problems) or f"{len(pages)} pages in two languages")
sys.exit(bool(problems))
