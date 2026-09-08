import logging
import random


class SamplingFilter(logging.Filter):
    """Drops ~90% of all log records regardless of level."""

    def filter(self, record):
        if random.random() < 0.9:
            return False
        return True
