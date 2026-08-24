"""Log statements that trigger LT001 (brand-new/far-drifted templates)."""

import logging

logger = logging.getLogger(__name__)


def handle_login(user_id, ip):
    # Wording changed enough that this no longer resembles anything in the
    # store's login-related template.
    logger.info(f"User {user_id} authenticated via SSO token {ip}")


def handle_new_feature(request_id):
    # A brand-new log statement never captured by the template store at all.
    logger.info(f"Rate limit exceeded for request {request_id}")
