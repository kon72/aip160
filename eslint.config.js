/**
 * @license
 * Copyright 2026 Taisei Kon
 * SPDX-License-Identifier: Apache-2.0
 */

/**
 * @fileoverview ESLint configuration. The rules beyond the recommended sets
 * encode the Google TypeScript Style Guide,
 * https://google.github.io/styleguide/tsguide.html.
 */

import eslint from '@eslint/js';
import {defineConfig, globalIgnores} from 'eslint/config';
import jsdoc from 'eslint-plugin-jsdoc';
import tseslint from 'typescript-eslint';

export default defineConfig(
  globalIgnores(['**/node_modules/', 'bazel-*/']),
  eslint.configs.recommended,
  tseslint.configs.strictTypeChecked,
  tseslint.configs.stylisticTypeChecked,
  {
    languageOptions: {
      parserOptions: {
        projectService: true,
        tsconfigRootDir: import.meta.dirname,
      },
    },
    linterOptions: {
      reportUnusedDisableDirectives: 'error',
    },
  },
  {
    files: ['**/*.ts'],
    plugins: {jsdoc},
    settings: {
      jsdoc: {
        tagNamePreference: {file: 'fileoverview', returns: 'return'},
      },
    },
    rules: {
      'no-restricted-exports': [
        'error',
        {restrictDefaultExports: {direct: true, named: true}},
      ],
      'no-restricted-syntax': [
        'error',
        {
          selector:
            ':matches(PropertyDefinition, MethodDefinition, AccessorProperty)' +
            '[key.type="PrivateIdentifier"]',
          message: 'Use the private modifier in place of a #private member.',
        },
        {
          selector: 'TSEnumDeclaration[const=true]',
          message: 'Use a plain enum in place of a const enum.',
        },
      ],
      curly: 'error',
      'default-case': 'error',
      'default-case-last': 'error',
      eqeqeq: ['error', 'always', {null: 'ignore'}],
      'guard-for-in': 'error',
      '@typescript-eslint/array-type': ['error', {default: 'array-simple'}],
      '@typescript-eslint/explicit-member-accessibility': [
        'error',
        {accessibility: 'no-public'},
      ],
      '@typescript-eslint/naming-convention': [
        'error',
        {
          selector: 'default',
          format: ['camelCase'],
          leadingUnderscore: 'forbid',
          trailingUnderscore: 'forbid',
        },
        {selector: 'variable', format: ['camelCase', 'UPPER_CASE']},
        {selector: 'typeLike', format: ['PascalCase']},
        {selector: 'enumMember', format: ['UPPER_CASE']},
        {selector: 'import', format: ['camelCase', 'PascalCase']},
        // A name that needs quotes belongs to an external format.
        {
          selector: ['objectLiteralProperty', 'typeProperty'],
          modifiers: ['requiresQuotes'],
          format: null,
        },
      ],
      '@typescript-eslint/no-unused-vars': ['error', {args: 'none'}],
      '@typescript-eslint/no-extraneous-class': [
        'error',
        {allowConstructorOnly: true},
      ],
      '@typescript-eslint/prefer-readonly': 'error',
      '@typescript-eslint/restrict-template-expressions': [
        'error',
        {allowNumber: true},
      ],
      'jsdoc/check-alignment': 'error',
      'jsdoc/check-param-names': 'error',
      'jsdoc/check-tag-names': 'error',
      'jsdoc/no-types': 'error',
      'jsdoc/require-jsdoc': [
        'error',
        {
          publicOnly: true,
          require: {
            ClassDeclaration: true,
            FunctionDeclaration: true,
            MethodDefinition: true,
          },
          contexts: [
            'TSEnumDeclaration',
            'TSInterfaceDeclaration',
            'TSTypeAliasDeclaration',
            'VariableDeclaration',
          ],
          checkConstructors: false,
        },
      ],
    },
  },
  {
    files: ['**/*_test.ts'],
    rules: {
      '@typescript-eslint/no-floating-promises': [
        'error',
        {
          allowForKnownSafeCalls: [
            {from: 'package', name: 'test', package: 'node:test'},
          ],
        },
      ],
    },
  },
  {
    files: ['**/*.js'],
    extends: [tseslint.configs.disableTypeChecked],
  },
);
