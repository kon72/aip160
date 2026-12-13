/**
 * @license
 * Copyright 2026 Taisei Kon
 * SPDX-License-Identifier: Apache-2.0
 */

/**
 * @fileoverview The conformance runner. It has one test for each conformance
 * test. A test in the expected-failure list must fail. When it passes, the
 * runner reports an error until someone removes the entry.
 */

import assert from 'node:assert/strict';
import {readFileSync} from 'node:fs';
import {join} from 'node:path';
import type {TestContext} from 'node:test';
import {fileURLToPath} from 'node:url';

import {Ajv} from 'ajv';

import type * as api from '../index.ts';

import {listFiles} from './files.ts';
import {codePointOffset} from './offsets.ts';
import {type Tree, treeOf} from './tree.ts';

/**
 * The part of the public API that the conformance tests call. The runner takes
 * it as an argument, so that it can also test an installed copy of the package.
 */
export type Api = Pick<typeof api, 'FilterSyntaxError' | 'format' | 'parse'>;

/** One test of the runner, for a test file to pass to `test`. */
export interface RunnerTest {
  readonly name: string;
  readonly run: (t: TestContext) => void;
}

/** An expected syntax error. Its start and end count Unicode code points. */
interface ExpectedError {
  readonly code: string;
  readonly start: number;
  readonly end: number;
}

/**
 * One test. The schema requires exactly one of `filter`, `filterUtf8`, and
 * `filterUtf16`, and exactly one of `tree` and `error`.
 */
interface ConformanceTest {
  readonly name: string;
  readonly rules: readonly string[];
  readonly filter?: string;
  readonly filterUtf8?: string;
  readonly filterUtf16?: string;
  readonly lengthLimit?: number;
  readonly depthLimit?: number;
  readonly tree?: Tree;
  readonly canonical?: string;
  readonly error?: ExpectedError;
}

/** The content of one test file. */
interface TestFile {
  readonly suite: string;
  readonly tests: readonly ConformanceTest[];
}

// These paths also work for the compiled file, which has the path of this file
// in the runfiles tree of the test.
const conformanceDir = new URL('../../../conformance/', import.meta.url);
const testdataDir = fileURLToPath(new URL('testdata/', conformanceDir));
const schemaFile = new URL('schema/test_file.schema.json', conformanceDir);
const expectedFailuresFile = new URL(
  '../testdata/expected_failures.txt',
  import.meta.url,
);

/**
 * Reads every file under the test data directory and checks it against the
 * schema, so that the runner cannot silently skip part of the data.
 */
function loadTestFiles(): TestFile[] {
  const schema: unknown = JSON.parse(readFileSync(schemaFile, 'utf8'));
  assert.ok(typeof schema === 'object' && schema !== null);
  const ajv = new Ajv({allErrors: true});
  const validate = ajv.compile(schema);

  const files: TestFile[] = [];
  for (const path of listFiles(testdataDir)) {
    assert.ok(path.endsWith('.json'), `${path} is not a .json file`);
    const data: unknown = JSON.parse(
      readFileSync(join(testdataDir, path), 'utf8'),
    );
    assert.ok(validate(data), `${path}: ${ajv.errorsText(validate.errors)}`);
    // The data passed the schema check, so it has the shape of a TestFile.
    const file = data as TestFile;
    assert.equal(file.suite, path.slice(0, -'.json'.length));
    const names = file.tests.map(tc => tc.name);
    assert.equal(new Set(names).size, names.length, `${path} repeats a name`);
    files.push(file);
  }
  assert.ok(files.length > 0, 'the test data directory has no test files');
  return files;
}

/**
 * Returns the test IDs in the expected-failure list. A line can end with a
 * comment that starts with "#".
 */
function readExpectedFailures(): Set<string> {
  const ids = new Set<string>();
  for (const line of readFileSync(expectedFailuresFile, 'utf8').split('\n')) {
    const id = (line.split('#')[0] ?? '').trim();
    if (id !== '') {
      assert.ok(!ids.has(id), `the expected-failure list repeats ${id}`);
      ids.add(id);
    }
  }
  return ids;
}

/**
 * Returns the filter of a test as a string, or `undefined` if the test has
 * `filterUtf8`, because a string cannot hold bytes that are not valid UTF-8.
 */
function inputOf(tc: ConformanceTest): string | undefined {
  if (tc.filterUtf16 !== undefined) {
    return tc.filterUtf16
      .split(' ')
      .map(unit => String.fromCharCode(parseInt(unit, 16)))
      .join('');
  }
  return tc.filter;
}

/**
 * Parses a filter, the input of a test, with the limits of the test and
 * compares the result with the expectation.
 *
 * Throws an error if the implementation does not conform.
 */
function checkParse(
  implementation: Api,
  source: string,
  tc: ConformanceTest,
): void {
  let filter: api.Filter;
  try {
    filter = implementation.parse(source, {
      lengthLimit: tc.lengthLimit,
      depthLimit: tc.depthLimit,
    });
  } catch (err: unknown) {
    if (
      !(err instanceof implementation.FilterSyntaxError) ||
      tc.error === undefined
    ) {
      throw err;
    }
    // The API reports UTF-16 offsets, and the test data counts characters. A
    // lone surrogate counts as one character.
    const got: ExpectedError = {
      code: err.code,
      start: codePointOffset(source, err.start),
      end: codePointOffset(source, err.end),
    };
    assert.deepEqual(got, tc.error);
    return;
  }
  assert.equal(tc.error, undefined, 'parse succeeded, want a syntax error');
  assert.deepEqual(treeOf(filter, source), tc.tree);
  if (tc.canonical !== undefined) {
    assert.equal(implementation.format(filter), tc.canonical);
  }
}

/**
 * Returns one test for each conformance test, and then one test that checks
 * the expected-failure list. The tests call the given implementation.
 *
 * @param implementation The library to test.
 * @return The tests in the order in which they must run.
 */
export function conformanceTests(implementation: Api): RunnerTest[] {
  const expectedFailures = readExpectedFailures();
  const tests: RunnerTest[] = [];

  for (const file of loadTestFiles()) {
    assert.ok(
      file.suite.startsWith('parse/'),
      `suite ${file.suite} has a kind that this runner does not recognize`,
    );
    for (const tc of file.tests) {
      const id = `${file.suite}/${tc.name}`;
      const wantFailure = expectedFailures.delete(id);
      tests.push({
        name: id,
        run: t => {
          const source = inputOf(tc);
          if (source === undefined) {
            assert.ok(
              !wantFailure,
              'TypeScript cannot run the test; remove it from ' +
                'expected_failures.txt',
            );
            t.skip('a string cannot hold bytes that are not valid UTF-8');
            return;
          }
          if (!wantFailure) {
            checkParse(implementation, source, tc);
            return;
          }
          assert.throws(() => {
            checkParse(implementation, source, tc);
          }, 'test passes; remove it from expected_failures.txt');
          t.skip('expected failure');
        },
      });
    }
  }

  tests.push({
    name: 'the expected-failure list names only tests that exist',
    run: () => {
      assert.deepEqual([...expectedFailures], []);
    },
  });
  return tests;
}
