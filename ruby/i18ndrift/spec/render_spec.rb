require "spec_helper"

RSpec.describe I18nDrift::Render do
  let(:finding) { I18nDrift::Finding.new(code: "ID001", locale: "fr", key: "greeting", message: "missing") }

  describe ".text" do
    it "reports a clean run" do
      expect(described_class.text([])).to eq("i18ndrift: no missing or blank translation keys found")
    end

    it "lists findings" do
      output = described_class.text([finding])

      expect(output).to include("i18ndrift: 1 finding(s)")
      expect(output).to include("[ID001] missing")
    end
  end

  describe ".json" do
    it "serializes findings" do
      parsed = JSON.parse(described_class.json([finding]))

      expect(parsed["findings"]).to eq(
        [{ "code" => "ID001", "locale" => "fr", "key" => "greeting", "message" => "missing" }]
      )
    end
  end
end
