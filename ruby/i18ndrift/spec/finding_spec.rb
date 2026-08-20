require "spec_helper"

RSpec.describe I18nDrift::Finding do
  it "converts to a plain hash" do
    finding = described_class.new(code: "ID001", locale: "fr", key: "greeting", message: "missing")

    expect(finding.to_h).to eq(
      code: "ID001",
      locale: "fr",
      key: "greeting",
      message: "missing"
    )
  end
end
