#!/usr/bin/env python3
"""Check that every ORCHER release reached the places people install it from.

    scripts/published.py

For each repository that publishes something, compares its newest GitHub release
with the newest version on each registry, and prints a line per place. A
release that is missing somewhere is an error once it is older than GRACE;
before that, publishing may still be running or waiting for approval.

On GitHub Actions it also writes one output per component (engine, python,
typescript, rust, go, java, cli) with the version people get today, and
`recent`, which is true when anything was released in the last RECENT.
"""

import json
import os
import re
import sys
import time
import urllib.error
import urllib.request
from datetime import datetime, timedelta, timezone

GRACE = timedelta(hours=6)
RECENT = timedelta(hours=48)
AGENT = "orcher-install-check"


def get(url, headers=None):
    request = urllib.request.Request(url, headers={"User-Agent": AGENT, **(headers or {})})
    for wait in (5, 20, 60, None):
        try:
            with urllib.request.urlopen(request, timeout=30) as response:
                return response.read().decode()
        except OSError as error:  # a refusal, a timeout or a lost connection
            passing = getattr(error, "code", 503) in (408, 429, 500, 502, 503, 504)
            if wait is None or not passing:
                raise
            time.sleep(wait)


def newest_release(repo):
    token = os.environ.get("GH_TOKEN")
    headers = {"Authorization": f"Bearer {token}"} if token else {}
    release = json.loads(get(f"https://api.github.com/repos/orcher-io/{repo}/releases/latest", headers))
    published = datetime.fromisoformat(release["published_at"].replace("Z", "+00:00"))
    return release["tag_name"].removeprefix("v"), published


def numbers(version):
    return tuple(int(part) for part in version.split("."))


def pypi(name):
    return json.loads(get(f"https://pypi.org/pypi/{name}/json"))["info"]["version"]


def npm(name):
    return json.loads(get(f"https://registry.npmjs.org/{name}/latest"))["version"]


def crate(name):
    path = f"{name[:2]}/{name[2:4]}/{name}"
    lines = [json.loads(line) for line in get(f"https://index.crates.io/{path}").splitlines()]
    versions = [v["vers"] for v in lines if not v["yanked"] and re.fullmatch(r"[\d.]+", v["vers"])]
    return max(versions, key=numbers)


def go_module(path):
    return json.loads(get(f"https://proxy.golang.org/{path}/@latest"))["Version"].removeprefix("v")


def maven(name):
    metadata = get(f"https://repo1.maven.org/maven2/io/orcher/{name}/maven-metadata.xml")
    return re.search(r"<release>(.*?)</release>", metadata)[1]


def homebrew():
    formula = get("https://raw.githubusercontent.com/orcher-io/homebrew-tap/main/Formula/orcher.rb")
    return re.search(r'^\s*version "(.*?)"', formula, re.M)[1]


def image():
    """The newest engine image, which must run on both x86-64 and Arm."""
    name = "orcher-io/orcher"
    token = json.loads(get(f"https://ghcr.io/token?scope=repository:{name}:pull"))["token"]
    headers = {
        "Authorization": f"Bearer {token}",
        "Accept": "application/vnd.oci.image.index.v1+json, application/vnd.docker.distribution.manifest.list.v2+json",
    }
    version, _ = newest_release("orcher")
    try:
        index = json.loads(get(f"https://ghcr.io/v2/{name}/manifests/{version}", headers))
    except urllib.error.HTTPError as error:
        if error.code == 404:
            return "no image for the newest release"
        raise
    built = {m["platform"]["architecture"] for m in index.get("manifests", [])}
    missing = {"amd64", "arm64"} - built
    return f"no {' or '.join(sorted(missing))} image" if missing else version


# component -> (repository, where the version people get comes from, every place)
COMPONENTS = {
    "engine": ("orcher", {"ghcr.io": image}),
    "python": ("sdk-py", {"PyPI": lambda: pypi("orcher-sdk")}),
    "typescript": ("sdk-ts", {"npm": lambda: npm("@orcher/sdk")}),
    "rust": ("sdk-rust", {"crates.io": lambda: crate("orcher-sdk")}),
    "go": ("sdk-go", {"proxy.golang.org": lambda: go_module("github.com/orcher-io/sdk-go")}),
    "java": (
        "sdk-java",
        {
            "Maven Central": lambda: maven("orcher-sdk"),
            "Maven Central (processor)": lambda: maven("orcher-processor"),
            "Maven Central (testing)": lambda: maven("orcher-testing"),
        },
    ),
    "cli": (
        "cli",
        {
            "npm": lambda: npm("orcher"),
            "PyPI": lambda: pypi("orcher"),
            "crates.io": lambda: crate("orcher"),
            "Homebrew": homebrew,
        },
    ),
}


def main():
    now = datetime.now(timezone.utc)
    failed = recent = False
    outputs = {}
    for component, (repo, places) in COMPONENTS.items():
        released, published = newest_release(repo)
        age = now - published
        recent = recent or age < RECENT
        for place, newest in places.items():
            try:
                found = newest()
            except Exception as error:  # one registry down must not hide the others
                found = f"could not be read ({error})"
            # Every place is compared, and the first is where the version comes from.
            if re.fullmatch(r"[\d.]+", found):
                outputs.setdefault(component, found)
            if found == released:
                print(f"ok       {component:<11} {released:<8} {place}")
            elif age < GRACE:
                print(f"waiting  {component:<11} {released:<8} {place}: {found}")
            else:
                failed = True
                print(f"MISSING  {component:<11} {released:<8} {place}: {found}")
                print(f"::error::{component} {released} is not on {place}: {found}")
    if path := os.environ.get("GITHUB_OUTPUT"):
        with open(path, "a") as file:
            for name, value in {**outputs, "recent": str(recent).lower()}.items():
                file.write(f"{name}={value}\n")
    sys.exit(1 if failed else 0)


if __name__ == "__main__":
    main()
