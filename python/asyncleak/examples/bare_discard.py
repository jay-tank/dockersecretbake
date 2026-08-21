"""AL001: the Task's return value is completely discarded."""

import asyncio


async def send_notification(user_id: int) -> None:
    await asyncio.sleep(0.1)
    print(f"notified {user_id}")


async def handle_request(user_id: int) -> str:
    # BUG: the Task returned here is never stored anywhere. The event loop
    # only holds a weak reference to it, so it can be garbage collected
    # before send_notification() finishes -- silently, with no error.
    asyncio.create_task(send_notification(user_id))
    return "ok"
