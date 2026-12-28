// paths.js: where things are, shared by the tools.

import { readdirSync, statSync } from 'node:fs';
import { dirname, join, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';

/** The examples/ folder. */
export const examplesFolder = resolve(dirname(fileURLToPath(import.meta.url)), '..');

/** The repository root. */
export const repositoryFolder = resolve(examplesFolder, '..');

/** Folders given to the compiler as --library, in search order. */
export const libraryFolders = [join(examplesFolder, 'common'), join(examplesFolder, 'engine')];

/**
 * The compiler to run: CUPBOKKI environment variable, else cupbokki.exe at the
 * repository root on Windows, else "cupbokki" from the PATH.
 *
 * @returns {string}
 */
export function compilerPath() {
  if (process.env.CUPBOKKI) {
    return process.env.CUPBOKKI;
  }
  return process.platform === 'win32' ? join(repositoryFolder, 'cupbokki.exe') : 'cupbokki';
}

/**
 * @returns {string[]} names of the example folders (example-*), sorted
 */
export function listExampleNames() {
  return readdirSync(examplesFolder)
    .filter((name) => name.startsWith('example-') && statSync(join(examplesFolder, name)).isDirectory())
    .sort();
}
