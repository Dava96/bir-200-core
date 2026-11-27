"""Inventory and compare the stored JSON in IR-200 ALB files."""

import argparse
from collections import defaultdict
from hashlib import sha256
import json
from pathlib import Path
import re


MISSING = object()


def unique_object(pairs):
    result = {}
    for key, value in pairs:
        if key in result:
            raise ValueError(f"duplicate JSON key {key!r}")
        result[key] = value
    return result


def reject_constant(token):
    raise ValueError(f"invalid JSON constant {token}")


def load_backup(path):
    try:
        value = json.loads(
            path.read_text(encoding="utf-8-sig"),
            object_pairs_hook=unique_object,
            parse_constant=reject_constant,
        )
        if not isinstance(value, dict):
            raise ValueError("expected a JSON object")
        return value
    except (OSError, ValueError) as error:
        raise ValueError(f"{path}: {error}") from error


def shape(value):
    if isinstance(value, dict):
        return f"object with {len(value)} keys"
    if isinstance(value, list):
        return f"array with {len(value)} entries"
    if isinstance(value, str):
        return f"string with {len(value)} characters"
    return json.dumps(value)


def block_shapes(records):
    blocks = defaultdict(set)
    for record in records:
        if isinstance(record, dict):
            for key, value in record.items():
                blocks[key].add(shape(value))
    return {key: sorted(shapes) for key, shapes in blocks.items()}


def inventory(backup):
    result = {"sections": {key: shape(value) for key, value in backup.items()}}
    for key in ("device", "formatRev"):
        value = backup.get(key)
        if isinstance(value, str) and len(value) < 100:
            result[key] = value
    for section in ("system", "midi", "cabInfo", "irInfo"):
        if isinstance(record := backup.get(section), dict):
            result[f"{section}Blocks"] = block_shapes([record])
    if isinstance(patches := backup.get("userPatch"), list):
        result["patchBlocks"] = block_shapes(patches)
    if isinstance(slots := backup.get("irData"), list):
        result["irSlots"] = {
            "null": sum(slot is None for slot in slots),
            "objects": sum(isinstance(slot, dict) for slot in slots),
        }
        result["irBlocks"] = block_shapes(slots)
    return result


def pointer_tokens(pointer):
    if not pointer:
        return []
    if not pointer.startswith("/") or re.search(r"~(?![01])", pointer):
        raise ValueError(f"invalid JSON Pointer {pointer!r}")
    return [token.replace("~1", "/").replace("~0", "~") for token in pointer[1:].split("/")]


def at_path(value, tokens):
    for token in tokens:
        if isinstance(value, dict):
            value = value.get(token, MISSING)
        elif isinstance(value, list) and re.fullmatch(r"0|[1-9][0-9]*", token):
            index = int(token)
            value = value[index] if index < len(value) else MISSING
        else:
            return MISSING
    return value


def differences(before, after, pointer):
    if isinstance(before, dict) and isinstance(after, dict):
        for key in sorted(before.keys() | after.keys()):
            escaped = key.replace("~", "~0").replace("/", "~1")
            yield from differences(
                before.get(key, MISSING), after.get(key, MISSING), f"{pointer}/{escaped}"
            )
    elif isinstance(before, list) and isinstance(after, list):
        for index in range(max(len(before), len(after))):
            left = before[index] if index < len(before) else MISSING
            right = after[index] if index < len(after) else MISSING
            yield from differences(left, right, f"{pointer}/{index}")
    elif type(before) is not type(after) or before != after:
        yield pointer, before, after


def preview(value):
    if value is MISSING:
        return "<missing>"
    encoded = json.dumps(value, sort_keys=True, separators=(",", ":"))
    if len(encoded) <= 120:
        return encoded
    digest = sha256(encoded.encode("ascii")).hexdigest()
    return f"<{shape(value)}, sorted compact JSON SHA-256 {digest}>"


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    commands = parser.add_subparsers(dest="command", required=True)
    commands.add_parser("inventory").add_argument("file", type=Path)
    diff = commands.add_parser("diff")
    diff.add_argument("before", type=Path)
    diff.add_argument("after", type=Path)
    diff.add_argument("--path", default="", help="restrict the diff to a JSON Pointer")
    diff.add_argument("--limit", type=int, default=30, help="maximum changes to print")
    args = parser.parse_args()

    try:
        if args.command == "inventory":
            print(json.dumps(inventory(load_backup(args.file)), indent=2, sort_keys=True))
            return 0
        if args.limit < 0:
            raise ValueError("--limit must be nonnegative")
        tokens = pointer_tokens(args.path)
        before = at_path(load_backup(args.before), tokens)
        after = at_path(load_backup(args.after), tokens)
        if before is MISSING and after is MISSING:
            raise ValueError(f"path {args.path!r} is missing from both files")
        total = 0
        for total, (path, left, right) in enumerate(differences(before, after, args.path), 1):
            if total <= args.limit:
                print(f"{path or '<root>'}: {preview(left)} -> {preview(right)}")
        print(f"{total} change(s), {min(total, args.limit)} shown")
        return int(total != 0)
    except (ValueError, RecursionError) as error:
        parser.error(str(error))


if __name__ == "__main__":
    raise SystemExit(main())
