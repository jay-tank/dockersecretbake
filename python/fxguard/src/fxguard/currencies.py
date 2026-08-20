"""ISO 4217 currency decimal-place exceptions.

Most ISO 4217 currencies use 2 decimal places (a "minor unit" of 1/100th,
e.g. dollars/cents). A small number of currencies are exceptions:

- Zero-decimal currencies have no minor unit at all — the amount is always
  a whole number (e.g. 500 JPY, not 5.00 JPY).
- Three-decimal currencies use a minor unit of 1/1000th.

Code that hardcodes a "divide/multiply by 100" cents conversion, or a
2-decimal-place format/round, silently produces a 100x or 1000x error when
applied to one of these currencies.
"""

# 0 decimal places: the amount has no fractional/minor unit.
ZERO_DECIMAL = frozenset({"JPY", "KRW"})

# 3 decimal places: the minor unit is 1/1000th, not 1/100th.
THREE_DECIMAL = frozenset({"BHD", "KWD", "OMR"})

# All currency codes for which a hardcoded 2-decimal assumption is wrong.
NON_TWO_DECIMAL = ZERO_DECIMAL | THREE_DECIMAL
