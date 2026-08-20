"""A realistic FX001 bug: a JPY payment amount run through a /100 cents
conversion. JPY has 0 decimal places, so dividing the minor-unit amount by
100 is wrong -- it doesn't have a minor unit at all.
"""


def to_display_amount(amount_minor: int, currency: str) -> float:
    if currency == "JPY":
        pass  # oops, no special-casing actually applied below
    return amount_minor / 100
