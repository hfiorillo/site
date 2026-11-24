"""Check public photo metadata, optionally removing GPS without re-encoding pixels."""

import argparse
import json
import subprocess
import sys


def geotagged():
    result = subprocess.check_output([
        "exiftool", "-r", "-ext", "jpg", "-ext", "jpeg", "-ext", "png", "-ext", "webp",
        "-ext", "heic", "-ext", "heif", "-j", "-G1", "-a", "-GPS:all", "-*GPS*", "-Error", "public",
    ])
    paths = []
    for tags in json.loads(result):
        if any(key.endswith(":Error") for key in tags):
            sys.exit(f"Could not read metadata: {tags['SourceFile']}")
        if len(tags) > 1:  # SourceFile is always present.
            paths.append(tags["SourceFile"])
    return paths


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--strip", action="store_true")
    strip = parser.parse_args().strip
    files = geotagged()
    if strip and files:
        subprocess.run(["exiftool", "-overwrite_original", "-GPS:all=", "-XMP:*GPS*=", *files], check=True)
        files = geotagged()
    if files:
        sys.exit("Public files with GPS metadata:\n" + "\n".join(files))
