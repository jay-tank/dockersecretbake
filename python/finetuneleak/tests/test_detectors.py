from finetuneleak.detectors import (
    find_api_keys,
    find_credit_cards,
    find_emails,
    find_ssns,
    redact,
    scan_text,
)


def test_luhn_valid_test_card_is_detected():
    # 4111111111111111 is a well-known PUBLIC test Visa number, never a
    # real card number.
    matches = find_credit_cards("card on file: 4111111111111111 thanks")
    assert len(matches) == 1
    assert matches[0].kind == "credit_card"
    assert matches[0].confidence == "high"


def test_luhn_invalid_number_not_detected():
    matches = find_credit_cards("random number 1234567890123456 here")
    assert matches == []


def test_ssn_hyphenated_detected():
    matches = find_ssns("my ssn is 123-45-6789 ok")
    assert len(matches) == 1
    assert matches[0].kind == "ssn"


def test_ssn_bare_nine_digits_detected():
    matches = find_ssns("id number 123456789 for record")
    assert len(matches) == 1
    assert matches[0].kind == "ssn"


def test_email_detected():
    matches = find_emails("contact me at jane.doe@example.com please")
    assert len(matches) == 1
    assert matches[0].value == "jane.doe@example.com"


def test_api_key_prefixes_detected():
    samples = {
        "sk-": "sk-abcdefghijklmnopqrstuvwx",
        "AKIA": "AKIAABCDEFGHIJKL1234",
        "ghp_": "ghp_" + "a" * 36,
        "xoxb": "xoxb-1234567890-abcdefghij",
    }
    for label, value in samples.items():
        matches = find_api_keys(f"token: {value} end")
        assert any(m.kind == "api_key" for m in matches), label


def test_generic_high_entropy_token_is_low_confidence():
    token = "aB3xQ9zM2kLpR7tY4vN8wJ1s"
    matches = find_api_keys(f"secret={token}")
    assert any(
        m.kind == "high_entropy_token" and m.confidence == "low" for m in matches
    )


def test_plain_english_word_not_flagged_as_token():
    matches = find_api_keys("this is a perfectly ordinary sentence with no secrets")
    assert matches == []


def test_redact_never_includes_full_value():
    value = "sk-abcdefghijklmnopqrstuvwx"
    preview = redact(value, "api_key")
    assert value not in preview
    assert "wx" in preview or preview.endswith("'>")


def test_scan_text_combines_all_detectors():
    text = "email jane@example.com and card 4111111111111111"
    matches = scan_text(text)
    kinds = {m.kind for m in matches}
    assert "email" in kinds
    assert "credit_card" in kinds
