# SPDX-FileCopyrightText: 2026 FredericCJ
# SPDX-License-Identifier: MPL-2.0

"""Reconcile only the project's named rulesets. Run with gh as the owner."""
import json
import subprocess

BASE = "repos/FredericCJ/go-defensive-coding-standard"


def api(path="", method="GET", data=None):
    cmd = ["gh", "api", "-X", method, BASE + path]
    if data is not None:
        cmd.extend(["--input", "-"])
    result = subprocess.check_output(cmd, text=True, input=json.dumps(data))
    return json.loads(result or "null")


def rule(kind, **params):
    return dict(type=kind, **({"parameters": params} if params else {}))


api(method="PATCH", data=dict(delete_branch_on_merge=True, allow_merge_commit=False,
                             allow_rebase_merge=True, allow_squash_merge=False,
                             allow_auto_merge=False, has_wiki=False,
                             homepage="https://fredericcj.github.io/go-defensive-coding-standard/"))
api("/immutable-releases", "PUT")
current = {entry["name"]: entry["id"] for entry in api("/rulesets")}
protected = ["~DEFAULT_BRANCH", "refs/heads/release/**"]
tags = ["refs/tags/v*"]
admin = [dict(actor_id=5, actor_type="RepositoryRole", bypass_mode="always")]


def ensure(name, refs, rules, bypass=None):
    data = dict(name=name, target="tag" if refs == tags else "branch",
                enforcement="active", bypass_actors=bypass or [],
                conditions=dict(ref_name=dict(include=refs, exclude=[])), rules=rules)
    result = (api(f"/rulesets/{current[name]}", "PUT", data) if name in current
              else api("/rulesets", "POST", data))
    if result["enforcement"] != "active":
        raise RuntimeError(name)
    print(name, result["id"])


ensure("Verified signatures", ["~ALL"], [rule("required_signatures")])
ensure("Protected history", protected, [
    rule("deletion"), rule("non_fast_forward"), rule("required_linear_history"),
    rule("required_status_checks", strict_required_status_checks_policy=True,
         do_not_enforce_on_create=True,
         required_status_checks=[dict(context="CI result", integration_id=15368)])])
ensure("Pull requests", protected, [
    rule("pull_request", required_approving_review_count=0, dismiss_stale_reviews_on_push=False,
         require_code_owner_review=False, require_last_push_approval=False,
         required_review_thread_resolution=True, allowed_merge_methods=["rebase"])])
ensure("Release creation", tags, [rule("creation")], admin)
ensure("Immutable tags", tags, [rule("update"), rule("deletion")])
