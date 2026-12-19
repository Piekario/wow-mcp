# SPDX-License-Identifier: GPL-3.0-or-later
# Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.
"""Scrub provenance must work with a Windows default text encoding."""
import unittest
from pathlib import Path
from unittest.mock import patch

import check_scrub_fixture


class ScrubFixtureEncodingTest(unittest.TestCase):
    def test_provenance_with_cp1252_default(self):
        read_text = Path.read_text

        def windows_read(path, encoding=None, errors=None):
            return read_text(path, encoding=encoding or "cp1252", errors=errors)

        with patch.object(Path, "read_text", windows_read):
            check_scrub_fixture.check()


if __name__ == "__main__":
    unittest.main()
