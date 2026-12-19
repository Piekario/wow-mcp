import importlib.util
import json
import pathlib
import tempfile
import unittest
from unittest.mock import patch

spec = importlib.util.spec_from_file_location('release', pathlib.Path(__file__).parents[1] / 'release-assets.py')
m = importlib.util.module_from_spec(spec)
spec.loader.exec_module(m)


class ReleaseTests(unittest.TestCase):
    def run_case(self, exists=True, asset=None, failure=False):
        calls = []
        def gh(*args):
            calls.append(args)
            if args[0] == 'api':
                endpoint = args[-1]
                if 'releases?' in endpoint:
                    if failure:
                        raise RuntimeError('denied')
                    return json.dumps([[{'tag_name': 'v1.0.0'}] if exists else []]).encode()
                if '/tags/' in endpoint:
                    return b'{"id":1}'
                if '/1/assets?' in endpoint:
                    return json.dumps([[{'id':2,'name':'file'}] if asset is not None else []]).encode()
                return asset
            return b''
        with tempfile.TemporaryDirectory() as d:
            pathlib.Path(d, 'file').write_bytes(b'correct')
            with patch.object(m, 'gh', gh):
                try:
                    m.publish('owner/repo', 'v1.0.0', d)
                except (RuntimeError, ValueError):
                    return calls, False
        return calls, True

    def test_existing(self):
        calls, ok = self.run_case()
        self.assertTrue(ok)
        self.assertFalse(any(c[:2] == ('release','create') for c in calls))
        self.assertTrue(any(c[:2] == ('release','upload') for c in calls))

    def test_new(self):
        calls, ok = self.run_case(exists=False)
        self.assertTrue(ok)
        self.assertTrue(any(c[:2] == ('release','create') for c in calls))

    def test_identical(self):
        calls, ok = self.run_case(asset=b'correct')
        self.assertTrue(ok)
        self.assertFalse(any(c[:2] == ('release','upload') for c in calls))

    def test_conflict(self):
        calls, ok = self.run_case(asset=b'wrong')
        self.assertFalse(ok)
        self.assertFalse(any(c[:2] == ('release','upload') for c in calls))

    def test_lookup_failure(self):
        calls, ok = self.run_case(failure=True)
        self.assertFalse(ok)
        self.assertFalse(any(c[0] == 'release' for c in calls))

    def test_retry_has_no_npm(self):
        workflow = (pathlib.Path(__file__).parents[2] / '.github/workflows/release-github-retry.yml').read_text()
        self.assertNotIn('npm-publish.sh', workflow)
        self.assertNotIn('make dist', workflow)
        self.assertIn('source_run', workflow)

if __name__ == '__main__':
    unittest.main()
