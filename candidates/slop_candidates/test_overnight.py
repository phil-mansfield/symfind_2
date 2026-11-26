# AI-GENERATED-BEGIN: v=1; task="test expanded tracking comparison"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
import json
from pathlib import Path
import sys
import tempfile
import unittest

import run_overnight


class TestOvernight(unittest.TestCase):
    def test_status(self):
        for code, incomplete, want in [
            (0, False, "complete"),
            (3, False, "failed"),
            (0, True, "complete_with_reference_errors"),
        ]:
            with self.subTest(code=code, incomplete=incomplete), \
                    tempfile.TemporaryDirectory() as tmp:
                root = Path(tmp)
                reference = root / "reference.txt"
                reference.write_text("Status: INCOMPLETE (1 failed snapshot calls)\n"
                                     if incomplete else "Status: complete\n")
                job = dict(command=[sys.executable, "-c",
                                    "import sys; print('job test'); sys.exit(%d)" % code],
                           cwd=tmp, log=str(root / "run.log"),
                           status=str(root / "status.json"),
                           reference_report=str(reference))
                got = run_overnight.run_job(job)
                state = json.loads(Path(job["status"]).read_text())
                # Completion, child failure and partial reference results
                # must remain distinguishable after the supervisor exits.
                self.assertEqual(got, code)
                self.assertEqual(state["status"], want)
                self.assertEqual(state["exit_code"], code)
                self.assertIn("process_pid", state)
                self.assertIn("finished_utc", state)
                self.assertIn("job test", Path(job["log"]).read_text())


if __name__ == "__main__":
    unittest.main()
# AI-GENERATED-END
