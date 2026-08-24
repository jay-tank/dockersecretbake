"""A log statement with a small wording change: LT002 (close match, not LT001)."""

import logging

logger = logging.getLogger(__name__)


def handle_login(user_id, ip):
    # Only "logged in" -> "authenticated" changed; everything else matches
    # the stored "User <*> logged in from <*>" template.
    logger.info(f"User {user_id} authenticated from {ip}")
