"""LF002: try/except present, but the except block just retries the same call
and re-raises -- not a cross-provider fallback."""

import logging

from openai import OpenAI

client = OpenAI()
logger = logging.getLogger(__name__)


def summarize(text):
    try:
        response = client.chat.completions.create(
            model="gpt-4o-mini",
            messages=[{"role": "user", "content": text}],
        )
        return response.choices[0].message.content
    except Exception:
        logger.exception("openai call failed")
        response = client.chat.completions.create(
            model="gpt-4o-mini",
            messages=[{"role": "user", "content": text}],
        )
        return response.choices[0].message.content
