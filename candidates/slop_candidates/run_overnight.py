# AI-GENERATED-BEGIN: v=1; task="run expanded tracking comparison"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
"""Run a recorded command and persist its PID, completion status and log."""
from datetime import datetime, timezone
import json
import os
from pathlib import Path
import subprocess
import sys


def utc_now():
    return datetime.now(timezone.utc).isoformat()


def write_status(path, status):
    path = Path(path)
    temporary = path.with_suffix(path.suffix + ".tmp")
    temporary.write_text(json.dumps(status, indent=2) + "\n")
    temporary.replace(path)


def run_job(job):
    state = dict(status="starting", started_utc=utc_now(),
                 supervisor_pid=os.getpid(), command=job["command"],
                 cwd=job["cwd"], log=job["log"],
                 selection=job.get("selection", {}))
    write_status(job["status"], state)
    env = os.environ.copy()
    env.update(job.get("environment", {}))
    with Path(job["log"]).open("w", buffering=1) as log:
        print("Command: " + json.dumps(job["command"]), file=log)
        try:
            process = subprocess.Popen(
                job["command"], cwd=job["cwd"], env=env,
                stdin=subprocess.DEVNULL, stdout=log, stderr=subprocess.STDOUT)
            state.update(status="running", process_pid=process.pid)
            write_status(job["status"], state)
            code = process.wait()
            state.update(exit_code=code, finished_utc=utc_now(),
                         status="complete" if code == 0 else "failed")
            reference = job.get("reference_report")
            if code == 0 and reference:
                text = Path(reference).read_text()
                if "Status: INCOMPLETE" in text:
                    state["status"] = "complete_with_reference_errors"
            write_status(job["status"], state)
            return code
        except Exception as error:
            state.update(status="failed", finished_utc=utc_now(),
                         error=repr(error))
            write_status(job["status"], state)
            raise


def main():
    manifest = Path(sys.argv[1] if len(sys.argv) > 1 else "overnight_job.json")
    return run_job(json.loads(manifest.read_text()))


if __name__ == "__main__":
    raise SystemExit(main())
# AI-GENERATED-END
