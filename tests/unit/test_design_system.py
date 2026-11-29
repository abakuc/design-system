import io,json,shutil,sys,tarfile,tempfile,unittest,zipfile
from pathlib import Path
sys.path.insert(0,str(Path(__file__).resolve().parents[2]/'scripts'))
from design_system import ROOT,verify,resolve,token_css,read_json
from build import build
from policy import step

class DesignSystemTests(unittest.TestCase):
    def copy(self):
        temp=tempfile.TemporaryDirectory();self.addCleanup(temp.cleanup);root=Path(temp.name)
        for name in ('typography','tokens'):shutil.copytree(ROOT/name,root/name)
        for name in ('package.json','LICENSE'):shutil.copyfile(ROOT/name,root/name)
        return root
    def test_assets_and_roles(self):
        self.assertEqual(len(verify()['assets']),8)
        tokens=read_json(ROOT/'tokens/typography.json')['tokens']
        self.assertIn('Katagami Mono',resolve(tokens,'font-financial'))
        self.assertEqual(resolve(tokens,'font-code'),resolve(tokens,'font-terminal'))
    def test_corrupt_font_fails(self):
        r=self.copy();f=next((r/'typography/katagami/assets').glob('*.woff2'));f.write_bytes(b'bad')
        with self.assertRaisesRegex(ValueError,'digest'):verify(r)
    def test_missing_license_fails(self):
        r=self.copy();(r/'typography/katagami/OFL.txt').unlink()
        with self.assertRaises(FileNotFoundError):verify(r)
    def test_missing_asset_fails(self):
        r=self.copy();next((r/'typography/katagami/assets').glob('*.woff2')).unlink()
        with self.assertRaises(FileNotFoundError):verify(r)
    def test_duplicate_face_fails(self):
        r=self.copy();p=r/'typography/katagami/fonts.lock.json';d=read_json(p);d['assets'][1]=d['assets'][0];p.write_text(json.dumps(d))
        with self.assertRaisesRegex(ValueError,'duplicate'):verify(r)
    def test_wrong_weight_fails(self):
        r=self.copy();p=r/'typography/katagami/fonts.lock.json';d=read_json(p);d['assets'][0]['weight']=[100,1000];p.write_text(json.dumps(d))
        with self.assertRaises(ValueError):verify(r)
    def test_css_drift_fails(self):
        r=self.copy();(r/'typography/fonts.css').write_text('')
        with self.assertRaisesRegex(ValueError,'stale'):verify(r)
    def test_alias_cycles_and_missing_tokens_fail(self):
        for values in ({'a':'var(--b)','b':'var(--a)'},{'a':'var(--missing)'}):
            with self.assertRaises(ValueError):resolve(values,'a')
    def test_duplicate_json_fails(self):
        r=self.copy();p=r/'tokens/typography.json';p.write_text('{"schema_version":1,"schema_version":2}')
        with self.assertRaisesRegex(ValueError,'duplicate'):read_json(p)
    def test_deterministic_relocatable_build(self):
        r=self.copy();a=build(r,r/'a');b=build(r,r/'b');self.assertEqual(a,b)
        css=(r/'a/abakuc.css').read_text();self.assertNotIn('https:',css);self.assertIn('./fonts/',css)
        self.assertEqual((r/'a/checksums.sha256').read_bytes(),(r/'b/checksums.sha256').read_bytes())
        self.assertFalse((r/'a/index.html').exists());self.assertFalse((r/'a/subset-origin.py').exists())
        self.assertLess(sum(f.stat().st_size for f in (r/'a').rglob('*') if f.is_file()),3*1024*1024)
    def test_policy_rejects_wrong_role_and_unbound_release(self):
        original={'selected':'no','role':'interface','family':'sans','pinned':'no'}
        self.assertEqual(step('typography',original,'Select',{'role':'machine','family':'sans','pinned':'yes'}),(original,False))
        state={'stage':'candidate','current':'no','verified':'no','reviewed':'no'}
        self.assertEqual(step('design-system',state,'Admit',{'current':'yes','verified':'yes','reviewed':'no'}),(state,False))
    def test_no_application_dependencies(self):
        p=read_json(ROOT/'package.json');self.assertEqual(p.get('dependencies',{}),{})
        for name in ('postinstall','preinstall','install'):self.assertNotIn(name,p['scripts'])
        for file in (ROOT/'scripts').glob('*.py'):
            self.assertNotRegex(file.read_text(),r'(?:from|import) (?:vinculum|holodeck|alcove|starbase)\b')

    def test_wrong_semantic_alias_fails(self):
        r=self.copy();p=r/'tokens/typography.json';d=read_json(p);d['tokens']['font-interface']='var(--font-mono)';p.write_text(json.dumps(d))
        with self.assertRaisesRegex(ValueError,'unapproved semantic'):token_css(r)
