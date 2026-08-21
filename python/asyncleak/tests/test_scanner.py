from asyncleak.scanner import scan_source


def codes(source: str) -> list[str]:
    return [f.code for f in scan_source(source)]


def test_bare_create_task_is_al001():
    src = """
import asyncio
async def foo(): pass
async def bar():
    asyncio.create_task(foo())
"""
    assert codes(src) == ["AL001"]


def test_bare_ensure_future_is_al001():
    src = """
import asyncio
async def foo(): pass
async def bar():
    asyncio.ensure_future(foo())
"""
    assert codes(src) == ["AL001"]


def test_direct_import_create_task_is_al001():
    src = """
from asyncio import create_task
async def foo(): pass
async def bar():
    create_task(foo())
"""
    assert codes(src) == ["AL001"]


def test_aliased_module_import_is_al001():
    src = """
import asyncio as aio
async def foo(): pass
async def bar():
    aio.create_task(foo())
"""
    assert codes(src) == ["AL001"]


def test_assigned_but_unused_is_al002():
    src = """
import asyncio
async def foo(): pass
async def bar():
    t = asyncio.create_task(foo())
"""
    assert codes(src) == ["AL002"]


def test_assigned_and_awaited_is_safe():
    src = """
import asyncio
async def foo(): pass
async def bar():
    t = asyncio.create_task(foo())
    await t
"""
    assert codes(src) == []


def test_add_done_callback_chained_is_safe():
    src = """
import asyncio
async def foo(): pass
async def bar():
    asyncio.create_task(foo()).add_done_callback(lambda t: None)
"""
    assert codes(src) == []


def test_stored_as_instance_attribute_is_safe():
    src = """
import asyncio
async def foo(): pass
class C:
    def start(self):
        self.task = asyncio.create_task(foo())
"""
    assert codes(src) == []


def test_added_to_set_argument_is_safe():
    src = """
import asyncio
async def foo(): pass
async def bar():
    tasks = set()
    tasks.add(asyncio.create_task(foo()))
"""
    assert codes(src) == []


def test_returned_is_safe():
    src = """
import asyncio
async def foo(): pass
async def bar():
    return asyncio.create_task(foo())
"""
    assert codes(src) == []


def test_multi_target_assign_unused_is_al002():
    src = """
import asyncio
async def foo(): pass
async def bar():
    a = b = asyncio.create_task(foo())
"""
    assert codes(src) == ["AL002"]


def test_multi_target_assign_used_is_safe():
    src = """
import asyncio
async def foo(): pass
async def bar():
    a = b = asyncio.create_task(foo())
    await a
"""
    assert codes(src) == []


def test_comprehension_unused_is_al002():
    src = """
import asyncio
async def foo(x): pass
async def bar(items):
    tasks = [asyncio.create_task(foo(x)) for x in items]
"""
    assert codes(src) == ["AL002"]


def test_comprehension_used_is_safe():
    src = """
import asyncio
async def foo(x): pass
async def bar(items):
    tasks = [asyncio.create_task(foo(x)) for x in items]
    return tasks
"""
    assert codes(src) == []


def test_comprehension_bare_is_al001():
    src = """
import asyncio
async def foo(x): pass
async def bar(items):
    [asyncio.create_task(foo(x)) for x in items]
"""
    assert codes(src) == ["AL001"]


def test_closure_usage_counts_as_used():
    src = """
import asyncio
async def foo(): pass
async def bar():
    t = asyncio.create_task(foo())
    def inner():
        return t
    return inner
"""
    assert codes(src) == []


def test_reassignment_without_use_is_al002():
    src = """
import asyncio
async def foo(): pass
async def bar():
    t = asyncio.create_task(foo())
    t = None
"""
    assert codes(src) == ["AL002"]


def test_dict_item_assignment_is_safe():
    src = """
import asyncio
async def foo(): pass
async def bar():
    d = {}
    d['t'] = asyncio.create_task(foo())
"""
    assert codes(src) == []


def test_non_task_call_is_ignored():
    src = """
import asyncio
async def bar():
    asyncio.sleep(1)
    some_other.create_task(1)
"""
    assert codes(src) == []


def test_multiple_functions_scoped_independently():
    src = """
import asyncio
async def foo(): pass
async def bad():
    asyncio.create_task(foo())
async def good():
    t = asyncio.create_task(foo())
    await t
"""
    assert codes(src) == ["AL001"]


def test_nested_function_scanned_separately():
    src = """
import asyncio
async def foo(): pass
async def outer():
    async def inner():
        asyncio.create_task(foo())
    return inner
"""
    findings = scan_source(src)
    assert len(findings) == 1
    assert findings[0].code == "AL001"
    assert findings[0].func_name == "inner"
