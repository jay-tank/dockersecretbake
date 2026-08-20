require "spec_helper"

RSpec.describe Rotorunbook::Finding do
  it "converts to a plain hash" do
    finding = described_class.new(code: "RR001", line: 3, subject: "FOO", message: "msg")

    expect(finding.to_h).to eq(code: "RR001", line: 3, subject: "FOO", message: "msg")
  end
end
