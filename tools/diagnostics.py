# SPDX-FileCopyrightText: 2026 FredericCJ
# SPDX-License-Identifier: MPL-2.0
"""Map pinned diagnostic patterns to candidate directives for human review."""

import json

# Only assign specific clauses to patterns with known semantics. Other diagnostics
# still block the gate and require triage under GOV-05.
DEFAULTS = {
    "asasalint": "DAT-02", "bidichk": "SEC-06", "bodyclose": "NET-03",
    "contextcheck": "CTX-02", "depguard": "SYS-01", "durationcheck": "NUM-06",
    "errcheck": "ERR-01", "errorlint": "ERR-04", "exhaustive": "CTL-03",
    "gocheckcompilerdirectives": "DOC-04", "gochecknoinits": "API-03",
    "ineffassign": "CTL-01", "iotamixing": "CTL-03", "makezero": "DAT-02",
    "nilerr": "ERR-03", "nilnesserr": "ERR-03", "nolintlint": "GOV-03",
    "predeclared": "NAM-03", "rowserrcheck": "RES-05", "sqlclosecheck": "RES-05",
    "unused": "CTL-01",
}
CODES = {
    "gosec": {"G101": "SEC-02", "G115": "NUM-02", "G116": "SEC-06",
              "G402": "NET-02", "G704": "NET-04"},
    "gocritic": {"offBy1": "DAT-06", "badLock": "CON-02", "appendAssign": "DAT-02",
                 "exitAfterDefer": "CTL-06", "badSyncOnceFunc": "CON-02"},
    "govet": {"copylocks": "CON-02", "waitgroup": "CON-03", "shadow": "NAM-03",
              "lostcancel": "CTX-03", "unsafeptr": "SYS-02", "cgocall": "SYS-02",
              "shift": "NUM-04", "errorsas": "ERR-04", "slog": "SEC-05"},
    "revive": {"exported": "DOC-01", "package-comments": "DOC-01", "defer": "RES-02",
               "receiver-naming": "NAM-04", "var-naming": "NAM-01",
               "error-naming": "NAM-05", "error-strings": "NAM-05",
               "context-as-argument": "CTX-01", "context-keys-type": "CTX-04",
               "dot-imports": "IMP-04", "blank-imports": "IMP-04",
               "import-shadowing": "NAM-03", "deep-exit": "CTL-06",
               "waitgroup-by-value": "CON-02", "error-return": "ERR-03"},
    "staticcheck": {"SA5000": "DAT-04", "SA5001": "RES-01", "SA2000": "CON-03",
                    "SA9009": "DOC-04"},
}


def directives(tool, message):
    if tool == "forbidigo":
        if any(f"`{name}`" in message for name in ("panic", "recover")):
            return ["CTL-05"]
        if any(f"`{name}`" in message for name in ("print", "println")):
            return ["CTL-06"]
    if tool == "govet" and message.startswith("nilness: nil dereference in map update"):
        return ["DAT-04"]
    if tool == "errcheck" and message == "Error return value is not checked":
        # errcheck uses this text for assertions and some ignored function results.
        return ["ERR-01", "ERR-02"]
    code = message.partition(":")[0]
    return [CODES.get(tool, {}).get(code, DEFAULTS.get(tool, "GOV-05"))]


def enrich(prefix):
    js = prefix.with_suffix(".json")
    sarif = prefix.with_suffix(".sarif")
    report = json.loads(js.read_text())
    interchange = json.loads(sarif.read_text())
    issues = report["Issues"] or []
    for issue in issues:
        issue["DirectiveIds"] = directives(issue["FromLinter"], issue["Text"])
    count = 0
    for run in interchange["runs"]:
        for result in run["results"]:
            ids = directives(result["ruleId"], result["message"]["text"])
            result.setdefault("properties", {})["directiveIds"] = ids
            count += 1
    if count != len(issues):
        raise ValueError("Inconsistent JSON and SARIF finding counts")
    js.write_text(json.dumps(report, indent=2) + "\n")
    sarif.write_text(json.dumps(interchange, indent=2) + "\n")
    return sorted({d for issue in issues for d in issue["DirectiveIds"]})
