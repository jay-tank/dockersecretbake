"""AL002: assigned to a local variable that is then never used."""

import asyncio


async def send_notification(user_id: int) -> None:
    await asyncio.sleep(0.1)
    print(f"notified {user_id}")


async def handle_request(user_id: int) -> str:
    # Near-miss: looks safer than a bare call, but `task` is never
    # referenced again in this function body, so nothing keeps the
    # strong reference alive past this statement.
    task = asyncio.create_task(send_notification(user_id))
    return "ok"


async def handle_request_batch(user_ids: list[int]) -> None:
    # Same near-miss, but via a comprehension -- a pattern that some
    # other tools (including ruff's RUF006) do not flag because the
    # call is nested inside a comprehension element rather than being
    # the direct value of a simple assignment.
    tasks = [asyncio.create_task(send_notification(uid)) for uid in user_ids]
