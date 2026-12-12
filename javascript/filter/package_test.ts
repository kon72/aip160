/**
 * @license
 * Copyright 2026 Taisei Kon
 * SPDX-License-Identifier: Apache-2.0
 */

/**
 * @fileoverview Checks the `exports` map in package.json. A package can import
 * itself by name, and that import goes through the map.
 */

import assert from 'node:assert/strict';
import {test} from 'node:test';

import * as byPackageName from 'aip160';

import * as byRelativePath from './index.ts';

test('the package name resolves to the public API', () => {
  assert.equal(byPackageName, byRelativePath);
});
