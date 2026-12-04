# AI chat provider setup

The private Python graph service owns all chat credentials. `CHAT_PROVIDER` selects exactly one provider; there is no silent cross-provider fallback. Add keys to the ignored root `.env` or server secret store, never to `web/.env.local`, a browser bundle, or this file. Restart the graph service after changing provider variables. The chat endpoints remain behind `GRAPH_WRITE_TOKEN` and the browser calls only the Next.js route.

## OpenRouter

Default: `CHAT_PROVIDER=openrouter`, `OPENROUTER_API_KEY`, optional `OPENROUTER_CHAT_MODEL=baidu/ernie-5.5-flash-preview:free`. The model must end in `:free`. One pinned free backup is attempted after a non-429 failure. An exhausted account-level free quota stops immediately. No paid model is selected.

## Tinker by Thinking Machines Lab

Create a key in the [Tinker Console](https://tinker.thinkingmachines.ai/) and set `TINKER_API_KEY` in the private environment. Set `CHAT_PROVIDER=tinker` and keep `TINKER_CHAT_MODEL=thinkingmachines/Inkling-2-Mini:peft:65536:free`. The adapter targets the official OpenAI-compatible **evaluation sampling** endpoint through LiteLLM. It accepts only this documented free ID, caps output at 500 tokens, and is disabled when `LAB_ENV=prod`. Tinker says the free tier is rate limited and may require a positive account balance; a key alone does not prove entitlement. Production inference uses a separate waitlisted endpoint and has priced models, so it is not enabled here. No Tinker account or live request has been verified in this repository.

## Groq

Create a key in [Groq Console](https://console.groq.com/keys) for an organization that remains on the **Free plan**. Set `GROQ_API_KEY`, `GROQ_ACCOUNT_TIER=free`, `CHAT_PROVIDER=groq`, and optionally `GROQ_CHAT_MODEL=openai/gpt-oss-20b` (or `openai/gpt-oss-120b`). The tier flag is an operator assertion; Groq publishes the same model IDs for paid accounts, and this code cannot inspect the account's billing tier. Do not set that flag on a Developer or Enterprise account without a separate atomic budget adapter. Groq documents per-model free-plan request and token limits; a 429 returns an unavailable chat answer with no paid fallback. No Groq key or live request has been verified here.

## Operational boundary

Model replies are untrusted study assistance. Indexed-paper answers still require in-range source citations; abstract or title explanations retain their narrower evidence scope. Provider failures never become fabricated replies. Public production requires durable abuse quotas, a budgeted paid-provider path if desired, and provider-specific evaluation before changing the default.
