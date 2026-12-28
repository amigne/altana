"""Checks that docs/acceptance.md gives an existing test for every scenario of the requirements.

Usage: acceptance.py DIRECTORY
"""

import pathlib
import re
import sys

root = pathlib.Path(sys.argv[1])
section = (root / "specs/requirements.md").read_text().split("\n## 13.")[-1].split("\n## ")[0]
scenarios = re.findall(r"^\| (\d+) \|", section, re.MULTILINE)
rows = dict(re.findall(r"^\| (\d+) \|(.*)", (root / "docs/acceptance.md").read_text(), re.MULTILINE))
problems = [] if scenarios else ["The requirements have no scenario"]
for number in scenarios:
    tests = re.findall(r"`([^`]+)`: \"([^\"]+)\"", rows.pop(number, ""))
    if not tests:
        problems.append(f"Scenario {number} has no test")
    for file, name in tests:
        path = root / file
        if not path.is_file() or name not in path.read_text():
            problems.append(f'{file} does not contain "{name}"')
problems += [f"Scenario {number} is not in the requirements" for number in rows]
print("\n".join(problems) or f"{len(scenarios)} scenarios have tests")
sys.exit(bool(problems))
