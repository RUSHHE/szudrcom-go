#!/usr/bin/env python3
"""Build OpenWrt/ImmortalWrt opkg .ipk packages (tar.gz outer container)."""

import argparse
import gzip
import io
import os
import stat
import tarfile
import time


def make_tar_gz(entries):
    raw_tar = io.BytesIO()
    now = int(time.time())
    with tarfile.open(fileobj=raw_tar, mode="w", format=tarfile.GNU_FORMAT) as tf:
        for arcname, data, mode, is_dir in entries:
            ti = tarfile.TarInfo(name=arcname)
            ti.uid = 0
            ti.gid = 0
            ti.uname = "root"
            ti.gname = "root"
            ti.mtime = now
            ti.mode = mode
            if is_dir:
                ti.type = tarfile.DIRTYPE
                ti.size = 0
                tf.addfile(ti)
            else:
                ti.type = tarfile.REGTYPE
                ti.size = len(data)
                tf.addfile(ti, io.BytesIO(data))

    gz_buf = io.BytesIO()
    with gzip.GzipFile(filename="", mode="wb", fileobj=gz_buf, mtime=0) as gz:
        gz.write(raw_tar.getvalue())
    return gz_buf.getvalue()


def collect_root_entries(root_dir):
    entries = []
    total_size = 0
    seen_dirs = set()

    for dirpath, dirnames, filenames in os.walk(root_dir):
        dirnames.sort()
        filenames.sort()
        rel_dir = os.path.relpath(dirpath, root_dir)
        if rel_dir != ".":
            norm_dir = "./" + rel_dir.replace(os.sep, "/")
            if norm_dir not in seen_dirs:
                seen_dirs.add(norm_dir)
                entries.append((norm_dir, b"", 0o755, True))
        for fn in filenames:
            full = os.path.join(dirpath, fn)
            rel = "./" + os.path.relpath(full, root_dir).replace(os.sep, "/")
            st = os.stat(full)
            mode = stat.S_IMODE(st.st_mode)
            with open(full, "rb") as f:
                data = f.read()
            total_size += len(data)
            entries.append((rel, data, mode, False))
    return entries, total_size


def main():
    p = argparse.ArgumentParser(description="Build an OpenWrt/ImmortalWrt opkg .ipk package.")
    p.add_argument("--name", required=True)
    p.add_argument("--version", required=True)
    p.add_argument("--arch", required=True)
    p.add_argument("--desc", required=True)
    p.add_argument("--section", default="net")
    p.add_argument("--license", default="GPL-3.0-only")
    p.add_argument("--depend", action="append", default=[])
    p.add_argument("--conffile", action="append", default=[])
    p.add_argument("--postinst", default="")
    p.add_argument("--prerm", default="")
    p.add_argument("--root", required=True)
    p.add_argument("--output", required=True)
    args = p.parse_args()

    data_entries, installed_size = collect_root_entries(args.root)
    data_gz = make_tar_gz(data_entries)

    deps = ", ".join(args.depend)
    control_lines = [
        f"Package: {args.name}",
        f"Version: {args.version}",
        f"SourceName: {args.name}",
        f"License: {args.license}",
        f"Section: {args.section}",
        f"Architecture: {args.arch}",
        f"Installed-Size: {installed_size}",
    ]
    if deps:
        control_lines.insert(2, f"Depends: {deps}")
    control_lines.append(f"Description: {args.desc}")
    control_bytes = ("\n".join(control_lines) + "\n").encode("utf-8")

    control_entries = [("./control", control_bytes, 0o644, False)]
    if args.conffile:
        conf_bytes = ("\n".join(args.conffile) + "\n").encode("utf-8")
        control_entries.append(("./conffiles", conf_bytes, 0o644, False))
    if args.postinst:
        with open(args.postinst, "rb") as f:
            control_entries.append(("./postinst", f.read(), 0o755, False))
    if args.prerm:
        with open(args.prerm, "rb") as f:
            control_entries.append(("./prerm", f.read(), 0o755, False))
    control_gz = make_tar_gz(control_entries)

    outer_entries = [
        ("./debian-binary", b"2.0\n", 0o644, False),
        ("./control.tar.gz", control_gz, 0o644, False),
        ("./data.tar.gz", data_gz, 0o644, False),
    ]
    ipk_bytes = make_tar_gz(outer_entries)

    os.makedirs(os.path.dirname(os.path.abspath(args.output)), exist_ok=True)
    with open(args.output, "wb") as out:
        out.write(ipk_bytes)
    print(f"Built {args.output} ({len(ipk_bytes)} bytes, installed={installed_size} bytes)")


if __name__ == "__main__":
    main()
