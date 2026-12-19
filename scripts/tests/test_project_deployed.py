import os
import pathlib
import subprocess
import tempfile
import unittest

SCRIPT = pathlib.Path(__file__).parents[1] / 'project-deployed.sh'

class ProjectTests(unittest.TestCase):
    def run_case(self, kind, viewer='owner', tag='v1.0.0'):
        with tempfile.TemporaryDirectory() as d:
            p=pathlib.Path(d)
            (p/'gh').write_text('''#!/usr/bin/env python3
import os,sys,json
s=' '.join(sys.argv[1:])
if 'users/' in s: print(os.environ['OWNER_TYPE'])
elif 'projectV2' in s: print(json.dumps({'data':{'user' if os.environ['OWNER_TYPE']=='User' else 'organization':{'projectV2':{'id':'P','number':5,'owner':{'login':'owner'},'fields':{'nodes':[{'id':'F','name':'Status','options':[{'id':'D','name':'Deployed'}]}]}}}}}))
elif 'viewer' in s: print(os.environ['VIEWER'])
elif 'item-list' in s: print('item PullRequest 1')
elif 'pr view' in s: print('abc')
elif 'item-edit' in s: print('EDIT',file=sys.stderr)
''')
            (p/'git').write_text('#!/bin/sh\nexit 0\n')
            for f in p.iterdir(): f.chmod(0o755)
            return subprocess.run(['bash',str(SCRIPT),tag],env={**{k:v for k,v in os.environ.items() if not k.startswith('BASH_FUNC_') and k != 'BASH_ENV'},'PATH':d+':'+os.environ['PATH'],'PROJECT_OWNER':'owner','OWNER_TYPE':kind,'VIEWER':viewer},capture_output=True,text=True)

    def test_user(self): self.assertEqual(self.run_case('User').returncode,0)
    def test_org(self): self.assertEqual(self.run_case('Organization').returncode,0)
    def test_wrong_viewer(self): self.assertNotEqual(self.run_case('User','other').returncode,0)
    def test_invalid_tag(self): self.assertNotEqual(self.run_case('User',tag='v1;echo bad').returncode,0)

if __name__=='__main__': unittest.main()
