import textwrap

from agentmemorytaintgap.scanner import scan_source


def _src(code: str) -> str:
    return textwrap.dedent(code)


def test_flags_tool_output_into_langchain_memory():
    findings = scan_source(
        _src(
            """
            def handle(agent_memory, search_tool, query):
                tool_result = search_tool.run(query)
                agent_memory.save_context({"input": query}, {"output": tool_result})
            """
        )
    )
    assert len(findings) == 1
    assert findings[0].rule == "AT001"
    assert findings[0].severity == "blocker"


def test_flags_http_fetch_into_vector_store_memory():
    findings = scan_source(
        _src(
            """
            def handle(memory_store, url):
                response = requests.get(url)
                memory_store.add(response.text)
            """
        )
    )
    assert len(findings) == 1
    assert findings[0].rule == "AT001"


def test_sanitize_call_short_circuits():
    findings = scan_source(
        _src(
            """
            def handle(agent_memory, search_tool, query):
                tool_result = search_tool.run(query)
                safe_result = sanitize(tool_result)
                agent_memory.save_context({"input": query}, {"output": safe_result})
            """
        )
    )
    assert findings == []


def test_llm_own_response_is_never_flagged():
    findings = scan_source(
        _src(
            """
            def handle(agent_memory, llm, query):
                reply = llm.invoke(query)
                agent_memory.save_context({"input": query}, {"output": reply})
            """
        )
    )
    assert findings == []


def test_ambiguous_param_is_at002_warning():
    findings = scan_source(
        _src(
            """
            def store_note(agent_memory, note):
                agent_memory.save_context({"input": "note"}, {"output": note})
            """
        )
    )
    assert len(findings) == 1
    assert findings[0].rule == "AT002"
    assert findings[0].severity == "warning"


def test_raw_user_input_param_is_at001():
    findings = scan_source(
        _src(
            """
            def handle(agent_memory, user_message):
                agent_memory.save_context({"input": "x"}, {"output": user_message})
            """
        )
    )
    assert len(findings) == 1
    assert findings[0].rule == "AT001"


def test_custom_remember_function_flags_tool_decorated_call():
    findings = scan_source(
        _src(
            """
            @tool
            def web_search(q):
                return fetch(q)

            def handle(query):
                result = web_search(query)
                remember(result)
            """
        )
    )
    assert len(findings) == 1
    assert findings[0].rule == "AT001"


def test_chat_memory_add_user_message_pattern():
    findings = scan_source(
        _src(
            """
            def handle(memory, search_tool, query):
                tool_result = search_tool.invoke(query)
                memory.chat_memory.add_user_message(tool_result)
            """
        )
    )
    assert len(findings) == 1
    assert findings[0].rule == "AT001"


def test_generic_vector_store_requires_memory_hint_in_name():
    # `db` is not a memory-hinted name, so .add(...) here is not recognized
    # as a memory-write call at all -- documented false-negative surface.
    findings = scan_source(
        _src(
            """
            def handle(db, search_tool, query):
                tool_result = search_tool.run(query)
                db.add(tool_result)
            """
        )
    )
    assert findings == []


def test_non_memory_call_is_ignored():
    findings = scan_source(
        _src(
            """
            def handle(logger, search_tool, query):
                tool_result = search_tool.run(query)
                logger.info(tool_result)
            """
        )
    )
    assert findings == []


def test_findings_str_and_json_shape():
    findings = scan_source(
        _src(
            """
            def handle(agent_memory, search_tool, query):
                tool_result = search_tool.run(query)
                agent_memory.save_context({"input": query}, {"output": tool_result})
            """
        ),
        path="example.py",
    )
    finding = findings[0]
    text = str(finding)
    assert "AT001" in text
    assert "example.py" in text
    data = finding.to_dict()
    assert data["rule"] == "AT001"
    assert data["path"] == "example.py"
