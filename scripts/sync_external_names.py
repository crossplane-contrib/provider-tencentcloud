#!/usr/bin/env python3
"""Sync Terraform resources from config/schema.json into config/external_name.go.

Upjet only generates resources that are included by
config.ExternalNameConfigured(). This script keeps the generated resource list
in sync with the Terraform provider schema for the target provider version, so
new resources added by an upstream Terraform provider release are picked up by
`make generate` automatically.

Existing hand-maintained entries are preserved as-is. Resources that are not in
config/external_name.go are managed in a marker-delimited block at the end of
the ExternalNameConfigs map.
"""

import argparse
import json
from pathlib import Path
import re
import subprocess
import sys

ROOT_DIR = Path(__file__).resolve().parent.parent

BEGIN_MARKER = "\t// BEGIN auto-synced resources from Terraform provider schema"
END_MARKER = "\t// END auto-synced resources from Terraform provider schema"
AUTO_BLOCK_RE = re.compile(
    r"\n?" + re.escape(BEGIN_MARKER) + r"\n.*?\n?" + re.escape(END_MARKER) + r"\n?",
    re.DOTALL,
)
EXTERNAL_NAME_RE = re.compile(r'^\s*"(tencentcloud_[^"]+)"\s*:', re.MULTILINE)


def load_schema_resources(schema_path: Path) -> set[str]:
    with schema_path.open(encoding="utf-8") as f:
        schema = json.load(f)
    provider_schemas = schema.get("provider_schemas") or {}
    if not provider_schemas:
        raise SystemExit(f"No provider_schemas found in {schema_path}")
    provider = next(iter(provider_schemas.values()))
    resources = provider.get("resource_schemas") or {}
    return set(resources.keys())


def resource_group(name: str) -> str:
    # Mirrors upjet's default group derivation in config.DefaultResource:
    # tencentcloud_rds_instance => rds
    words = name.split("_")
    if len(words) < 3:
        return words[0]
    return words[1]


def render_auto_block(resources: list[str]) -> str:
    lines = [BEGIN_MARKER]
    current_group = None
    for name in sorted(resources, key=lambda n: (resource_group(n), n)):
        group = resource_group(name)
        if group != current_group:
            lines.append(f"\t// {group}")
            current_group = group
        lines.append(f'\t"{name}": config.IdentifierFromProvider,')
    lines.append(END_MARKER)
    return "\n".join(lines)


def sync(
    schema_path: Path, external_name_path: Path, dry_run: bool = False
) -> tuple[list[str], list[str], list[str]]:
    schema_resources = load_schema_resources(schema_path)
    content = external_name_path.read_text(encoding="utf-8")

    # Remove any previous auto-generated block so that it can be regenerated
    # deterministically and stale auto-added entries are dropped.
    has_auto_block = AUTO_BLOCK_RE.search(content) is not None
    base_content = AUTO_BLOCK_RE.sub("\n", content)
    manual_names = set(EXTERNAL_NAME_RE.findall(base_content))

    missing = sorted(schema_resources - manual_names)
    stale_manual = sorted(manual_names - schema_resources)

    if not missing:
        new_content = base_content
    else:
        block = render_auto_block(missing)
        map_start = base_content.index("var ExternalNameConfigs = map[string]config.ExternalName{")
        closing_brace = re.search(r"\n}", base_content[map_start:])
        if not closing_brace:
            raise SystemExit(f"Cannot find closing brace of ExternalNameConfigs in {external_name_path}")
        insert_at = map_start + closing_brace.start()
        new_content = base_content[:insert_at] + "\n" + block + base_content[insert_at:]

    changed = new_content != content
    if changed and not dry_run:
        external_name_path.write_text(new_content, encoding="utf-8")
        subprocess.run(["gofmt", "-w", str(external_name_path)], check=True)

    added = missing
    removed = []
    if has_auto_block:
        auto_names_before = set(EXTERNAL_NAME_RE.findall(AUTO_BLOCK_RE.search(content).group(0)))
        removed = sorted(auto_names_before - schema_resources)
    return added, stale_manual, removed


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--schema", default=str(ROOT_DIR / "config/schema.json"))
    parser.add_argument("--external-name", default=str(ROOT_DIR / "config/external_name.go"))
    parser.add_argument("--dry-run", action="store_true")
    args = parser.parse_args()

    added, stale_manual, removed = sync(Path(args.schema), Path(args.external_name), args.dry_run)
    print(f"Synced {len(added)} new Terraform resource(s) from {args.schema}.")
    if removed:
        print(f"Removed {len(removed)} resource(s) no longer present in the schema: {', '.join(removed)}")
    if stale_manual:
        print(
            "Warning: resources in config/external_name.go are not present in the schema "
            f"(left untouched): {', '.join(stale_manual)}",
            file=sys.stderr,
        )
    return 0


if __name__ == "__main__":
    sys.exit(main())
