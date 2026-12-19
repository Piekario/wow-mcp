import json
import os
import pathlib
import subprocess
import tempfile
import unittest

SCRIPT = pathlib.Path(__file__).parents[1] / 'project-deployed.sh'
FAKE_GH = '''#!/usr/bin/env python3
import json,os,subprocess,sys
from pathlib import Path
args=sys.argv[1:]; s=' '.join(args)
if 'users/' in s: print(os.environ['OWNER_TYPE'])
elif 'projectV2(number:' in s: print(json.dumps({'data':{'user' if os.environ['OWNER_TYPE']=='User' else 'organization':{'projectV2':{'id':'P','number':5,'owner':{'login':os.environ.get('PROJECT_LOGIN','owner')},'fields':{'nodes':[{'id':'F','name':'Status','options':[{'id':'D','name':'Deployed'}]}]}}}}}))
elif 'viewer' in s: print(os.environ['VIEWER'])
elif 'items(first:' in s:
    rows=json.loads(Path(os.environ['ITEMS']).read_text())['items']
    more=False
    if os.environ.get('PAGINATE')=='true':
        more='cursor=next' not in args
        rows=rows[:1] if more else rows[1:]
    nodes=[{'id':i['id'],'fieldValueByName':{'name':i['status']},'content':{'__typename':i['content']['type'],'number':i['content']['number'],'repository':{'nameWithOwner':i['content']['repository']}}} for i in rows]
    print(json.dumps({'data':{'node':{'items':{'nodes':nodes,'pageInfo':{'hasNextPage':more,'endCursor':'next'}}}}}))
elif any('/pulls/' in a for a in args):
    number=next(a for a in args if '/pulls/' in a).rsplit('/',1)[1]
    value={'1':'included','2':'excluded','3':''}[number]
    if value: print(value)
elif 'closedByPullRequestsReferences' in s:
    number=next(a for a in args if a.startswith('number=')).split('=')[1]
    refs={'10':[1],'11':[2],'12':[3],'13':[2,1],'14':[]}[number]
    nodes=[{'repository':{'nameWithOwner':'Piekario/wow-mcp'},'mergeCommit':{'oid':{1:'included',2:'excluded',3:None}[n]}} for n in refs]
    print(json.dumps({'data':{'repository':{'issue':{'closedByPullRequestsReferences':{'nodes':nodes,'pageInfo':{'hasNextPage':False}}}}}}))
elif 'updateProjectV2ItemFieldValue' in s:
    assert 'project=P' in args and 'field=F' in args and 'option=D' in args
    with open(os.environ['EDITS'],'a') as f: f.write(next(a for a in args if a.startswith('item=')).split('=',1)[1]+'\\n')
else: sys.exit('unexpected gh invocation: '+s)
'''
FAKE_GIT = '''#!/usr/bin/env python3
import sys
args=sys.argv[1:]
if args[:2]==['rev-parse','--verify']: sys.exit(0)
if args[:2]==['merge-base','--is-ancestor']: sys.exit(0 if args[2]=='included' else 1)
sys.exit(2)
'''


def item(id, number=1, status='Done', repo='Piekario/wow-mcp', kind='PullRequest'):
    return {'id': id, 'status': status, 'content': {'repository': repo, 'type': kind, 'number': number}}


class ProjectTests(unittest.TestCase):
    def run_case(self, kind='User', viewer='owner', tag='v1.0.0', items=None, login='owner', paginate=False):
        with tempfile.TemporaryDirectory() as d:
            p = pathlib.Path(d)
            (p/'gh').write_text(FAKE_GH)
            (p/'git').write_text(FAKE_GIT)
            for name in ['gh', 'git']:
                (p/name).chmod(0o755)
            (p/'items.json').write_text(json.dumps({'items': items if items is not None else [item('included-pr')]}))
            env = {k: v for k, v in os.environ.items() if not k.startswith('BASH_FUNC_') and k != 'BASH_ENV'}
            env.update(PATH=d+':'+os.environ['PATH'], PROJECT_OWNER='owner', PROJECT_NUMBER='5',
                       GITHUB_REPOSITORY='Piekario/wow-mcp', OWNER_TYPE=kind, VIEWER=viewer,
                       ITEMS=str(p/'items.json'), EDITS=str(p/'edits'), PROJECT_LOGIN=login, PAGINATE='true' if paginate else 'false')
            result = subprocess.run(['bash', str(SCRIPT), tag], env=env, capture_output=True, text=True)
            edits = (p/'edits').read_text().splitlines() if (p/'edits').exists() else []
            return result, edits

    def assert_case(self, expected, **kwargs):
        result, edits = self.run_case(**kwargs)
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(edits, expected)

    def test_user(self): self.assert_case(['included-pr'])
    def test_org(self): self.assert_case(['included-pr'], kind='Organization')

    def test_reject_owner_mismatch(self):
        result, edits = self.run_case(login='other')
        self.assertNotEqual(result.returncode, 0)
        self.assertEqual(edits, [])

    def test_wrong_viewer(self):
        result, edits = self.run_case(viewer='other')
        self.assertNotEqual(result.returncode, 0)
        self.assertEqual(edits, [])

    def test_invalid_tag(self):
        result, edits = self.run_case(tag='v1;echo bad')
        self.assertNotEqual(result.returncode, 0)
        self.assertEqual(edits, [])

    def test_status_and_repository_boundaries(self):
        self.assert_case(['done-local'], items=[item('done-local'), item('todo-local', status='Todo'),
                         item('deployed-local', status='Deployed'), item('done-foreign', repo='other/repo')])

    def test_ancestry_and_unmerged(self):
        self.assert_case(['ancestor'], items=[item('ancestor'), item('not-ancestor', 2), item('unmerged', 3)])

    def test_issues_closed_by_release_prs(self):
        self.assert_case(['included-issue', 'mixed-issue'], items=[
            item('included-issue', 10, kind='Issue'), item('excluded-issue', 11, kind='Issue'),
            item('unmerged-issue', 12, kind='Issue'), item('mixed-issue', 13, kind='Issue'),
            item('no-closing-pr', 14, kind='Issue')])

    def test_pagination(self):
        self.assert_case(['first','second'], items=[item('first'),item('second')], paginate=True)

    def test_exclusions_do_not_edit(self):
        self.assert_case([], items=[item('foreign', repo='other/repo'), item('todo', status='Todo'),
                                   item('unmerged', 3), item('future', 2)])

if __name__ == '__main__':
    unittest.main()
