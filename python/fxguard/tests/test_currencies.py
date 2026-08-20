from fxguard.currencies import NON_TWO_DECIMAL, THREE_DECIMAL, ZERO_DECIMAL


def test_zero_decimal_currencies():
    assert ZERO_DECIMAL == {"JPY", "KRW"}


def test_three_decimal_currencies():
    assert THREE_DECIMAL == {"BHD", "KWD", "OMR"}


def test_non_two_decimal_is_union():
    assert NON_TWO_DECIMAL == ZERO_DECIMAL | THREE_DECIMAL
    assert "USD" not in NON_TWO_DECIMAL
    assert "EUR" not in NON_TWO_DECIMAL
