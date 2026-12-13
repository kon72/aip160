/**
 * @license
 * Copyright 2026 Taisei Kon
 * SPDX-License-Identifier: Apache-2.0
 */

/**
 * @fileoverview The script of the playground page. It parses the filter in the
 * text box after each change and shows the result.
 */

import {analyze, EXAMPLES, filterFromFragment, fragmentOf} from './model.ts';

/**
 * Returns the element with an ID, and throws if the page has no such element
 * of the given type.
 */
function elementById<T extends HTMLElement>(
  id: string,
  type: abstract new () => T,
): T {
  const element = document.getElementById(id);
  if (!(element instanceof type)) {
    throw new Error(`the page has no ${type.name} with the ID ${id}`);
  }
  return element;
}

/**
 * Returns the element whose `data-output` attribute has a value, and throws if
 * the page has no such element.
 */
function output(name: string): HTMLElement {
  const element = document.querySelector(`[data-output="${name}"]`);
  if (!(element instanceof HTMLElement)) {
    throw new Error(`the page has no element with data-output="${name}"`);
  }
  return element;
}

const filterInput = elementById('filter-input', HTMLTextAreaElement);
const exampleSelect = elementById('example-select', HTMLSelectElement);
const statusText = output('status');
const errorSection = output('error');
const errorSpan = output('error-span');
const results = output('results');
const canonical = output('canonical');
const tree = output('tree');
const json = output('json');

/** Shows the result of a parse of the filter in the text box. */
function show(): void {
  const source = filterInput.value;
  const analysis = analyze(source);
  if (analysis.valid) {
    statusText.textContent =
      analysis.canonical === ''
        ? 'The filter is empty, which is valid.'
        : 'The filter is valid.';
    canonical.textContent = analysis.canonical;
    tree.textContent = analysis.tree;
    json.textContent = analysis.json;
  } else {
    statusText.textContent = analysis.message;
    const mark = document.createElement('mark');
    mark.textContent = source.slice(analysis.start, analysis.end);
    // The style sheet gives an empty span a width, so that the mark shows.
    mark.classList.toggle('empty', analysis.start === analysis.end);
    errorSpan.replaceChildren(
      source.slice(0, analysis.start),
      mark,
      source.slice(analysis.end),
    );
  }
  statusText.classList.toggle('valid', analysis.valid);
  statusText.classList.toggle('invalid', !analysis.valid);
  errorSection.hidden = analysis.valid;
  results.hidden = !analysis.valid;
}

/** Puts the filter in the text box into the page address. */
function remember(): void {
  const source = filterInput.value;
  history.replaceState(
    null,
    '',
    source === '' ? location.pathname + location.search : fragmentOf(source),
  );
}

for (const example of EXAMPLES) {
  exampleSelect.add(new Option(example, example));
}

exampleSelect.addEventListener('change', () => {
  if (exampleSelect.value === '') {
    return;
  }
  filterInput.value = exampleSelect.value;
  // The list goes back to its prompt, so that it can load the same example
  // again.
  exampleSelect.value = '';
  show();
  remember();
});

filterInput.addEventListener('input', () => {
  show();
  remember();
});

// The fragment changes when someone edits the address of the page.
window.addEventListener('hashchange', () => {
  filterInput.value = filterFromFragment(location.hash) ?? '';
  show();
});

filterInput.value = filterFromFragment(location.hash) ?? EXAMPLES[0] ?? '';
show();
