/**
 * @license
 * Copyright 2026 Taisei Kon
 * SPDX-License-Identifier: Apache-2.0
 */

/**
 * @fileoverview Runs every conformance test against the library in this
 * directory.
 */

import {test} from 'node:test';

import * as api from './index.ts';
import {conformanceTests} from './testing/conformance.ts';

for (const {name, run} of conformanceTests(api)) {
  test(name, run);
}
