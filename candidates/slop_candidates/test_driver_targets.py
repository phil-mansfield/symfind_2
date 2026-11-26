# AI-GENERATED-BEGIN: v=1; task="test comma-separated fiducial subhaloes"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
"""Validate target selection at the command-line boundary."""
import argparse
from pathlib import Path
import unittest
from unittest.mock import patch

import driver


class TestDriverTargets(unittest.TestCase):
    def test_targets(self):
        for value, want in [
            ("12", [12]),
            ("12, 17,20", [12, 17, 20]),
            ("-1", -1),
        ]:
            with self.subTest(value=value):
                # Explicit lists and the all-subhalo sentinel must parse.
                self.assertEqual(driver.parse_subs(value), want)

    def test_invalid(self):
        for value in ["", "12,", "abc", "0", "-2", "-1,12", "12,12"]:
            with self.subTest(value=value):
                # Invalid or repeated indices must fail before initialization.
                with self.assertRaises(argparse.ArgumentTypeError):
                    driver.parse_subs(value)

    def test_default(self):
        with patch.object(driver.wrapper, "load_library"), \
                patch.object(driver, "valid_candidate", return_value=True):
            got = driver.parse_args([]).sub
        want = [12, 17, 20, 25, 26, 37, 39]
        # The default run must use the requested fiducial sample.
        self.assertEqual(got, want)
        saved = Path(__file__).with_name("fiducial_subhaloes.txt").read_text()
        # The saved sample must agree with the executable default.
        self.assertEqual(driver.parse_subs(saved.strip()), want)


if __name__ == "__main__":
    unittest.main()
# AI-GENERATED-END
