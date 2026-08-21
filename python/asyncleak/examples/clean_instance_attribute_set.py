"""Clean: Task is added to a set kept alive as an instance attribute.

This is the standard, documented-safe "background tasks" pattern
recommended by the asyncio docs:
https://docs.python.org/3/library/asyncio-task.html#asyncio.create_task
"""

import asyncio


async def send_notification(user_id: int) -> None:
    await asyncio.sleep(0.1)
    print(f"notified {user_id}")


class NotificationService:
    def __init__(self) -> None:
        self._background_tasks: set[asyncio.Task] = set()

    def notify(self, user_id: int) -> None:
        task = asyncio.create_task(send_notification(user_id))
        self._background_tasks.add(task)
        task.add_done_callback(self._background_tasks.discard)
