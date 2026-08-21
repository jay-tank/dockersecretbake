"""Clean: Task has an add_done_callback() attached, chained directly."""

import asyncio


async def send_notification(user_id: int) -> None:
    await asyncio.sleep(0.1)
    print(f"notified {user_id}")


def _log_result(task: asyncio.Task) -> None:
    if task.exception() is not None:
        print(f"notification task failed: {task.exception()!r}")


async def handle_request(user_id: int) -> str:
    asyncio.create_task(send_notification(user_id)).add_done_callback(_log_result)
    return "ok"
