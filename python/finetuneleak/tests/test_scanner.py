import json

import pytest

from finetuneleak.scanner import (
    DatasetFormatError,
    FL001,
    FL002,
    scan_csv_text,
    scan_jsonl_text,
)


def _jsonl_line(content: str) -> str:
    return json.dumps(
        {
            "messages": [
                {"role": "system", "content": "You are a helpful assistant."},
                {"role": "user", "content": "Hello"},
                {"role": "assistant", "content": content},
            ]
        }
    )


def test_scan_jsonl_clean_produces_no_findings():
    line = _jsonl_line("The weather today is sunny with a light breeze.")
    findings = scan_jsonl_text(line)
    assert findings == []


def test_scan_jsonl_credit_card_is_fl001():
    line = _jsonl_line("Here is my card: 4111111111111111")
    findings = scan_jsonl_text(line)
    assert len(findings) == 1
    assert findings[0].code == FL001
    assert findings[0].severity == "blocker"
    assert findings[0].field == "messages[2].content"


def test_scan_jsonl_api_key_is_fl001():
    line = _jsonl_line("use this key sk-abcdefghijklmnopqrstuvwx to call the api")
    findings = scan_jsonl_text(line)
    assert any(f.code == FL001 and f.kind == "api_key" for f in findings)


def test_scan_jsonl_ssn_is_fl002():
    line = _jsonl_line("my ssn is 123-45-6789")
    findings = scan_jsonl_text(line)
    assert len(findings) == 1
    assert findings[0].code == FL002
    assert findings[0].severity == "warning"


def test_scan_jsonl_email_is_fl002():
    line = _jsonl_line("reach me at jane.doe@example.com")
    findings = scan_jsonl_text(line)
    assert len(findings) == 1
    assert findings[0].code == FL002


def test_scan_jsonl_line_numbers_are_one_based_and_correct():
    lines = "\n".join(
        [
            _jsonl_line("clean line one"),
            _jsonl_line("card here 4111111111111111"),
        ]
    )
    findings = scan_jsonl_text(lines)
    assert len(findings) == 1
    assert findings[0].line == 2


def test_scan_jsonl_never_leaks_full_secret_in_redacted_field():
    secret = "4111111111111111"
    line = _jsonl_line(f"card: {secret}")
    findings = scan_jsonl_text(line)
    assert secret not in findings[0].redacted


def test_scan_jsonl_invalid_json_raises_dataset_format_error():
    with pytest.raises(DatasetFormatError):
        scan_jsonl_text("{not valid json")


def test_scan_jsonl_missing_messages_key_raises():
    with pytest.raises(DatasetFormatError):
        scan_jsonl_text(json.dumps({"foo": "bar"}))


def test_scan_jsonl_skips_blank_lines():
    lines = "\n\n" + _jsonl_line("clean") + "\n\n"
    findings = scan_jsonl_text(lines)
    assert findings == []


def test_scan_csv_clean():
    csv_content = "id,text\n1,nothing sensitive here\n"
    findings = scan_csv_text(csv_content, "text")
    assert findings == []


def test_scan_csv_detects_email_and_row_number():
    csv_content = "id,text\n1,clean row\n2,contact jane@example.com now\n"
    findings = scan_csv_text(csv_content, "text")
    assert len(findings) == 1
    assert findings[0].line == 3  # header=1, row1=2, row2=3
    assert findings[0].field == "text"


def test_scan_csv_missing_column_raises():
    csv_content = "id,body\n1,hello\n"
    with pytest.raises(DatasetFormatError):
        scan_csv_text(csv_content, "text")
