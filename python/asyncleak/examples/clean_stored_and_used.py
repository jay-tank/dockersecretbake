"""Clean: Task is stored in a variable and used later (awaited)."""

import asyncio


async def send_notification(user_id: int) -> None:
    await asyncio.sleep(0.1)
    print(f"notified {user_id}")


async def handle_request(user_id: int) -> str:
    task = asyncio.create_task(send_notification(user_id))
    await task
    return "ok"
