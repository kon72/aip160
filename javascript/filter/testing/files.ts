/**
 * @license
 * Copyright 2026 Taisei Kon
 * SPDX-License-Identifier: Apache-2.0
 */

/**
 * @fileoverview A file system helper for the tests.
 */

import {readdirSync} from 'node:fs';
import {join} from 'node:path';

/**
 * Returns the paths of the files under a directory. The paths are relative to
 * the directory and use "/" as the separator.
 *
 * The function walks the tree itself. Under Bazel, the file system patches of
 * rules_js make readdirSync throw when a call sets both the recursive option
 * and the withFileTypes option and a subdirectory holds a file.
 *
 * @param dir The directory to walk.
 * @param prefix The path that each returned path starts with.
 * @return The paths in order.
 */
export function listFiles(dir: string, prefix = ''): string[] {
  const paths: string[] = [];
  for (const entry of readdirSync(dir, {withFileTypes: true})) {
    if (entry.isDirectory()) {
      const subdir = join(dir, entry.name);
      paths.push(...listFiles(subdir, `${prefix}${entry.name}/`));
    } else {
      paths.push(`${prefix}${entry.name}`);
    }
  }
  return paths.sort();
}
