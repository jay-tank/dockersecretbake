require "spec_helper"
require "tmpdir"
require "fileutils"

RSpec.describe Rotorunbook::Checker do
  describe "env var check" do
    it "flags an env var not present in the manifest" do
      text = "Export `$LEGACY_TOKEN` before running the script."
      findings = described_class.new(text, manifest: { "env_vars" => ["DB_HOST"] }).call

      expect(findings.map(&:code)).to eq(["RR001"])
      expect(findings.first.subject).to eq("LEGACY_TOKEN")
    end

    it "does not flag a known env var" do
      text = "Export `$DB_HOST` before running the script."
      findings = described_class.new(text, manifest: { "env_vars" => ["DB_HOST"] }).call

      expect(findings).to be_empty
    end

    it "is skipped entirely when env_vars is absent from the manifest" do
      text = "Export `$WHATEVER_VAR` before running."
      findings = described_class.new(text, manifest: {}).call

      expect(findings).to be_empty
    end
  end

  describe "file path check" do
    it "flags a referenced file that does not exist under repo_root" do
      Dir.mktmpdir do |root|
        text = "Edit `config/missing.yml` then restart."
        findings = described_class.new(text, manifest: { "repo_root" => root }).call

        expect(findings.map(&:code)).to eq(["RR002"])
        expect(findings.first.subject).to eq("config/missing.yml")
      end
    end

    it "does not flag a file that exists under repo_root" do
      Dir.mktmpdir do |root|
        FileUtils.mkdir_p(File.join(root, "config"))
        File.write(File.join(root, "config", "database.yml"), "")

        text = "Edit `config/database.yml` then restart."
        findings = described_class.new(text, manifest: { "repo_root" => root }).call

        expect(findings).to be_empty
      end
    end
  end

  describe "stale CLI flag check" do
    it "flags a command using a flag marked stale for that tool" do
      text = <<~MD
        ```bash
        aws s3 ls --endpoint-url http://old
        ```
      MD

      manifest = { "tools" => { "aws" => { "stale_flags" => ["--endpoint-url"] } } }
      findings = described_class.new(text, manifest: manifest).call

      expect(findings.map(&:code)).to eq(["RR003"])
      expect(findings.first.subject).to eq("aws --endpoint-url")
    end

    it "does not flag a command with no stale flags" do
      text = <<~MD
        ```bash
        aws s3 ls
        ```
      MD

      manifest = { "tools" => { "aws" => { "stale_flags" => ["--endpoint-url"] } } }
      findings = described_class.new(text, manifest: manifest).call

      expect(findings).to be_empty
    end

    it "ignores tools not present in the manifest" do
      text = <<~MD
        ```bash
        kubectl get pods --old-flag
        ```
      MD

      manifest = { "tools" => { "aws" => { "stale_flags" => ["--endpoint-url"] } } }
      findings = described_class.new(text, manifest: manifest).call

      expect(findings).to be_empty
    end
  end

  it "combines all checks and sorts findings by line" do
    Dir.mktmpdir do |root|
      text = <<~MD
        Export `$LEGACY_TOKEN`.

        ```bash
        aws s3 ls --endpoint-url http://old
        ```

        Edit `config/missing.yml`.
      MD

      manifest = {
        "env_vars" => ["DB_HOST"],
        "repo_root" => root,
        "tools" => { "aws" => { "stale_flags" => ["--endpoint-url"] } }
      }

      findings = described_class.new(text, manifest: manifest).call

      expect(findings.map(&:code)).to eq(%w[RR001 RR003 RR002])
      expect(findings.map(&:line)).to eq(findings.map(&:line).sort)
    end
  end
end
