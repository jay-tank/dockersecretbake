import textwrap

from fxguard.scanner import scan_source


def _dedent(src: str) -> str:
    return textwrap.dedent(src).lstrip("\n")


def test_flags_jpy_amount_divided_by_100():
    src = _dedent(
        """
        def to_major_units(amount_minor, currency):
            if currency == "JPY":
                pass
            return amount_minor / 100
        """
    )
    findings = scan_source(src, filename="example.py")
    assert len(findings) == 1
    f = findings[0]
    assert f.code == "FX001"
    assert f.file == "example.py"
    assert f.line == 4


def test_flags_krw_amount_multiplied_by_100():
    src = _dedent(
        """
        def to_minor_units(amount, currency_code="KRW"):
            return amount * 100
        """
    )
    findings = scan_source(src)
    assert len(findings) == 1
    assert findings[0].code == "FX001"


def test_flags_bhd_three_decimal_currency_with_2dp_format():
    src = _dedent(
        """
        def format_amount(amount):
            currency = "BHD"
            return f"{amount:.2f}"
        """
    )
    findings = scan_source(src)
    assert len(findings) == 1


def test_flags_round_to_2_decimals_with_kwd():
    src = _dedent(
        """
        def display(amount, iso_currency):
            iso_currency = "KWD"
            return round(amount, 2)
        """
    )
    findings = scan_source(src)
    assert len(findings) == 1


def test_no_finding_for_bare_division_by_100_without_currency_signal():
    # Only one signal present (the /100) -- must NOT fire.
    src = _dedent(
        """
        def to_major_units(amount_minor):
            return amount_minor / 100
        """
    )
    findings = scan_source(src)
    assert findings == []


def test_no_finding_for_currency_reference_without_2dp_operation():
    # Only one signal present (the currency code) -- must NOT fire.
    src = _dedent(
        """
        def describe(amount, currency):
            currency = "JPY"
            return f"{amount} {currency}"
        """
    )
    findings = scan_source(src)
    assert findings == []


def test_no_finding_for_usd_with_cents_conversion():
    # 2-decimal-assumption operation present, but currency is a normal
    # 2-decimal currency -- correct code, must not fire.
    src = _dedent(
        """
        def to_major_units(amount_minor, currency):
            currency = "USD"
            return amount_minor / 100
        """
    )
    findings = scan_source(src)
    assert findings == []


def test_no_finding_when_signals_are_in_different_functions():
    # The 2dp operation and the currency signal are each in their own
    # function scope -- neither function alone has both signals.
    src = _dedent(
        """
        def convert(amount_minor):
            return amount_minor / 100

        def label(currency):
            currency = "JPY"
            return currency
        """
    )
    findings = scan_source(src)
    assert findings == []


def test_module_level_code_with_both_signals_is_flagged():
    src = _dedent(
        """
        currency = "JPY"
        total = amount_minor / 100
        """
    )
    findings = scan_source(src)
    assert len(findings) == 1


def test_scan_path_scans_directory_recursively(tmp_path):
    from fxguard.scanner import scan_path

    sub = tmp_path / "pkg"
    sub.mkdir()
    (sub / "bad.py").write_text(
        _dedent(
            """
            def f(amount, currency):
                currency = "JPY"
                return amount / 100
            """
        )
    )
    (sub / "good.py").write_text(
        _dedent(
            """
            def f(amount, currency):
                currency = "USD"
                return amount / 100
            """
        )
    )
    findings = scan_path(str(tmp_path))
    assert len(findings) == 1
    assert findings[0].file.endswith("bad.py")


def test_scan_path_accepts_single_file(tmp_path):
    from fxguard.scanner import scan_path

    f = tmp_path / "one.py"
    f.write_text(
        _dedent(
            """
            def f(amount, currency):
                currency = "KRW"
                return amount * 100
            """
        )
    )
    findings = scan_path(str(f))
    assert len(findings) == 1
