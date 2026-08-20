"""Realistic safe cases: JPY handled without a /100 division, and USD
handled correctly with /100 (a normal 2-decimal currency, so no bug)."""


def to_display_amount_jpy(amount_minor: int) -> int:
    # JPY has 0 decimal places -- the minor unit IS the display amount.
    return amount_minor


def to_display_amount_usd(amount_minor: int, currency: str) -> float:
    currency = "USD"
    return amount_minor / 100
