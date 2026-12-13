/**
 * @license
 * Copyright 2026 Taisei Kon
 * SPDX-License-Identifier: Apache-2.0
 */

/**
 * @fileoverview Checks the files that GitHub Pages serves: each local address
 * in the page or its style sheet and each relative import of a module names a
 * file of the site, and the license of the fonts comes with them.
 */

import assert from 'node:assert/strict';
import {readFileSync} from 'node:fs';
import {join, posix} from 'node:path';
import {test} from 'node:test';
import {fileURLToPath} from 'node:url';

import {listFiles} from '../javascript/filter/testing/files.ts';

const siteDir = fileURLToPath(new URL('site', import.meta.url));
const files = listFiles(siteDir);

/** Returns the text of a file of the site. */
function read(path: string): string {
  return readFileSync(join(siteDir, path), 'utf8');
}

test('the site has the page, its style sheet, and the modules', () => {
  for (const path of [
    'index.html',
    'playground.css',
    'playground/main.js',
    'playground/model.js',
    'javascript/filter/index.js',
  ]) {
    assert.ok(files.includes(path), path);
  }
  assert.deepEqual(
    files.filter(path => path.endsWith('.ts')),
    [],
  );
});

test('each local address in the page names a file of the site', () => {
  const addresses = [...read('index.html').matchAll(/ (?:href|src)="([^"]*)"/g)]
    .map(match => match[1] ?? '')
    .filter(address => !/^[a-z]+:/.test(address));
  assert.deepEqual(addresses, ['playground.css', 'playground/main.js']);
  for (const address of addresses) {
    assert.ok(files.includes(address), address);
  }
});

test('each address in the style sheet names a file of the site', () => {
  const addresses = [
    ...read('playground.css').matchAll(/url\('([^']*)'\)/g),
  ].map(match => match[1] ?? '');
  assert.deepEqual(addresses, [
    'fonts/roboto-latin-400-normal.woff2',
    'fonts/roboto-latin-500-normal.woff2',
  ]);
  for (const address of addresses) {
    assert.ok(files.includes(address), address);
  }
});

test('the fonts come with their license', () => {
  assert.match(read('fonts/OFL.txt'), /SIL OPEN FONT LICENSE Version 1\.1/);
});

test('each relative import of a module names a file of the site', () => {
  for (const file of files.filter(path => path.endsWith('.js'))) {
    for (const match of read(file).matchAll(/ from (['"])(\.[^'"]*)\1/g)) {
      const specifier = match[2] ?? '';
      const target = posix.join(posix.dirname(file), specifier);
      assert.ok(files.includes(target), `${file} imports ${specifier}`);
    }
  }
});
