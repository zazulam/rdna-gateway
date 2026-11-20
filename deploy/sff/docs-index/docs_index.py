#!/usr/bin/env python3
"""Keep a Qdrant collection in step with Markdown docs in git repos.

Pulls the latest commit of each source repo (shallow, sparse), splits every
Markdown page into sections at its #, ## and ### headings, and indexes each
section through rdnamcp's index_document tool, so it is chunked and embedded
exactly like everything else in the lab (rag.Chunk, the lab's embedder,
Qdrant). Every passage carries the section's canonical URL and heading as
metadata, and starts with a "Site > Page > Section" header, so answers can
cite pages.

It's incremental and idempotent: a page is re-indexed only when its content
hash changes, a changed page's old sections are removed first, and pages that
disappear from a source are deleted. A source that fails to update is left as
it is (nothing is deleted on a network error).

    docs_index.py [--env-file deploy/.env] [--full] [--dry-run] CONFIG.json
    docs_index.py [--env-file deploy/.env] CONFIG.json --search "how do I admit a box"

Env: RDNAMCP_URL (or BIND_IP, giving http://BIND_IP:8090/mcp) and
RDNAMCP_TOKEN. --env-file reads just those keys from a compose .env file.
DOCS_INDEX_DIR overrides the work directory (default ~/corpus/<collection>),
which holds the checkouts (src/), state.json and a lock file.
"""
import argparse
import fcntl
import fnmatch
import hashlib
import html
import json
import os
import re
import subprocess
import sys
import time
import unicodedata
import urllib.request

# Bump when the way pages are split or described changes, to re-index everything.
PARSER_VERSION = "1"
SPLIT_LEVEL = 3  # sections start at #, ## and ###; deeper headings stay inside

# --- Markdown -> sections ---------------------------------------------------

FENCE = re.compile(r"^\s*(```+|~~~+)")
HEADING = re.compile(r"^(#{1,6})[ \t]+(.+?)[ \t]*#*[ \t]*$")
ATTR = re.compile(r"\s*\{:?\s*([^}]*)\}\s*$")


def strip_front_matter(text):
    """Returns (front matter title or "", body)."""
    if not text.startswith("---\n"):
        return "", text
    end = text.find("\n---\n", 4)
    if end < 0:
        return "", text
    fm, body = text[4:end], text[end + 5:]
    m = re.search(r"^title:\s*['\"]?(.+?)['\"]?\s*$", fm, re.M)
    return (m.group(1) if m else ""), body


def plain(md):
    """Heading Markdown as the text a reader sees."""
    s = re.sub(r"!\[([^\]]*)\]\([^)]*\)", r"\1", md)
    s = re.sub(r"\[([^\]]*)\]\([^)]*\)", r"\1", s)
    s = re.sub(r"\[([^\]]*)\]\[[^\]]*\]", r"\1", s)
    s = re.sub(r"<[^>]+>", "", s)
    s = re.sub(r":(material|octicons|fontawesome|simple)-[a-z0-9-]+:", "", s)
    s = s.replace("`", "")
    s = re.sub(r"(\*\*|__)(.+?)\1", r"\2", s)
    s = re.sub(r"(?<![\w*])([*_])(.+?)\1(?![\w*])", r"\2", s)
    return html.unescape(s).strip()


def slug_mkdocs(text):
    """Python-Markdown's toc slugify (MkDocs' default heading ids)."""
    v = unicodedata.normalize("NFKD", text).encode("ascii", "ignore").decode("ascii")
    v = re.sub(r"[^\w\s-]", "", v).strip().lower()
    return re.sub(r"[-\s]+", "-", v)


def slug_github(text):
    """GitHub's heading anchors for rendered Markdown."""
    v = text.strip().lower()
    v = re.sub(r"[^\w\- ]", "", v)
    return v.replace(" ", "-")


def sections(text, slugify, dedupe):
    """Splits a Markdown page into sections.

    Yields dicts: level, heading (plain text), anchor ("" for the page top),
    trail (headings above it, outermost first), body (Markdown).
    """
    fm_title, text = strip_front_matter(text.replace("\r\n", "\n"))
    text = re.sub(r"<!--.*?-->", "", text, flags=re.S)
    used = {}
    out = []
    cur = {"level": 0, "heading": "", "anchor": "", "lines": []}
    stack = []  # (level, heading) of open sections
    fence = None
    for line in text.split("\n"):
        m = FENCE.match(line)
        if m:
            mark = m.group(1)
            if fence is None:
                fence = mark[0] * 3
            elif mark.startswith(fence):
                fence = None
            cur["lines"].append(line)
            continue
        h = HEADING.match(line) if fence is None else None
        if not h:
            cur["lines"].append(line)
            continue
        level, raw = len(h.group(1)), h.group(2)
        anchor = None
        a = ATTR.search(raw)
        if a:
            ids = re.findall(r"#([\w-]+)", a.group(1))
            anchor = ids[0] if ids else None
            raw = raw[: a.start()]
        title = plain(raw)
        if anchor is None:
            anchor = dedupe(used, slugify(title))
        else:
            used[anchor] = used.get(anchor, 0) + 1
        if level > SPLIT_LEVEL:
            cur["lines"].append(line)
            continue
        out.append(cur)
        while stack and stack[-1][0] >= level:
            stack.pop()
        cur = {"level": level, "heading": title, "anchor": anchor,
               "trail": [t for _, t in stack], "lines": []}
        stack.append((level, title))
    out.append(cur)

    page_title = fm_title or next((s["heading"] for s in out if s["level"] == 1), "")
    result = []
    for s in out:
        body = "\n".join(s["lines"]).strip()
        if s["level"] <= 1:
            # The page's intro: what's before the first ## (and the # itself).
            s = dict(s, heading=page_title, anchor="", trail=[])
        if not body:
            continue
        trail = [t for t in s.get("trail", []) if t and t != page_title]
        result.append({"heading": s["heading"] or page_title, "anchor": s["anchor"],
                       "trail": trail, "body": body, "page_title": page_title})
    return result


def dedupe_mkdocs(used, slug):
    """Python-Markdown's toc.unique: foo, foo_1, foo_2, ..."""
    while slug in used or not slug:
        m = re.match(r"^(.*)_([0-9]+)$", slug)
        slug = f"{m.group(1)}_{int(m.group(2)) + 1}" if m else f"{slug}_1"
    used[slug] = 1
    return slug


def dedupe_github(used, slug):
    n = used.get(slug)
    used[slug] = (n or 0) + 1
    return slug if n is None else f"{slug}-{n}"


# --- sources ----------------------------------------------------------------

def page_url(src, path):
    """Canonical URL of a file in a source."""
    if src["kind"] == "mkdocs":
        rel = path[len(src["docs_dir"].rstrip("/")) + 1:]
        rel = rel[: -len(".md")]
        if rel == "index" or rel.endswith("/index"):
            rel = rel[: -len("index")]
        else:
            rel += "/"
        return src["site_url"].rstrip("/") + "/" + rel
    return f"{src['web_url'].rstrip('/')}/blob/{src.get('branch', 'main')}/{path}"


def wanted(src, path):
    inc = any(fnmatch.fnmatchcase(path, g) for g in src["include"])
    exc = any(fnmatch.fnmatchcase(path, g) for g in src.get("exclude", []))
    return inc and not exc


def git(*args, cwd=None):
    return subprocess.run(["git", *args], cwd=cwd, check=True, capture_output=True, text=True).stdout.strip()


def update_checkout(src, root):
    """Shallow, sparse checkout of the source's branch at its latest commit."""
    d = os.path.join(root, "src", src["name"])
    branch = src.get("branch", "main")
    if not os.path.isdir(os.path.join(d, ".git")):
        os.makedirs(os.path.dirname(d), exist_ok=True)
        git("clone", "-q", "--depth", "1", "--filter=blob:none", "--sparse", "--branch", branch, src["repo"], d)
    else:
        git("remote", "set-url", "origin", src["repo"], cwd=d)
        git("fetch", "-q", "--depth", "1", "origin", branch, cwd=d)
        git("reset", "-q", "--hard", "FETCH_HEAD", cwd=d)
    git("sparse-checkout", "set", *src.get("sparse", []), cwd=d)
    return d, git("rev-parse", "HEAD", cwd=d)


def source_files(src, d):
    files = git("ls-files", "-z", cwd=d).split("\0")
    return sorted(p for p in files if p and p.endswith(".md") and wanted(src, p)
                  and os.path.isfile(os.path.join(d, p)))


# --- rdnamcp client ---------------------------------------------------------

class MCP:
    def __init__(self, url, token):
        self.url, self.token, self.id = url, token, 0
        self.rpc("initialize", {"protocolVersion": "2025-06-18", "capabilities": {},
                                "clientInfo": {"name": "docs-index", "version": PARSER_VERSION}})

    def rpc(self, method, params):
        self.id += 1
        body = json.dumps({"jsonrpc": "2.0", "id": self.id, "method": method, "params": params}).encode()
        req = urllib.request.Request(self.url, data=body, method="POST", headers={
            "Content-Type": "application/json", "Accept": "application/json, text/event-stream",
            **({"Authorization": "Bearer " + self.token} if self.token else {})})
        for attempt in range(4):
            try:
                with urllib.request.urlopen(req, timeout=600) as r:
                    out = json.load(r)
                break
            except OSError as e:  # URLError, timeouts, resets: the Jetson may be busy
                if attempt == 3:
                    raise
                print(f"{method}: {e}; retrying", file=sys.stderr)
                time.sleep(2 ** attempt * 5)
        if "error" in out:
            raise RuntimeError(f"{method}: {out['error'].get('message')}")
        return out["result"]

    def call(self, tool, **args):
        res = self.rpc("tools/call", {"name": tool, "arguments": args})
        text = "\n".join(c.get("text", "") for c in res.get("content", []))
        if res.get("isError"):
            raise RuntimeError(f"{tool}: {text}")
        return text


# --- state ------------------------------------------------------------------

def load_state(path, collection):
    try:
        with open(path) as f:
            st = json.load(f)
    except FileNotFoundError:
        st = {}
    if st.get("collection") not in (None, collection):
        sys.exit(f"{path} belongs to collection {st['collection']!r}, not {collection!r}")
    st.setdefault("collection", collection)
    st.setdefault("files", {})
    st.setdefault("sources", {})
    return st


def save_state(path, st):
    tmp = path + ".tmp"
    with open(tmp, "w") as f:
        json.dump(st, f, indent=1, sort_keys=True)
    os.replace(tmp, path)


# --- main -------------------------------------------------------------------

def read_env_file(path):
    """Only the keys this script needs; values are never printed."""
    want = {"RDNAMCP_TOKEN", "RDNAMCP_URL", "BIND_IP"}
    out = {}
    with open(path) as f:
        for line in f:
            k, sep, v = line.strip().partition("=")
            if sep and k in want:
                out[k] = v.strip().strip("'\"")
    return out


def index_page(mcp, coll, src, path, text, commit, dry):
    url = page_url(src, path)
    doc = f"{src['name']}:{path}"
    if src["kind"] == "mkdocs":
        secs = sections(text, slug_mkdocs, dedupe_mkdocs)
    else:
        secs = sections(text, slug_github, dedupe_github)
    if not dry:
        mcp.call("delete_document", collection=coll, field="doc", value=doc)
    passages, seen = 0, set()
    for s in secs:
        surl = url + (f"#{s['anchor']}" if s["anchor"] else "")
        if surl in seen:  # same anchor twice (only possible with explicit ids): keep both
            surl += f"~{len(seen)}"
        seen.add(surl)
        header = " › ".join([src["label"], s["page_title"] or path, *s["trail"]]
                            + ([s["heading"]] if s["anchor"] else []))
        meta = {"url": surl, "page_url": url, "title": s["page_title"] or path, "heading": s["heading"],
                "path": path, "site": src["name"], "repo": src["web_url"], "commit": commit[:12], "doc": doc}
        if dry:
            passages += 1
            continue
        out = mcp.call("index_document", collection=coll, source=surl, text=s["body"], header=header, metadata=meta)
        passages += int(out.rsplit(":", 1)[1].split()[0])
    return passages, len(secs)


def main():
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("config")
    ap.add_argument("--env-file")
    ap.add_argument("--full", action="store_true", help="re-index every page, changed or not")
    ap.add_argument("--dry-run", action="store_true", help="pull and parse, but don't touch the index")
    ap.add_argument("--search", help="query the collection instead of indexing")
    ap.add_argument("-k", type=int, default=5)
    a = ap.parse_args()

    with open(a.config) as f:
        cfg = json.load(f)
    coll = cfg["collection"]
    env = dict(os.environ)
    if a.env_file:
        env = {**read_env_file(a.env_file), **{k: v for k, v in os.environ.items() if v}}
    url = env.get("RDNAMCP_URL") or (f"http://{env['BIND_IP']}:8090/mcp" if env.get("BIND_IP") else "http://127.0.0.1:8090/mcp")
    token = env.get("RDNAMCP_TOKEN", "")

    if a.search:
        print(MCP(url, token).call("search_docs", query=a.search, collection=coll, k=a.k))
        return

    root = os.path.expanduser(env.get("DOCS_INDEX_DIR") or cfg.get("workdir") or f"~/corpus/{coll}")
    os.makedirs(root, exist_ok=True)
    lock = open(os.path.join(root, ".lock"), "w")
    try:
        fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
    except BlockingIOError:
        sys.exit("another docs_index run holds the lock")
    state_path = os.path.join(root, "state.json")
    st = load_state(state_path, coll)
    mcp = None if a.dry_run else MCP(url, token)
    t0 = time.time()
    failed = False
    configured = {s["name"] for s in cfg["sources"]}

    for src in cfg["sources"]:
        name = src["name"]
        try:
            d, commit = update_checkout(src, root)
        except subprocess.CalledProcessError as e:
            print(f"{name}: update failed, leaving its index as it is: {e.stderr.strip()}", file=sys.stderr)
            failed = True
            continue
        changed = removed = 0
        present = set()
        for path in source_files(src, d):
            doc = f"{name}:{path}"
            present.add(doc)
            with open(os.path.join(d, path), "rb") as f:
                raw = f.read()
            try:
                text = raw.decode("utf-8")
            except UnicodeDecodeError:
                continue
            h = hashlib.sha256(f"{PARSER_VERSION}\0{page_url(src, path)}\0".encode() + raw).hexdigest()
            old = st["files"].get(doc)
            if old and old["hash"] == h and not a.full:
                continue
            try:
                passages, nsec = index_page(mcp, coll, src, path, text, commit, a.dry_run)
            except Exception as e:  # keep going; the page is retried next run
                print(f"{doc}: {e}", file=sys.stderr)
                st["files"].pop(doc, None)
                failed = True
                continue
            changed += 1
            if not a.dry_run:
                st["files"][doc] = {"hash": h, "passages": passages, "sections": nsec,
                                    "commit": commit[:12], "url": page_url(src, path)}
                save_state(state_path, st)
        for doc in [k for k in st["files"] if k.startswith(name + ":") and k not in present]:
            if not a.dry_run:
                mcp.call("delete_document", collection=coll, field="doc", value=doc)
                del st["files"][doc]
                save_state(state_path, st)
            removed += 1
        st["sources"][name] = commit
        tot = [v for k, v in st["files"].items() if k.startswith(name + ":")]
        print(f"{name} @ {commit[:12]}: {len(present)} pages, {changed} re-indexed, {removed} removed; "
              f"index holds {len(tot)} pages, {sum(v['sections'] for v in tot)} sections, "
              f"{sum(v['passages'] for v in tot)} passages")

    # A source dropped from the config: remove its pages too.
    for doc in [k for k in st["files"] if k.split(":", 1)[0] not in configured]:
        if not a.dry_run:
            mcp.call("delete_document", collection=coll, field="doc", value=doc)
            del st["files"][doc]
    for name in [n for n in st["sources"] if n not in configured]:
        del st["sources"][name]
    if not a.dry_run:
        save_state(state_path, st)
    total = sum(v["passages"] for v in st["files"].values())
    print(f"{coll}: {total} passages from {len(st['files'])} pages in {time.time() - t0:.0f}s"
          + (" (dry run)" if a.dry_run else ""))
    sys.exit(1 if failed else 0)


if __name__ == "__main__":
    main()
