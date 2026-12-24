#!/usr/bin/env python3
"""Generate CHANGELOG.md entries for the current provider release.

The changelog is derived from the packaged Crossplane resources compared with
the previous release tag:

* Newly packaged resources are listed under FEATURES using their Crossplane
  resource name (for example `ags.tencentcloud.crossplane.io/SandboxInstance`).
* Existing resources whose Terraform schema gained, changed or lost parameters
  are listed under ENHANCEMENTS.
* Terraform provider version bumps are listed under ENHANCEMENTS.

Usage:
    python3 scripts/generate_changelog.py [--base v0.8.7] [--version 0.8.8]
"""

import argparse
import datetime
import json
import os
from pathlib import Path
import re
import subprocess
import sys
import tarfile

ROOT_DIR = Path(__file__).resolve().parent.parent
EXTERNAL_NAME_RE = re.compile(r'"((?:tencentcloud_)[^"]+)"\s*:')
TF_VERSION_RE = re.compile(
    r"^\s*export\s+TERRAFORM_PROVIDER_VERSION\s*\?=\s*(\S+)", re.MULTILINE
)
SEMVER_RE = re.compile(r"^v?(\d+)\.(\d+)\.(\d+)$")
EARLIEST_CHANGELOG_TAG = "v0.8.7"
TERRAFORMED_RE = re.compile(
    r'func \(mg \*(\w+)\) GetTerraformResourceType\(\) string \{\s*return "([^"]+)"',
    re.MULTILINE,
)
CRD_GROUP_RE = re.compile(r'CRDGroup\s*=\s*"([^"]+)"')


def run_git(*args: str) -> str:
    result = subprocess.run(
        ["git", "-C", str(ROOT_DIR), *args],
        capture_output=True,
        text=True,
    )
    if result.returncode != 0:
        raise RuntimeError(result.stderr.strip()
                           or f"git {' '.join(args)} failed")
    return result.stdout


def git_show(ref: str, path: str) -> str | None:
    result = subprocess.run(
        ["git", "-C", str(ROOT_DIR), "show", f"{ref}:{path}"],
        capture_output=True,
        text=True,
    )
    if result.returncode != 0:
        return None
    return result.stdout


def semver_tags() -> list[str]:
    output = run_git("tag", "--sort=-v:refname", "--list", "v*")
    return [
        tag.strip()
        for tag in output.splitlines()
        if SEMVER_RE.fullmatch(tag.strip())
    ]


def latest_release_tag() -> str | None:
    tags = semver_tags()
    return tags[0] if tags else None


def version_key(tag: str) -> tuple[int, int, int]:
    match = SEMVER_RE.fullmatch(tag)
    if not match:
        raise ValueError(f"Not a semantic version tag: {tag}")
    return (int(match.group(1)), int(match.group(2)), int(match.group(3)))


def previous_release_tag(version: str) -> str:
    target = version_key(f"v{version}")
    candidates = [
        tag for tag in semver_tags()
        if version_key(tag) < target
    ]
    if not candidates:
        raise SystemExit(
            f"Unable to determine a release tag before {version}.")
    return max(candidates, key=version_key)


def clean_version(value: str | None) -> str | None:
    if not value:
        return None
    match = SEMVER_RE.fullmatch(value.strip())
    if not match:
        return None
    return ".".join(match.groups())


def next_version(base_tag: str) -> str:
    match = SEMVER_RE.fullmatch(base_tag)
    if not match:
        raise SystemExit(f"Cannot compute next version from tag: {base_tag}")
    major, minor, patch = (int(v) for v in match.groups())
    return f"{major}.{minor}.{patch + 1}"


def load_schema(text: str) -> dict:
    return json.loads(text)


def schema_maps(document: dict) -> tuple[dict, dict]:
    provider_schemas = document.get("provider_schemas") or {}
    if not provider_schemas:
        return {}, {}
    provider = next(iter(provider_schemas.values()))
    return (
        provider.get("resource_schemas") or {},
        provider.get("data_source_schemas") or {},
    )


def load_crossplane_names() -> dict[str, str]:
    names: dict[str, str] = {}
    groups: dict[Path, str | None] = {}
    for path in sorted((ROOT_DIR / "apis").glob("*/*/zz_*_terraformed.go")):
        version_dir = path.parent
        if version_dir not in groups:
            info = version_dir / "zz_groupversion_info.go"
            match = CRD_GROUP_RE.search(
                info.read_text()) if info.exists() else None
            groups[version_dir] = match.group(1) if match else None
        group = groups[version_dir]
        if not group:
            continue
        match = TERRAFORMED_RE.search(path.read_text())
        if match:
            names[match.group(2)] = f"{group}/{match.group(1)}"
    return names


def load_crossplane_names_from_tag(ref: str) -> dict[str, str]:
    proc = subprocess.Popen(
        ["git", "-C", str(ROOT_DIR), "archive", ref, "apis"],
        stdout=subprocess.PIPE,
        stderr=subprocess.DEVNULL,
    )
    if proc.stdout is None:
        raise SystemExit(f"Unable to read apis from tag {ref}.")
    groups: dict[str, str] = {}
    pending: list[tuple[str, str, str]] = []
    try:
        with tarfile.open(fileobj=proc.stdout, mode="r|") as archive:
            for member in archive:
                if not member.isfile():
                    continue
                path = member.name
                fileobj = archive.extractfile(member)
                if fileobj is None:
                    continue
                if path.endswith("/zz_groupversion_info.go"):
                    match = CRD_GROUP_RE.search(
                        fileobj.read().decode("utf-8", errors="ignore")
                    )
                    if match:
                        groups[str(Path(path).parent)] = match.group(1)
                elif "/zz_" in path and path.endswith("_terraformed.go"):
                    match = TERRAFORMED_RE.search(
                        fileobj.read().decode("utf-8", errors="ignore")
                    )
                    if match:
                        pending.append(
                            (str(Path(path).parent), match.group(1), match.group(2))
                        )
    finally:
        proc.stdout.close()
        returncode = proc.wait()
    if returncode != 0:
        raise SystemExit(f"Unable to read apis from tag {ref}.")
    names: dict[str, str] = {}
    for version_dir, kind, tf_name in pending:
        group = groups.get(version_dir)
        if group:
            names[tf_name] = f"{group}/{kind}"
    return names


def crossplane_name_at_ref(
    tf_name: str, ref: str, group_cache: dict[str, str | None]
) -> str | None:
    result = subprocess.run(
        [
            "git",
            "-C",
            str(ROOT_DIR),
            "grep",
            "-l",
            "-F",
            f'return "{tf_name}"',
            ref,
            "--",
            "apis",
        ],
        capture_output=True,
        text=True,
    )
    for line in result.stdout.splitlines():
        path = line.split(":", 1)[-1]
        if not path.endswith("_terraformed.go"):
            continue
        content = git_show(ref, path)
        match = TERRAFORMED_RE.search(content) if content else None
        if not match:
            continue
        version_dir = str(Path(path).parent)
        if version_dir not in group_cache:
            info = git_show(
                ref, f"{version_dir}/zz_groupversion_info.go") or ""
            group_match = CRD_GROUP_RE.search(info)
            group_cache[version_dir] = group_match.group(
                1) if group_match else None
        group = group_cache[version_dir]
        if group:
            return f"{group}/{match.group(1)}"
    return None


def parse_external_names(text: str | None) -> set[str]:
    if not text:
        return set()
    return set(EXTERNAL_NAME_RE.findall(text))


def flatten_block(block: dict | None, prefix: str = "") -> dict[str, str]:
    result: dict[str, str] = {}
    if not isinstance(block, dict):
        return result

    for name, attr in (block.get("attributes") or {}).items():
        if not isinstance(attr, dict):
            continue
        path = f"{prefix}.{name}" if prefix else name
        parts = []
        for key in ("type", "optional", "required", "computed", "sensitive", "deprecated"):
            if key in attr:
                parts.append(f"{key}={json.dumps(attr[key], sort_keys=True)}")
        nested = attr.get("nested_type")
        if isinstance(nested, dict):
            parts.append(f"nesting_mode={nested.get('nesting_mode')}")
            result[path] = ",".join(parts)
            result.update(
                flatten_block(
                    {"attributes": nested.get("attributes") or {}}, path)
            )
        else:
            result[path] = ",".join(parts)

    for name, block_type in (block.get("block_types") or {}).items():
        if not isinstance(block_type, dict):
            continue
        path = f"{prefix}.{name}" if prefix else name
        result[path] = (
            f"block,nesting_mode={block_type.get('nesting_mode')},"
            f"min_items={block_type.get('min_items')},"
            f"max_items={block_type.get('max_items')}"
        )
        if isinstance(block_type.get("block"), dict):
            result.update(flatten_block(block_type["block"], path))
    return result


def minimal_paths(paths: set[str]) -> list[str]:
    result: list[str] = []
    for path in sorted(paths):
        if any(path.startswith(parent + ".") for parent in result):
            continue
        result.append(path)
    return result


def resource_changes(
    prev_schema: dict, cur_schema: dict, display_names: dict[str, str]
) -> list[str]:
    enhancements: list[str] = []
    shared = sorted(
        set(prev_schema) & set(cur_schema),
        key=lambda name: display_names.get(name, name),
    )
    for name in shared:
        display = display_names.get(name, name)
        prev_block = (prev_schema[name] or {}).get("block")
        cur_block = (cur_schema[name] or {}).get("block")
        prev_fields = flatten_block(prev_block)
        cur_fields = flatten_block(cur_block)

        added = minimal_paths(set(cur_fields) - set(prev_fields))
        removed = minimal_paths(set(prev_fields) - set(cur_fields))
        changed = sorted(
            path
            for path in set(prev_fields) & set(cur_fields)
            if prev_fields[path] != cur_fields[path]
        )
        if added:
            enhancements.append(f"* resource/{display}: add new params")
        if changed:
            enhancements.append(f"* resource/{display}: update params")
        if removed:
            enhancements.append(f"* resource/{display}: remove params")
    return enhancements


def terraform_version(makefile_text: str) -> str | None:
    match = TF_VERSION_RE.search(makefile_text)
    return match.group(1) if match else None


def existing_external_names(ref: str | None = None) -> set[str]:
    if ref is None:
        names = parse_external_names(
            (ROOT_DIR / "config/external_name.go").read_text())
        generated = ROOT_DIR / "config/external_name_generated.go"
        if generated.exists():
            names |= parse_external_names(generated.read_text())
        return names
    names = parse_external_names(git_show(ref, "config/external_name.go"))
    names |= parse_external_names(
        git_show(ref, "config/external_name_generated.go"))
    return names


def build_section(
    version: str,
    date: str,
    provider_update: str | None,
    new_resources: list[str],
    removed_resources: list[str],
    enhancements: list[str],
) -> str:
    lines = [f"## {version}({date})"]
    if provider_update:
        lines.extend(["", provider_update])
    if new_resources:
        lines.extend(["", "FEATURES:", ""])
        for name in new_resources:
            lines.append(f"* **New Resource:** `{name}`")
    if removed_resources:
        lines.extend(["", "BREAKING CHANGES:", ""])
        for name in removed_resources:
            lines.append(f"* resource/{name}: removed")
    if enhancements:
        lines.extend(["", "ENHANCEMENTS:", ""])
        lines.extend(enhancements)
    return "\n".join(lines)


def update_changelog(path: Path, version: str, section: str) -> None:
    existing = path.read_text().strip("\n") if path.exists() else ""
    section = section.strip("\n")
    if not existing:
        content = section + "\n"
    else:
        pattern = re.compile(
            rf"(?ms)^## {re.escape(version)}\([^)]*\).*?(?=^## |\Z)"
        )
        match = pattern.search(existing)
        if match:
            before = existing[: match.start()].strip("\n")
            after = existing[match.end():].strip("\n")
            parts = [part for part in (before, section, after) if part]
            content = "\n\n".join(parts) + "\n"
        else:
            content = section + "\n\n" + existing + "\n"
    path.write_text(content, encoding="utf-8")


def tag_date(tag: str) -> str:
    result = subprocess.run(
        ["git", "-C", str(ROOT_DIR), "log", "-1", "--format=%cs", tag],
        capture_output=True,
        text=True,
    )
    value = result.stdout.strip()
    if result.returncode == 0 and value:
        try:
            return datetime.date.fromisoformat(value).strftime("%B %d, %Y")
        except ValueError:
            pass
    return datetime.date.today().strftime("%B %d, %Y")


def build_version_section(
    version: str, date: str, target_tag: str | None, base_tag: str
) -> tuple[str, int, int, int, bool]:
    if target_tag:
        cur_schema_text = git_show(target_tag, "config/schema.json") or ""
        if not cur_schema_text:
            raise SystemExit(f"{target_tag}:config/schema.json not found.")
        cur_external_names = existing_external_names(target_tag)
        cur_makefile = git_show(target_tag, "Makefile") or ""
        crossplane_names = load_crossplane_names_from_tag(target_tag)
    else:
        cur_schema_text = (
            ROOT_DIR / "config/schema.json").read_text(encoding="utf-8")
        cur_external_names = existing_external_names()
        cur_makefile = (ROOT_DIR / "Makefile").read_text(encoding="utf-8")
        crossplane_names = load_crossplane_names()
    cur_schema_doc = load_schema(cur_schema_text)
    cur_resources, _ = schema_maps(cur_schema_doc)

    prev_schema_text = git_show(base_tag, "config/schema.json")
    prev_resources: dict = {}
    if prev_schema_text:
        prev_resources, _ = schema_maps(load_schema(prev_schema_text))
    else:
        print(
            f"Warning: {base_tag}:config/schema.json not found; cannot detect parameter changes.",
            file=sys.stderr,
        )

    cur_packaged = cur_external_names & set(cur_resources)
    if prev_resources:
        prev_packaged = existing_external_names(base_tag) & set(prev_resources)
    else:
        prev_packaged = existing_external_names(base_tag)

    new_resources = sorted(
        crossplane_names.get(name, name)
        for name in cur_packaged - prev_packaged
    )
    removed_names: list[str] = []
    group_cache: dict[str, str | None] = {}
    for name in sorted(prev_packaged - cur_packaged):
        removed_names.append(
            crossplane_name_at_ref(name, base_tag, group_cache) or name
        )
    removed_resources = sorted(removed_names)

    enhancements: list[str] = []
    prev_makefile = git_show(base_tag, "Makefile")
    prev_tf_version = terraform_version(
        prev_makefile) if prev_makefile else None
    cur_tf_version = terraform_version(cur_makefile)
    provider_update = None
    if prev_tf_version and cur_tf_version and prev_tf_version != cur_tf_version:
        provider_update = (
            f"* update terraform provider from v{prev_tf_version} to v{cur_tf_version}"
        )
    if prev_resources:
        shared_packaged = cur_packaged & prev_packaged
        enhancements.extend(
            resource_changes(
                {name: prev_resources[name] for name in shared_packaged},
                {name: cur_resources[name] for name in shared_packaged},
                crossplane_names,
            )
        )

    section = build_section(
        version=version,
        date=date,
        provider_update=provider_update,
        new_resources=new_resources,
        removed_resources=removed_resources,
        enhancements=enhancements,
    )
    has_changes = bool(
        provider_update or new_resources or removed_resources or enhancements
    )
    return (
        section,
        len(new_resources),
        len(enhancements),
        len(removed_resources),
        has_changes,
    )


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--base", default=None,
                        help="Previous release tag (default: latest vX.Y.Z tag)")
    parser.add_argument("--version", default=None,
                        help="Release version, e.g. 0.8.8 or v0.8.8")
    parser.add_argument(
        "--since",
        default=EARLIEST_CHANGELOG_TAG,
        help=f"Earliest release tag to include (default: {EARLIEST_CHANGELOG_TAG})",
    )
    parser.add_argument(
        "--date",
        default=os.environ.get("CHANGELOG_DATE"),
        help="Release date (default: tag date, formatted as Month DD, YYYY)",
    )
    parser.add_argument("--output", default=str(ROOT_DIR / "CHANGELOG.md"))
    args = parser.parse_args()

    version = (
        clean_version(args.version)
        or clean_version(os.environ.get("CHANGELOG_VERSION"))
    )
    latest_tag = latest_release_tag()
    if not latest_tag:
        raise SystemExit(
            "Unable to determine the latest release tag; pass --version or --base explicitly.")
    if not version:
        version = clean_version(latest_tag)
    if not version:
        raise SystemExit(f"Latest tag {latest_tag} is not a semantic version tag.")
    all_tags = semver_tags()
    target_tag = f"v{version}" if f"v{version}" in all_tags else None
    output = Path(args.output)

    if args.base or target_tag is None:
        base_tag = args.base or previous_release_tag(version)
        date = args.date or (
            tag_date(target_tag)
            if target_tag
            else datetime.date.today().strftime("%B %d, %Y")
        )
        section, new_count, enhancement_count, removed_count, has_changes = (
            build_version_section(version, date, target_tag, base_tag)
        )
        update_changelog(output, version, section)
        if not has_changes:
            print(
                f"Warning: no generated resource changes found since {base_tag}; "
                f"{output} only contains the version header.",
                file=sys.stderr,
            )
        print(
            f"Wrote {output}: version {version}, "
            f"{new_count} new resource(s), "
            f"{enhancement_count} enhancement(s), "
            f"{removed_count} removed resource(s)."
        )
        return 0

    since_tag = args.since if args.since.startswith("v") else f"v{args.since}"
    if not SEMVER_RE.fullmatch(since_tag):
        raise SystemExit(f"Invalid --since tag: {args.since}")
    since_key = version_key(since_tag)
    target_key = version_key(target_tag)
    selected_tags = sorted(
        (
            tag for tag in all_tags
            if since_key <= version_key(tag) <= target_key
        ),
        key=version_key,
        reverse=True,
    )
    if not selected_tags:
        raise SystemExit(
            f"No release tags between {since_tag} and {target_tag}."
        )

    sections: list[str] = []
    for tag in selected_tags:
        tag_version = clean_version(tag)
        if not tag_version:
            continue
        base_tag = previous_release_tag(tag_version)
        date = args.date or tag_date(tag)
        section, new_count, enhancement_count, removed_count, has_changes = (
            build_version_section(tag_version, date, tag, base_tag)
        )
        sections.append(section)
        if not has_changes:
            print(
                f"Warning: no generated resource changes found for {tag}; "
                f"its section only contains the version header.",
                file=sys.stderr,
            )
        print(
            f"Wrote {output}: version {tag_version}, "
            f"{new_count} new resource(s), "
            f"{enhancement_count} enhancement(s), "
            f"{removed_count} removed resource(s)."
        )
    output.write_text("\n\n".join(sections) + "\n", encoding="utf-8")
    return 0


if __name__ == "__main__":
    sys.exit(main())
