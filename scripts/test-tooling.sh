#!/bin/sh
# Hermetic tooling checks: no Docker daemon, provider, or application needed.
set -eu
python3 - <<'PY'
import os
from pathlib import Path
import shutil
import subprocess
import tempfile
import unittest

ROOT = Path.cwd()

class Tooling(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory(prefix='attendance-tooling-')
        self.addCleanup(self.tmp.cleanup)
        self.root = Path(self.tmp.name)
        self.bin = self.root / 'bin'
        self.bin.mkdir()
        self.log = self.root / 'calls'
        self.env = dict(os.environ, PATH=str(self.bin)+':'+os.environ['PATH'],
                        CALLS=str(self.log), GIT_CONFIG_NOSYSTEM='1',
                        GIT_CONFIG_GLOBAL=str(self.root/'global'),
                        GIT_CONFIG_COUNT='0')
        for name in ('go', 'docker', 'gofmt', 'make'):
            self.stub(name, '''printf '%s\\n' "$(basename "$0") $*" >> "$CALLS"
case "$*" in
  version) echo "go version ${TEST_GO_VERSION:-go1.26.4} linux/arm64" ;;
  '-l '*) printf '%s' "${UNFORMATTED:-}" ;;
esac
exit "${STUB_EXIT:-0}"
''')
        # Use the real make for dispatch, while the hook sees the stub.
        self.make = shutil.which('make')

    def stub(self, name, body):
        file = self.bin/name
        file.write_text('#!/bin/sh\n'+body)
        file.chmod(0o755)

    def run_command(self, args, cwd=None, code=0, env=None):
        result = subprocess.run(args, cwd=cwd or ROOT, env=env or self.env,
                                text=True, capture_output=True)
        self.assertEqual(result.returncode, code, result.stdout+result.stderr)
        return result

    def dispatch(self, *args, code=0, env=None):
        return self.run_command([self.make, '--no-print-directory', '-s', *args], code=code, env=env)

    def calls(self):
        return self.log.read_text().splitlines() if self.log.exists() else []

    def test_test_dispatch(self):
        result = self.dispatch('test')
        self.assertEqual((result.stdout, result.stderr), ('', ''))
        self.assertEqual(self.calls(), ['go test -short -count=1 ./...'])
        self.dispatch('test', 'PKG=./internal/organization', 'RUN=^TestCreate$$')
        self.assertEqual(self.calls()[-1], 'go test -short -count=1 -run ^TestCreate$ ./internal/organization')

    def test_commands(self):
        expected = {
            'run': 'go run ./cmd/api',
            'db-up': 'docker compose up -d --wait --wait-timeout 60 postgres',
            'db-down': 'docker compose down',
            'migrate': 'docker compose run --rm flyway migrate',
            'migrate-validate': 'docker compose run --rm flyway validate',
        }
        for target, call in expected.items():
            self.dispatch(target)
            self.assertEqual(self.calls()[-1], call)
        plan = self.run_command([self.make, '-n', 'test-integration'])
        self.assertIn('sh scripts/test-integration.sh', plan.stdout)
        self.dispatch('lint')
        self.assertIn('golangci/golangci-lint:v2.15.0', self.calls()[-1])
        self.dispatch('openapi-check')
        self.assertIn('redocly/cli:2.80.0 lint --config .redocly.yaml api/openapi.yaml', self.calls()[-1])

    def test_documentation_runs_with_api(self):
        result = self.dispatch('help')
        self.assertIn('http://127.0.0.1:8080/docs/', result.stdout)
        self.assertNotIn('docs-up', result.stdout)
        self.assertNotIn('docs-down', result.stdout)
        self.assertNotIn('swagger-ui:', (ROOT/'compose.yaml').read_text())

    def test_help_and_check(self):
        result = self.dispatch('help')
        for target in ('doctor', 'test-integration', 'fmt-check', 'hooks-install', 'PKG', 'RUN'):
            self.assertIn(target, result.stdout)
        self.dispatch('check')
        calls = self.calls()
        self.assertTrue(calls[0].startswith('gofmt -l '))
        self.assertIn('golangci/golangci-lint:v2.15.0', calls[1])
        self.assertEqual(calls[2], 'go test -short -count=1 ./...')
        self.assertIn('redocly/cli:2.80.0', calls[3])

    def format_fixture(self, content):
        repo = self.root/'format-project'
        source = repo/'cmd/api/main.go'
        source.parent.mkdir(parents=True)
        source.write_text(content)
        shutil.copyfile(ROOT/'Makefile', repo/'Makefile')
        # Exercise the public target with real gofmt, not the dispatch stubs.
        env = dict(self.env, PATH=os.environ['PATH'])
        return repo, source, env

    def test_fmt_reports_changed_files(self):
        repo, source, env = self.format_fixture('package main\nfunc main(){println("hello")}\n')
        result = self.run_command([self.make, '--no-print-directory', '-s', 'fmt'], cwd=repo, env=env)
        self.assertEqual(result.stdout, 'Formatted Go files:\ncmd/api/main.go\nFormatting complete.\n')
        self.assertEqual(result.stderr, '')
        self.assertEqual(source.read_text(), 'package main\n\nfunc main() { println("hello") }\n')

    def test_fmt_reports_no_changes(self):
        content = 'package main\n\nfunc main() { println("hello") }\n'
        repo, source, env = self.format_fixture(content)
        before = source.read_bytes()
        result = self.run_command([self.make, '--no-print-directory', '-s', 'fmt'], cwd=repo, env=env)
        self.assertEqual(result.stdout, 'Go files are already formatted.\n')
        self.assertEqual(result.stderr, '')
        self.assertEqual(source.read_bytes(), before)

    def test_format_rejection(self):
        result = self.dispatch('fmt-check', code=2, env=dict(self.env, UNFORMATTED='bad.go\n'))
        self.assertEqual(result.stdout, 'bad.go\n')
        self.assertIn('Run make fmt', result.stderr)
        self.assertEqual(len(self.calls()), 1)

    def test_go_minimum(self):
        for version in ('go1.26.4', 'go1.26.5', 'go1.27.0', 'go2.0.0'):
            self.dispatch('doctor', env=dict(self.env, TEST_GO_VERSION=version))
        result = self.dispatch('doctor', code=2, env=dict(self.env, TEST_GO_VERSION='go1.26.3'))
        self.assertIn('Go >= 1.26.4 required', result.stderr)

    def repo(self):
        repo = self.root/'repo'
        repo.mkdir()
        self.run_command(['git', 'init', '-q', str(repo)])
        (repo/'.githooks').mkdir()
        shutil.copyfile(ROOT/'.githooks/pre-commit', repo/'.githooks/pre-commit')
        (repo/'.githooks/pre-commit').chmod(0o755)
        return repo

    def test_hook_install_and_execution(self):
        repo = self.repo()
        installer = ['sh', str(ROOT/'scripts/install-hooks.sh')]
        result = self.run_command(installer, cwd=repo)
        self.assertEqual((result.stdout, result.stderr), ('Installed local hooks: .githooks\n', ''))
        self.run_command(installer, cwd=repo)
        config = self.run_command(['git', 'config', '--local', '--get', 'core.hooksPath'], cwd=repo)
        self.assertEqual(config.stdout, '.githooks\n')
        result = self.run_command(['sh', str(repo/'.githooks/pre-commit')], cwd=repo)
        self.assertEqual((result.stdout, result.stderr), ('', ''))
        self.assertEqual(self.calls(), ['make check'])
        self.run_command(['sh', str(repo/'.githooks/pre-commit')], cwd=repo,
                         code=7, env=dict(self.env, STUB_EXIT='7'))
        self.assertEqual(self.run_command(['git', 'status', '--porcelain'], cwd=repo).stdout,
                         '?? .githooks/\n')

    def test_hook_preserves_existing_configuration(self):
        repo = self.repo()
        installer = ['sh', str(ROOT/'scripts/install-hooks.sh')]
        for scope, value in (('--local', 'custom'), ('--global', 'inherited'), ('--global', '')):
            self.run_command(['git', 'config', scope, 'core.hooksPath', value], cwd=repo)
            before = self.run_command(['git', 'config', '--show-origin', '--get-all', 'core.hooksPath'], cwd=repo).stdout
            result = self.run_command(installer, cwd=repo, code=1)
            self.assertEqual(result.stdout, '')
            self.assertEqual(result.stderr, 'Refusing to replace existing core.hooksPath; configure hooks manually.\n')
            after = self.run_command(['git', 'config', '--show-origin', '--get-all', 'core.hooksPath'], cwd=repo).stdout
            self.assertEqual(before, after)
            self.run_command(['git', 'config', scope, '--unset', 'core.hooksPath'], cwd=repo)

unittest.main(verbosity=2)
PY
