#!/usr/bin/env python3
"""Publish missing release files; compare existing bytes and fail closed on API errors."""
import hashlib
import json
import pathlib
import subprocess
import sys


def gh(*args):
    return subprocess.check_output(['gh', *args])


def publish(repo, tag, directory):
    files = sorted(pathlib.Path(directory).iterdir())
    if not files or any(not p.is_file() or p.is_symlink() for p in files):
        raise ValueError('Expected regular release files')
    # A successful list distinguishes absence from permission/network failures.
    releases = json.loads(gh('api', '--paginate', '--slurp', f'repos/{repo}/releases?per_page=100'))
    matches = [r for page in releases for r in page if r['tag_name'] == tag]
    if not matches:
        gh('release', 'create', tag, '--repo', repo, '--verify-tag', '--title', tag, '--generate-notes')
    release = json.loads(gh('api', f'repos/{repo}/releases/tags/{tag}'))
    assets = json.loads(gh('api', '--paginate', '--slurp', f'repos/{repo}/releases/{release["id"]}/assets?per_page=100'))
    existing = {a['name']: a for page in assets for a in page}
    missing = []
    # Compare everything before uploading anything. No clobber, even on races.
    for path in files:
        if path.name in existing:
            data = gh('api', '-H', 'Accept: application/octet-stream', f'repos/{repo}/releases/assets/{existing[path.name]["id"]}')
            if hashlib.sha256(data).digest() != hashlib.sha256(path.read_bytes()).digest():
                raise ValueError(f'Conflicting release asset: {path.name}')
        else:
            missing.append(path)
    for path in missing:
        gh('release', 'upload', tag, str(path), '--repo', repo)


if __name__ == '__main__':
    publish(*sys.argv[1:])
