/**
 * @license
 * Copyright 2026 Taisei Kon
 * SPDX-License-Identifier: Apache-2.0
 */

/**
 * @fileoverview Checks the npm package as a user gets it. The test packs the
 * package directory with npm, as `npm publish` does, checks the tarball,
 * installs it in an empty project, and runs the conformance tests against the
 * installed copy.
 */

import assert from 'node:assert/strict';
import {execFileSync} from 'node:child_process';
import {
  copyFileSync,
  mkdirSync,
  mkdtempSync,
  readFileSync,
  writeFileSync,
} from 'node:fs';
import {tmpdir} from 'node:os';
import {dirname, join} from 'node:path';
import {test} from 'node:test';
import {fileURLToPath, pathToFileURL} from 'node:url';

import {
  checkPackage,
  createPackageFromTarballData,
} from '@arethetypeswrong/core';
import {publint} from 'publint';
import {formatMessage} from 'publint/utils';

import {type Api, conformanceTests} from './filter/testing/conformance.ts';
import {listFiles} from './filter/testing/files.ts';

/** What the entry module of the project exports. */
interface Entry extends Api {
  /** The URL of the module that the package name resolves to. */
  readonly location: string;
}

/** The files that the package can hold. */
const PACKAGE_FILE =
  /^(LICENSE|README\.md|package\.json|filter\/[a-z]+\.(d\.ts|js|js\.map))$/;

const workDir = mkdtempSync(
  join(process.env['TEST_TMPDIR'] ?? tmpdir(), 'package-test-'),
);
const packageDir = join(workDir, 'package');
const projectDir = join(workDir, 'project');

/**
 * Runs npm in a directory. npm gets no network and no configuration of the
 * user, and it keeps its cache in the work directory.
 */
function npm(cwd: string, ...args: string[]): void {
  execFileSync(
    'npm',
    [
      ...args,
      `--cache=${join(workDir, 'cache')}`,
      `--globalconfig=${join(workDir, 'global.npmrc')}`,
      `--userconfig=${join(workDir, 'user.npmrc')}`,
      '--audit=false',
      '--fund=false',
      '--ignore-scripts',
      '--loglevel=error',
      '--offline',
      '--update-notifier=false',
    ],
    {cwd, stdio: ['ignore', 'ignore', 'inherit']},
  );
}

/** Returns the name of the tarball that npm writes for a package directory. */
function tarballName(dir: string): string {
  const manifest: unknown = JSON.parse(
    readFileSync(join(dir, 'package.json'), 'utf8'),
  );
  assert.ok(typeof manifest === 'object' && manifest !== null);
  assert.ok('name' in manifest && typeof manifest.name === 'string');
  assert.ok('version' in manifest && typeof manifest.version === 'string');
  return `${manifest.name}-${manifest.version}.tgz`;
}

// Copy the package directory, which Bazel builds next to this file. In the
// sandbox of a test, its files are symbolic links, and npm leaves a symbolic
// link out of a tarball.
const builtDir = fileURLToPath(new URL('pkg', import.meta.url));
for (const path of listFiles(builtDir)) {
  mkdirSync(dirname(join(packageDir, path)), {recursive: true});
  copyFileSync(join(builtDir, path), join(packageDir, path));
}

// Pack the copy.
npm(workDir, 'pack', packageDir);
const tarballFile = join(workDir, tarballName(packageDir));
// The copy of the bytes has an ArrayBuffer of its own, which publint takes.
const tarball = new Uint8Array(readFileSync(tarballFile));

// Install the tarball in a project that has no other package. The entry module
// imports the package by its name, as a user does.
mkdirSync(projectDir);
writeFileSync(
  join(projectDir, 'package.json'),
  JSON.stringify({name: 'project', private: true, type: 'module'}),
);
writeFileSync(
  join(projectDir, 'entry.js'),
  [
    "export * from 'aip160';",
    "export const location = import.meta.resolve('aip160');",
    '',
  ].join('\n'),
);
npm(projectDir, 'install', tarballFile);
const entryUrl = pathToFileURL(join(projectDir, 'entry.js')).href;
const installed = (await import(entryUrl)) as Entry;

test('the package holds the library, its types, and two documents', () => {
  const files = listFiles(join(projectDir, 'node_modules', 'aip160'));
  assert.deepEqual(
    files.filter(file => !PACKAGE_FILE.test(file)),
    [],
  );
  for (const file of [
    'LICENSE',
    'README.md',
    'filter/index.d.ts',
    'filter/index.js',
    'package.json',
  ]) {
    assert.ok(files.includes(file), `the package has no ${file}`);
  }
});

test('publint finds no problem in the tarball', async () => {
  const {messages, pkg} = await publint({
    level: 'suggestion',
    pack: {tarball: tarball.buffer},
    strict: true,
  });
  assert.deepEqual(
    messages.map(message => formatMessage(message, pkg, {color: false})),
    [],
  );
});

test('the types resolve for an ECMAScript module and a bundler', async () => {
  const result = await checkPackage(createPackageFromTarballData(tarball));
  assert.ok(result.types !== false, 'the package has no types');
  // The package holds ECMAScript modules only and names them in an exports
  // map. The resolution of Node.js 10 does not read that map, and a CommonJS
  // module cannot load the package with a static import.
  const problems = result.problems.filter(
    problem =>
      !('resolutionKind' in problem) ||
      (problem.resolutionKind !== 'node10' &&
        problem.resolutionKind !== 'node16-cjs'),
  );
  assert.deepEqual(problems, []);
});

test('the package name resolves to the installed copy', () => {
  const suffix = '/project/node_modules/aip160/filter/index.js';
  assert.ok(installed.location.endsWith(suffix), installed.location);
});

for (const {name, run} of conformanceTests(installed)) {
  test(name, run);
}
