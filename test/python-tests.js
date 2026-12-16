const { spawnSync, execFileSync } = require('node:child_process');
const path = require('node:path');
const root = path.resolve(__dirname, '..');
const liveOnly = process.argv.includes('--live-only');
const python = ['python3', 'python'].find(command => spawnSync(command, ['--version'], { stdio: 'ignore' }).status === 0);
if (!python) throw new Error('Python 3 is required for runtime tests');
const suites = liveOnly
  ? [['test/python-sqlite-runtime.py', '--live-only']]
  : [['-m', 'compileall', '-q', 'python'], ['test/python-sqlite-runtime.py']];
for (const args of suites) {
  execFileSync(python, args, { cwd: root, stdio: 'inherit' });
}
