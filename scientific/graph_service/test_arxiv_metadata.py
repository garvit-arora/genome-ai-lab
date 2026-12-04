import asyncio
import unittest
from unittest.mock import patch

from scientific.graph_service import arxiv_metadata


class ArxivMetadataTest(unittest.IsolatedAsyncioTestCase):
    async def asyncSetUp(self):
        arxiv_metadata._cache.clear()
        arxiv_metadata._next_request_at = 0.0

    async def test_accepts_matching_atom_abstract_and_caches(self):
        body = (b'<feed xmlns="http://www.w3.org/2005/Atom"><entry>'
                b'<id>http://arxiv.org/abs/2612.00969v1</id>'
                b'<summary>WorldLifter uses physical simulation to control generated robot videos from one image.</summary>'
                b'</entry></feed>')
        class Response:
            status = 200
            headers = {"Content-Type": "application/atom+xml"}
            def __enter__(self): return self
            def __exit__(self, *_): return None
            def read(self, _): return body
        class Opener:
            def open(self, request, timeout):
                self.url = request.full_url
                return Response()
        opener = Opener()
        with patch.object(arxiv_metadata, "build_opener", return_value=opener) as call:
            first = await arxiv_metadata.abstract_for("2612.00969")
            second = await arxiv_metadata.abstract_for("2612.00969")
        self.assertEqual(first, second)
        self.assertIn("physical simulation", first)
        self.assertEqual(call.call_count, 1)
        self.assertIn("id_list=2612.00969", opener.url)

    async def test_rejects_wrong_id_dtd_and_invalid_id(self):
        self.assertIsNone(await arxiv_metadata.abstract_for("https://169.254.169.254/"))
        self.assertIsNone(await arxiv_metadata.abstract_for("2612.00969v1"))
        class Response:
            status = 200
            headers = {"Content-Type": "application/atom+xml"}
            def __enter__(self): return self
            def __exit__(self, *_): return None
            def read(self, _):
                return (b'<feed xmlns="http://www.w3.org/2005/Atom"><entry>'
                        b'<id>http://arxiv.org/abs/2612.00001</id>'
                        b'<summary>Another paper has a long enough summary to pass the length check.</summary>'
                        b'</entry></feed>')
        class Opener:
            def open(self, request, timeout): return Response()
        with patch.object(arxiv_metadata, "build_opener", return_value=Opener()):
            self.assertIsNone(await arxiv_metadata.abstract_for("2612.00969"))


if __name__ == "__main__":
    unittest.main()
