"""Log statements that exactly match every template in template_store.json."""

import logging

logger = logging.getLogger(__name__)


def handle_login(user_id, ip):
    logger.info(f"User {user_id} logged in from {ip}")


def handle_shutdown():
    logger.info("Shutting down gracefully")


def handle_payment(amount, order_id):
    logger.info("Payment of %s processed for order %s" % (amount, order_id))
