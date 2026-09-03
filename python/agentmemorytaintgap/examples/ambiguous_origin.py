"""AT002: memory write whose argument origin can't be confidently traced."""


def store_note(agent_memory, note):
    agent_memory.save_context({"input": "note"}, {"output": note})
