"""AT001: raw tool output stored directly into long-term memory, no sanitization."""


def handle_turn(agent_memory, search_tool, user_query):
    tool_result = search_tool.run(user_query)
    agent_memory.save_context({"input": user_query}, {"output": tool_result})
    return tool_result


def handle_web_result(memory_store, http_client, url):
    response = requests.get(url)
    memory_store.add(response.text)
    return response
