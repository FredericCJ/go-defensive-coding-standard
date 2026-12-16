# SPDX-FileCopyrightText: 2026 FredericCJ
# SPDX-License-Identifier: MPL-2.0
"""B32. Frozen service inventory examples, independent of the project conformity gate."""
from copy import deepcopy
from datetime import date
import hashlib
import unittest

RELEASE = hashlib.sha256(b"service image").hexdigest()
DEPLOYED = {"go.service": ("1.2.0", RELEASE),
            "native.codec": ("2.4.0", hashlib.sha256(b"installed by operator").hexdigest())}
TODAY = date(2026, 12, 16)


def findings(subject, records):
    result = set()
    if subject != RELEASE:
        result.add("release")
    if set(records) != set(DEPLOYED):
        result.add("population")
    for name in records.keys() & DEPLOYED.keys():
        row = records[name]
        if (row["version"], row["digest"]) != DEPLOYED[name]:
            result.add("component")
        if row["origin"] not in {"approved-build", "approved-runtime"} or not row["maintained"]:
            result.add("origin")
        if not row["owner"].strip() or not row["risk"].strip():
            result.add("responsibility")
        if min(date.fromisoformat(row[x]) for x in ("update", "remediate")) < TODAY:
            result.add("deadline")
    return result


class Inventory(unittest.TestCase):
    def test_component_evidence(self):
        valid = {name: dict(version=v, digest=d, owner="platform", risk="high", maintained=True,
                            origin="approved-runtime" if name == "native.codec" else "approved-build",
                            update="2027-01-10", remediate="2026-12-16")
                 for name, (v, d) in DEPLOYED.items()}
        self.assertEqual(findings(RELEASE, valid), set())
        self.assertEqual(findings("different", valid), {"release"})
        self.assertEqual(findings(RELEASE, {"go.service": valid["go.service"]}), {"population"})
        for prop, bad, reason in (("digest", RELEASE, "component"), ("version", "2.4.1", "component"),
                                  ("origin", "unknown", "origin"), ("maintained", False, "origin"),
                                  ("owner", "", "responsibility"), ("risk", "", "responsibility"),
                                  ("update", "2026-12-15", "deadline"), ("remediate", "2026-12-15", "deadline")):
            with self.subTest(prop=prop):
                case = deepcopy(valid)
                case["native.codec"][prop] = bad
                self.assertEqual(findings(RELEASE, case), {reason})


if __name__ == "__main__":
    unittest.main()
