"""Clean: litellm Router with fallbacks= configured -- library-level fallback."""

from litellm import Router

router = Router(
    model_list=[
        {"model_name": "primary", "litellm_params": {"model": "gpt-4o-mini"}},
        {"model_name": "backup", "litellm_params": {"model": "claude-3-5-sonnet-latest"}},
    ],
    fallbacks=[{"primary": ["backup"]}],
)


def summarize(text):
    response = router.completion(
        model="primary",
        messages=[{"role": "user", "content": text}],
    )
    return response.choices[0].message.content
