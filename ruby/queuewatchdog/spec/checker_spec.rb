require "spec_helper"

RSpec.describe "QueueWatchdog.check" do
  let(:now) { Time.parse("2026-08-20T12:00:00Z") }

  let(:processes) do
    [
      { id: 1, name: "worker-1", last_heartbeat_at: now - 10 },   # alive
      { id: 2, name: "worker-2", last_heartbeat_at: now - 600 },  # stale (> 300s)
    ]
  end

  def check(claimed_executions, **overrides)
    QueueWatchdog.check(
      processes: overrides.fetch(:processes, processes),
      claimed_executions: claimed_executions,
      now: now,
      stale_after: 300,
      max_duration: 1800
    )
  end

  it "returns no findings when every claim's process is alive and within duration" do
    claimed_executions = [
      { job_id: 1, process_id: 1, created_at: now - 60 },
    ]

    expect(check(claimed_executions)).to eq([])
  end

  it "reports QW001 when the owning process's heartbeat is stale" do
    claimed_executions = [
      { job_id: 2, process_id: 2, created_at: now - 60 },
    ]

    findings = check(claimed_executions)

    expect(findings.size).to eq(1)
    expect(findings.first.code).to eq("QW001")
    expect(findings.first.job_id).to eq(2)
    expect(findings.first.process_id).to eq(2)
    expect(findings.first.message).to include("stale")
  end

  it "reports QW001 when the claim references an unknown process" do
    claimed_executions = [
      { job_id: 3, process_id: 999, created_at: now - 60 },
    ]

    findings = check(claimed_executions)

    expect(findings.size).to eq(1)
    expect(findings.first.code).to eq("QW001")
    expect(findings.first.message).to include("unknown process")
  end

  it "reports QW002 when the process is alive but the claim has been held too long" do
    claimed_executions = [
      { job_id: 4, process_id: 1, created_at: now - 3600 },
    ]

    findings = check(claimed_executions)

    expect(findings.size).to eq(1)
    expect(findings.first.code).to eq("QW002")
    expect(findings.first.job_id).to eq(4)
    expect(findings.first.process_id).to eq(1)
    expect(findings.first.message).to include("claimed for")
  end

  it "reports both QW001 and QW002 findings when both conditions occur across claims" do
    claimed_executions = [
      { job_id: 2, process_id: 2, created_at: now - 60 },    # stale process -> QW001
      { job_id: 4, process_id: 1, created_at: now - 3600 },  # hung -> QW002
      { job_id: 1, process_id: 1, created_at: now - 60 },    # clean
    ]

    findings = check(claimed_executions)

    expect(findings.map(&:code)).to contain_exactly("QW001", "QW002")
    expect(findings.map(&:job_id)).to contain_exactly(2, 4)
  end

  it "does not report QW002 when a claim is both stale-process and long-held (QW001 takes priority)" do
    claimed_executions = [
      { job_id: 5, process_id: 2, created_at: now - 3600 },
    ]

    findings = check(claimed_executions)

    expect(findings.size).to eq(1)
    expect(findings.first.code).to eq("QW001")
  end

  it "is deterministic under `now` injection: identical inputs and now produce identical findings" do
    claimed_executions = [
      { job_id: 2, process_id: 2, created_at: now - 60 },
      { job_id: 4, process_id: 1, created_at: now - 3600 },
    ]

    first_run = check(claimed_executions)
    second_run = check(claimed_executions)

    expect(first_run.map(&:to_h)).to eq(second_run.map(&:to_h))
  end

  it "treats a claim exactly at the stale_after boundary as not stale" do
    claimed_executions = [
      { job_id: 6, process_id: 1, created_at: now - 60 },
    ]
    boundary_processes = [
      { id: 1, name: "worker-1", last_heartbeat_at: now - 300 },
    ]

    findings = check(claimed_executions, processes: boundary_processes)

    expect(findings).to eq([])
  end
end
