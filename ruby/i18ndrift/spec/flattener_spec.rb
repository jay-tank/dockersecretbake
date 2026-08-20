require "spec_helper"

RSpec.describe I18nDrift::Flattener do
  it "flattens nested hashes into dotted keys" do
    nested = { "users" => { "show" => { "title" => "Profile" } }, "greeting" => "Hello" }

    expect(described_class.flatten(nested)).to eq(
      "users.show.title" => "Profile",
      "greeting" => "Hello"
    )
  end

  it "treats arrays and non-hash values as leaves" do
    nested = { "list" => [1, 2, 3], "count" => 3, "flag" => true, "nothing" => nil }

    expect(described_class.flatten(nested)).to eq(
      "list" => [1, 2, 3],
      "count" => 3,
      "flag" => true,
      "nothing" => nil
    )
  end

  it "handles an empty hash" do
    expect(described_class.flatten({})).to eq({})
  end
end
