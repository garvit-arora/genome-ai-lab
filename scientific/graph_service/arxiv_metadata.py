"""Bounded, cacheable arXiv Atom abstract lookup for an attached catalog paper."""

import asyncio
import re
import time
from urllib.error import URLError
from urllib.request import HTTPRedirectHandler, Request, build_opener
from xml.etree import ElementTree

_ID = re.compile(r"^[0-9]{4}\.[0-9]{4,5}$")
_ATOM = "{http://www.w3.org/2005/Atom}"
_lock = asyncio.Lock()
_next_request_at = 0.0
_cache: dict[str, tuple[float, str | None]] = {}


class _NoRedirect(HTTPRedirectHandler):
    def redirect_request(self, request, fp, code, msg, headers, newurl):
        return None


def _fetch(arxiv_id: str) -> str | None:
    url = f"https://export.arxiv.org/api/query?id_list={arxiv_id}&max_results=1"
    request = Request(url, headers={"User-Agent": "GenomeAILabsResearchOS/0.1 (research metadata lookup)", "Accept": "application/atom+xml"})
    with build_opener(_NoRedirect).open(request, timeout=8) as response:
        if response.status != 200 or "xml" not in response.headers.get("Content-Type", "").lower():
            return None
        body = response.read(100_001)
    if len(body) > 100_000 or b"<!DOCTYPE" in body.upper() or b"<!ENTITY" in body.upper():
        return None
    root = ElementTree.fromstring(body)
    if root.tag != _ATOM + "feed":
        return None
    entries = root.findall(_ATOM + "entry")
    if len(entries) != 1:
        return None
    entry_id = entries[0].findtext(_ATOM + "id", "").rstrip("/").split("/")[-1]
    if re.sub(r"v[1-9][0-9]*$", "", entry_id) != arxiv_id:
        return None
    summary = " ".join(entries[0].findtext(_ATOM + "summary", "").split())
    return summary if 40 <= len(summary) <= 4000 else None


async def abstract_for(arxiv_id: str) -> str | None:
    """One fixed-host request per ID, serialized at least three seconds apart."""
    global _next_request_at
    if not _ID.fullmatch(arxiv_id):
        return None
    async with _lock:
        cached = _cache.get(arxiv_id)
        if cached and cached[0] > time.monotonic():
            return cached[1]
        delay = _next_request_at - time.monotonic()
        if delay > 0:
            await asyncio.sleep(delay)
        _next_request_at = time.monotonic() + 3.1
        try:
            abstract = await asyncio.to_thread(_fetch, arxiv_id)
        except (OSError, URLError, TimeoutError, ValueError, ElementTree.ParseError):
            abstract = None
        _cache[arxiv_id] = (time.monotonic() + (86400 if abstract else 300), abstract)
        return abstract
