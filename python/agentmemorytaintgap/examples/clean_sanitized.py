"""Clean: same tool-output-into-memory pattern, but sanitized first."""


def handle_turn(agent_memory, search_tool, user_query):
    tool_result = search_tool.run(user_query)
    safe_result = sanitize(tool_result)
    agent_memory.save_context({"input": user_query}, {"output": safe_result})
    return safe_result
