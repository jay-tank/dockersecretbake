require "spec_helper"

RSpec.describe Rotorunbook::Parser do
  it "extracts commands only from fenced shell code blocks" do
    text = <<~MD
      Run this:

      ```bash
      aws s3 ls --endpoint-url http://old
      ```

      Not a command: `echo hi`
    MD

    parsed = described_class.call(text)

    expect(parsed.commands.size).to eq(1)
    expect(parsed.commands.first.command).to eq("aws")
    expect(parsed.commands.first.flags).to include("--endpoint-url")
  end

  it "extracts env var references from anywhere in the text" do
    text = <<~MD
      Set `$DB_HOST` and use ${DB_PASSWORD} in the script.
    MD

    parsed = described_class.call(text)
    names = parsed.env_vars.map(&:name)

    expect(names).to include("DB_HOST", "DB_PASSWORD")
  end

  it "extracts backtick-quoted file paths" do
    text = <<~MD
      Edit `config/database.yml` then restart.
    MD

    parsed = described_class.call(text)

    expect(parsed.file_paths.map(&:path)).to eq(["config/database.yml"])
  end

  it "skips leading env assignments when extracting the command name" do
    text = <<~MD
      ```sh
      DEBUG=1 rake db:migrate
      ```
    MD

    parsed = described_class.call(text)

    expect(parsed.commands.first.command).to eq("rake")
  end
end
