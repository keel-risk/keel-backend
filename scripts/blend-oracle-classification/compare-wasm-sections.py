#!/usr/bin/env python3
"""Compare two WASM files section by section: python3 compare-wasm-sections.py A.wasm B.wasm

Used to check a deployed Soroban contract against a local rebuild. Reports, per
section, whether the bytes are equal and, when the lengths match, how many bytes
differ. Custom sections are named. Prints strings that look like build paths.
"""
import re
import sys


def leb(b, i):
    r = s = 0
    while True:
        x = b[i]
        i += 1
        r |= (x & 0x7F) << s
        s += 7
        if not x & 0x80:
            return r, i


def parse(path):
    b = open(path, "rb").read()
    i, out = 8, []
    while i < len(b):
        sid = b[i]
        i += 1
        n, i = leb(b, i)
        body = b[i : i + n]
        i += n
        name = ""
        if sid == 0:
            name = body[1 : 1 + body[0]].decode()
        out.append((sid, name, body))
    return b, out


a_raw, a = parse(sys.argv[1])
b_raw, b = parse(sys.argv[2])
print("bytes", len(a_raw), len(b_raw))
for (s1, n1, x), (s2, n2, y) in zip(a, b):
    label = n1 or f"section {s1}"
    if x == y:
        print(f"{label}: identical ({len(x)} bytes)")
    elif len(x) == len(y):
        print(f"{label}: {sum(p != q for p, q in zip(x, y))} of {len(x)} bytes differ")
    else:
        print(f"{label}: lengths differ {len(x)} vs {len(y)}")
for tag, raw in (("A", a_raw), ("B", b_raw)):
    paths = sorted(set(m.decode() for m in re.findall(rb"/(?:home|Users|rustc)/[ -~]{8,}", raw)))
    print(tag, "build paths:", paths[:3])
