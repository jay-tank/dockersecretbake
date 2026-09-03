"""LF001: an LLM call with no try/except and no Router fallback at all."""

from openai import OpenAI

client = OpenAI()


def summarize(text):
    response = client.chat.completions.create(
        model="gpt-4o-mini",
        messages=[{"role": "user", "content": text}],
    )
    return response.choices[0].message.content
