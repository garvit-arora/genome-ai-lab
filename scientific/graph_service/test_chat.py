import os
import asyncio
import unittest
from types import SimpleNamespace
from unittest.mock import AsyncMock, patch

from scientific.graph_service.chat import answer_catalog, explain_paper, explain_paper_metadata, expand_search


class PaperChatTest(unittest.IsolatedAsyncioTestCase):
    async def test_free_model_and_citation_gate(self):
        spans = [{"page": 1, "section": "abstract", "text": "Observed source text."}]
        response = SimpleNamespace(choices=[SimpleNamespace(message=SimpleNamespace(content="The source says so [1]."))])
        with patch.dict(os.environ, {"CHAT_PROVIDER": "openrouter", "OPENROUTER_API_KEY": "test-key", "OPENROUTER_CHAT_MODEL": "baidu/ernie-5.5-flash-preview:free"}), patch("scientific.graph_service.chat.litellm.acompletion", new_callable=AsyncMock, return_value=response) as call:
            self.assertEqual(await explain_paper("What is stated?", "Test paper", spans), "The source says so [1].")
            self.assertEqual(call.call_args.kwargs["model"], "openrouter/baidu/ernie-5.5-flash-preview:free")
            response.choices[0].message.content = "Unsupported citation [2]."
            self.assertIsNone(await explain_paper("What is stated?", "Test paper", spans))

    async def test_paid_model_is_rejected_before_dispatch(self):
        with patch.dict(os.environ, {"CHAT_PROVIDER": "openrouter", "OPENROUTER_API_KEY": "test-key", "OPENROUTER_CHAT_MODEL": "paid/model"}), patch("scientific.graph_service.chat.litellm.acompletion", new_callable=AsyncMock) as call:
            self.assertIsNone(await explain_paper("question", "Test", [{"page": 1, "section": "intro", "text": "text"}]))
            call.assert_not_awaited()

    async def test_provider_failure_uses_only_free_backup(self):
        calls = []
        async def provider(**kwargs):
            calls.append(kwargs["model"])
            if kwargs["model"].endswith("ernie-5.5-flash-preview:free"):
                raise TimeoutError("fixture primary failure")
            return SimpleNamespace(choices=[SimpleNamespace(message=SimpleNamespace(content="A Nash equilibrium is a strategy profile where no player gains from changing alone."))])
        with patch.dict(os.environ, {"CHAT_PROVIDER": "openrouter", "OPENROUTER_API_KEY": "test-key", "OPENROUTER_CHAT_MODEL": "baidu/ernie-5.5-flash-preview:free"}), patch("scientific.graph_service.chat.litellm.acompletion", new=provider):
            answer = await answer_catalog("Explain Nash equilibrium", [])
            self.assertIn("strategy profile", answer)
            self.assertEqual(calls, ["openrouter/baidu/ernie-5.5-flash-preview:free", "openrouter/nvidia/nemotron-3.5-lightning:free"])

    async def test_rate_limit_does_not_retry_an_account_limited_key(self):
        class Limited(Exception):
            status_code = 429
        with patch.dict(os.environ, {"CHAT_PROVIDER": "openrouter", "OPENROUTER_API_KEY": "test-key", "OPENROUTER_CHAT_MODEL": "baidu/ernie-5.5-flash-preview:free"}), patch("scientific.graph_service.chat.litellm.acompletion", new_callable=AsyncMock, side_effect=Limited()) as call:
            self.assertIsNone(await answer_catalog("Hello", []))
            self.assertEqual(call.await_count, 1)

    async def test_tinker_free_sampling_is_explicit_and_bounded(self):
        response = SimpleNamespace(choices=[SimpleNamespace(message=SimpleNamespace(content="Hello from Tinker."))])
        settings = {"CHAT_PROVIDER": "tinker", "TINKER_API_KEY": "fixture-key", "TINKER_CHAT_MODEL": "thinkingmachines/Inkling-2-Mini:peft:65536:free", "LAB_ENV": "dev"}
        with patch.dict(os.environ, settings), patch("scientific.graph_service.chat.litellm.acompletion", new_callable=AsyncMock, return_value=response) as call:
            self.assertEqual(await answer_catalog("Hi", []), "Hello from Tinker.")
            kwargs = call.call_args.kwargs
            self.assertEqual(kwargs["model"], "openai/thinkingmachines/Inkling-2-Mini:peft:65536:free")
            self.assertEqual(kwargs["max_completion_tokens"], 1000)
            self.assertEqual(kwargs["api_base"], "https://tinker.thinkingmachines.dev/services/tinker-prod/oai/api/v1")
            os.environ["LAB_ENV"] = "prod"
            self.assertIsNone(await answer_catalog("Hi", []))
            self.assertEqual(call.await_count, 1)
            os.environ["LAB_ENV"] = "dev"
            os.environ["TINKER_CHAT_MODEL"] = "thinkingmachines/Inkling:peft:262144"
            self.assertIsNone(await answer_catalog("Hi", []))
            self.assertEqual(call.await_count, 1)

    async def test_groq_requires_confirmed_free_account(self):
        response = SimpleNamespace(choices=[SimpleNamespace(message=SimpleNamespace(content="Hello from Groq."))])
        settings = {"CHAT_PROVIDER": "groq", "GROQ_API_KEY": "fixture-key", "GROQ_CHAT_MODEL": "openai/gpt-oss-20b", "GROQ_ACCOUNT_TIER": ""}
        with patch.dict(os.environ, settings), patch("scientific.graph_service.chat.litellm.acompletion", new_callable=AsyncMock, return_value=response) as call:
            self.assertIsNone(await answer_catalog("Hi", []))
            call.assert_not_awaited()
            os.environ["GROQ_ACCOUNT_TIER"] = "free"
            self.assertEqual(await answer_catalog("Hi", []), "Hello from Groq.")
            self.assertEqual(call.call_args.kwargs["model"], "groq/openai/gpt-oss-20b")
            self.assertEqual(call.call_args.kwargs["reasoning_effort"], "low")
            self.assertEqual(call.call_args.kwargs["max_completion_tokens"], 2048)
            os.environ["GROQ_CHAT_MODEL"] = "unapproved/paid"
            self.assertIsNone(await answer_catalog("Hi", []))
            self.assertEqual(call.await_count, 1)

    async def test_concurrent_papers_keep_separate_contexts(self):
        async def provider(**kwargs):
            prompt = kwargs["messages"][1]["content"]
            if "Paper: Alpha" in prompt:
                await asyncio.sleep(0.04)
                content = "Alpha explanation [1]."
            else:
                await asyncio.sleep(0.01)
                content = "Beta explanation [1]."
            return SimpleNamespace(choices=[SimpleNamespace(message=SimpleNamespace(content=content))])
        with patch.dict(os.environ, {"OPENROUTER_API_KEY": "test-key", "OPENROUTER_CHAT_MODEL": "baidu/ernie-5.5-flash-preview:free"}), patch("scientific.graph_service.chat.litellm.acompletion", new=provider):
            alpha, beta = await asyncio.gather(
                explain_paper("Explain Alpha", "Alpha", [{"page": 1, "section": "abstract", "text": "Alpha text"}]),
                explain_paper("Explain Beta", "Beta", [{"page": 2, "section": "methods", "text": "Beta text"}]),
            )
            self.assertEqual(alpha, "Alpha explanation [1].")
            self.assertEqual(beta, "Beta explanation [1].")

    async def test_catalog_answer_is_model_based_without_source_content(self):
        response = SimpleNamespace(choices=[SimpleNamespace(message=SimpleNamespace(content="Hello. Pick a paper to explore."))])
        with patch.dict(os.environ, {"OPENROUTER_API_KEY": "test-key", "OPENROUTER_CHAT_MODEL": "baidu/ernie-5.5-flash-preview:free"}), patch("scientific.graph_service.chat.litellm.acompletion", new_callable=AsyncMock, return_value=response) as call:
            self.assertEqual(await answer_catalog("hi", ["Observed paper title"]), "Hello. Pick a paper to explore.")
            self.assertIn("Observed paper title", call.call_args.kwargs["messages"][1]["content"])

    async def test_unindexed_paper_uses_catalog_abstract_without_fake_citations(self):
        response = SimpleNamespace(choices=[SimpleNamespace(message=SimpleNamespace(content="**Idea.** The authors propose a best response map; the full method is not available here."))])
        with patch.dict(os.environ, {"OPENROUTER_API_KEY": "test-key", "OPENROUTER_CHAT_MODEL": "baidu/ernie-5.5-flash-preview:free"}), patch("scientific.graph_service.chat.litellm.acompletion", new_callable=AsyncMock, return_value=response) as call:
            answer = await explain_paper_metadata("Explain", "Asymmetric Nash Seeking", "We study best response maps.")
            self.assertIn("best response map", answer)
            self.assertIn("We study best response maps.", call.call_args.kwargs["messages"][1]["content"])
            self.assertIn("abstract", call.call_args.kwargs["messages"][0]["content"])

    async def test_title_only_paper_refuses_model_speculation(self):
        with patch("scientific.graph_service.chat.litellm.acompletion", new_callable=AsyncMock) as call:
            self.assertIsNone(await explain_paper_metadata("Explain", "Asymmetric Nash Seeking", ""))
            call.assert_not_awaited()

    async def test_one_provider_failure_does_not_fail_another_request(self):
        async def provider(**kwargs):
            prompt = kwargs["messages"][1]["content"]
            await asyncio.sleep(0.01)
            if "Paper: Alpha" in prompt:
                raise TimeoutError("fixture timeout")
            return SimpleNamespace(choices=[SimpleNamespace(message=SimpleNamespace(content="Beta supported [1]."))])
        with patch.dict(os.environ, {"OPENROUTER_API_KEY": "test-key", "OPENROUTER_CHAT_MODEL": "baidu/ernie-5.5-flash-preview:free"}), patch("scientific.graph_service.chat.litellm.acompletion", new=provider):
            failed, passed = await asyncio.gather(
                explain_paper("Explain", "Alpha", [{"page": 1, "section": "abstract", "text": "A"}]),
                explain_paper("Explain", "Beta", [{"page": 1, "section": "abstract", "text": "B"}]),
            )
            self.assertIsNone(failed)
            self.assertEqual(passed, "Beta supported [1].")

    async def test_search_expansion_accepts_only_bounded_phrases(self):
        response = SimpleNamespace(choices=[SimpleNamespace(message=SimpleNamespace(content='["memory efficient attention", "sparse transformer"]'))])
        with patch.dict(os.environ, {"OPENROUTER_API_KEY": "test-key", "OPENROUTER_CHAT_MODEL": "baidu/ernie-5.5-flash-preview:free"}), patch("scientific.graph_service.chat.litellm.acompletion", new_callable=AsyncMock, return_value=response):
            self.assertEqual(await expand_search("lower memory transformers"), ["memory efficient attention", "sparse transformer"])
            response.choices[0].message.content = '["https://example.org/unsafe"]'
            self.assertIsNone(await expand_search("lower memory transformers"))
