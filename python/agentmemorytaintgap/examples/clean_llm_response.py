"""Clean: the LLM's own generated response stored into memory - never flagged."""


def handle_turn(agent_memory, llm, user_query):
    reply = llm.invoke(user_query)
    agent_memory.save_context({"input": user_query}, {"output": reply})
    return reply
