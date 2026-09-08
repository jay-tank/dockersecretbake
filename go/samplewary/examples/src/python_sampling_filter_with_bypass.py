import logging
import random


class SamplingFilter(logging.Filter):
    """Drops ~90% of INFO/DEBUG records but always keeps ERROR+."""

    def filter(self, record):
        if record.levelno >= logging.ERROR:
            return True
        if random.random() < 0.9:
            return False
        return True
