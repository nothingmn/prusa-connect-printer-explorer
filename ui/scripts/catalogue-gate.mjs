// The flat-catalogue gate.
//
// The host's loader accepts a module's catalogue only when every value is a string: a nested
// object is refused and the **whole file is dropped**, after which every `t()` renders its own
// key and the page ships reading `count.files`. Nothing warns — the module is healthy and the
// bundle is served — so this runs against the **shipped** file and not only the source
// (design §13.1 and §13.6):
//
//   1. the file parses, and every value is a string;
//   2. every key a screen names with `t('…')` exists;
//   3. every key in the catalogue is named by a screen — no unused keys;
//   4. the four preview strings of §13.4 are present.
//
// It also runs over the source catalogue, because a key deleted from the source but still
// copied into a build is the same defect one step earlier.
import { readFileSync, existsSync, readdirSync, statSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { join, relative } from 'node:path';

const ROOT = fileURLToPath(new URL('../', import.meta.url));
const SOURCE = join(ROOT, 'src/locales/en.json');
const SHIPPED = join(ROOT, 'dist/ui/locales/en.json');
const SOURCE_TREE = join(ROOT, 'src');

/** The four sentences of §13.4, which are the ones a reader sees when a picture is missing. */
const PREVIEW_KEYS = ['preview.none', 'preview.needs_operator', 'preview.failed', 'preview.none_caption'];

const problems = [];
const fail = (message) => problems.push(message);

/** Every `t('key'` in the bundle's own source, which is how a screen names a text. */
const usedKeys = () => {
	const keys = new Set();
	const walk = (folder) => {
		for (const entry of readdirSync(folder)) {
			const path = join(folder, entry);

			if (statSync(path).isDirectory()) {
				walk(path);

				continue;
			}

			if (!/\.(svelte|ts)$/.test(entry)) continue;

			const text = readFileSync(path, 'utf8');
			// The lookbehind is what keeps `get('q')` and `split(',')` out of the list: a
			// catalogue key is named by a call to `t`, not by any method ending in t.
			for (const match of text.matchAll(/(?<![A-Za-z0-9_$.])t\(\s*'([^']+)'/g)) {
				keys.add(match[1]);
			}

			for (const match of text.matchAll(/(?<![A-Za-z0-9_$.])t\(\s*"([^"]+)"/g)) {
				keys.add(match[1]);
			}
		}
	};

	walk(SOURCE_TREE);

	return keys;
};

const checkCatalogue = (path, used, { shipped = false } = {}) => {
	if (!existsSync(path)) {
		fail(`${relative(ROOT, path)} is missing${shipped ? ' — the build did not copy the catalogue beside the entry' : ''}`);

		return null;
	}

	let held;

	try {
		held = JSON.parse(readFileSync(path, 'utf8'));
	} catch (thrown) {
		fail(`${relative(ROOT, path)} is not valid JSON: ${thrown.message}`);

		return null;
	}

	if (held === null || typeof held !== 'object' || Array.isArray(held)) {
		fail(`${relative(ROOT, path)} is not an object of keys to strings`);

		return null;
	}

	const keys = Object.keys(held);

	if (keys.length === 0) fail(`${relative(ROOT, path)} holds no keys`);

	for (const key of keys) {
		const value = held[key];

		if (typeof value !== 'string') {
			fail(`${relative(ROOT, path)}: ${key} is a ${Array.isArray(value) ? 'list' : typeof value}, and the host drops a catalogue with any non-string value`);
		}
	}

	for (const key of used) {
		if (!(key in held)) fail(`${relative(ROOT, path)}: the screens name ${key}, and it is not here`);
	}

	for (const key of keys) {
		if (!used.has(key)) fail(`${relative(ROOT, path)}: ${key} is here and no screen names it`);
	}

	for (const key of PREVIEW_KEYS) {
		if (!(key in held)) fail(`${relative(ROOT, path)}: the preview sentence ${key} is missing`);
	}

	return { path, count: keys.length };
};

const used = usedKeys();

if (used.size === 0) fail('no t(…) call was found in src/, so this gate proved nothing');

const source = checkCatalogue(SOURCE, used);
const shipped = checkCatalogue(SHIPPED, used, { shipped: true });

if (problems.length > 0) {
	console.error(`catalogue gate: ${problems.length} problem${problems.length === 1 ? '' : 's'}`);

	for (const one of problems) console.error(`  - ${one}`);

	process.exit(1);
}

console.log(`catalogue gate: flat, ${source.count} keys, every value a string, every key used`);
console.log(`catalogue gate: ${relative(ROOT, SOURCE)} — ${source.count} keys`);
console.log(`catalogue gate: ${relative(ROOT, shipped.path)} — ${shipped.count} keys, the four preview sentences present`);
