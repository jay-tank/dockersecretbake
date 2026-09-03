import textwrap

from llmfallbackgap.scanner import LF001, LF002, scan_source


def _src(code: str) -> str:
    return textwrap.dedent(code)


def test_bare_call_no_try_except_is_lf001():
    findings = scan_source(
        _src(
            """
            from openai import OpenAI
            client = OpenAI()

            def go(text):
                return client.chat.completions.create(
                    model="gpt-4o-mini",
                    messages=[{"role": "user", "content": text}],
                )
            """
        )
    )
    assert len(findings) == 1
    assert findings[0].rule == LF001


def test_non_llm_call_is_ignored():
    findings = scan_source(
        _src(
            """
            def go():
                return requests.get("https://example.com")
            """
        )
    )
    assert findings == []


def test_call_without_anchor_kwarg_is_ignored():
    findings = scan_source(
        _src(
            """
            client.chat.completions.create()
            """
        )
    )
    assert findings == []


def test_try_except_different_provider_is_clean():
    findings = scan_source(
        _src(
            """
            import anthropic
            from openai import OpenAI

            openai_client = OpenAI()
            anthropic_client = anthropic.Anthropic()

            def go(text):
                try:
                    return openai_client.chat.completions.create(
                        model="gpt-4o-mini",
                        messages=[{"role": "user", "content": text}],
                    )
                except Exception:
                    return anthropic_client.messages.create(
                        model="claude-3-5-sonnet-latest",
                        messages=[{"role": "user", "content": text}],
                    )
            """
        )
    )
    assert findings == []


def test_try_except_same_client_same_model_is_lf002():
    findings = scan_source(
        _src(
            """
            client.chat.completions.create(
                model="gpt-4o-mini",
                messages=[{"role": "user", "content": "hi"}],
            )
            """
        )
    )
    # not wrapped -> LF001, sanity check the unwrapped baseline
    assert len(findings) == 1
    assert findings[0].rule == LF001

    findings2 = scan_source(
        _src(
            """
            def go(text):
                try:
                    return client.chat.completions.create(
                        model="gpt-4o-mini",
                        messages=[{"role": "user", "content": text}],
                    )
                except Exception:
                    logger.exception("failed")
                    return client.chat.completions.create(
                        model="gpt-4o-mini",
                        messages=[{"role": "user", "content": text}],
                    )
            """
        )
    )
    assert len(findings2) == 1
    assert findings2[0].rule == LF002


def test_try_except_same_client_different_model_literal_is_clean():
    findings = scan_source(
        _src(
            """
            def go(text):
                try:
                    return client.chat.completions.create(
                        model="gpt-4o-mini",
                        messages=[{"role": "user", "content": text}],
                    )
                except Exception:
                    return client.chat.completions.create(
                        model="claude-3-5-sonnet-latest",
                        messages=[{"role": "user", "content": text}],
                    )
            """
        )
    )
    assert findings == []


def test_try_except_log_and_reraise_only_is_lf002():
    findings = scan_source(
        _src(
            """
            def go(text):
                try:
                    return client.chat.completions.create(
                        model="gpt-4o-mini",
                        messages=[{"role": "user", "content": text}],
                    )
                except Exception:
                    logger.exception("failed")
                    raise
            """
        )
    )
    assert len(findings) == 1
    assert findings[0].rule == LF002


def test_litellm_router_with_fallbacks_is_clean():
    findings = scan_source(
        _src(
            """
            from litellm import Router

            router = Router(
                model_list=[{"model_name": "p", "litellm_params": {"model": "gpt-4o-mini"}}],
                fallbacks=[{"p": ["backup"]}],
            )

            def go(text):
                return router.completion(
                    model="p",
                    messages=[{"role": "user", "content": text}],
                )
            """
        )
    )
    assert findings == []


def test_router_without_fallbacks_kwarg_still_flags_lf001():
    findings = scan_source(
        _src(
            """
            from litellm import Router

            router = Router(
                model_list=[{"model_name": "p", "litellm_params": {"model": "gpt-4o-mini"}}],
            )

            def go(text):
                return router.completion(
                    model="p",
                    messages=[{"role": "user", "content": text}],
                )
            """
        )
    )
    assert len(findings) == 1
    assert findings[0].rule == LF001


def test_litellm_module_level_completion_call_no_fallback_is_lf001():
    findings = scan_source(
        _src(
            """
            import litellm

            def go(text):
                return litellm.completion(
                    model="gpt-4o-mini",
                    messages=[{"role": "user", "content": text}],
                )
            """
        )
    )
    assert len(findings) == 1
    assert findings[0].rule == LF001


def test_anthropic_call_no_fallback_is_lf001():
    findings = scan_source(
        _src(
            """
            import anthropic
            client = anthropic.Anthropic()

            def go(text):
                return client.messages.create(
                    model="claude-3-5-sonnet-latest",
                    max_tokens=100,
                    messages=[{"role": "user", "content": text}],
                )
            """
        )
    )
    assert len(findings) == 1
    assert findings[0].rule == LF001


def test_google_generate_content_no_fallback_is_lf001():
    findings = scan_source(
        _src(
            """
            def go(model, text):
                return model.generate_content(contents=text)
            """
        )
    )
    assert len(findings) == 1
    assert findings[0].rule == LF001


def test_inline_ignore_suppresses_finding():
    findings = scan_source(
        _src(
            """
            def go(text):
                return client.chat.completions.create(  # llmfallbackgap: ignore
                    model="gpt-4o-mini",
                    messages=[{"role": "user", "content": text}],
                )
            """
        )
    )
    assert findings == []


def test_noqa_targeted_rule_suppresses_finding():
    findings = scan_source(
        _src(
            """
            def go(text):
                return client.chat.completions.create(  # noqa: LF001
                    model="gpt-4o-mini",
                    messages=[{"role": "user", "content": text}],
                )
            """
        )
    )
    assert findings == []


def test_try_except_in_unrelated_finally_block_does_not_hide_lf001():
    findings = scan_source(
        _src(
            """
            def go(text):
                try:
                    setup()
                finally:
                    pass
                return client.chat.completions.create(
                    model="gpt-4o-mini",
                    messages=[{"role": "user", "content": text}],
                )
            """
        )
    )
    assert len(findings) == 1
    assert findings[0].rule == LF001
