// The bundle gate.
//
// Three things a build can get wrong while every source file is right, and each of them leaves
// a module whose page is blank, whose tab is refused, or whose addresses are a 404:
//
//   1. the manifest names an entry, and the build wrote a different file name;
//   2. the entry is served, and its default export never registers the page the manifest
//      declares under `contributes` — the app then drops the module and draws nothing;
//   3. the catalogue did not travel beside the entry, so every `t()` renders its own key.
//
// So this loads the **built** entry in Node with a host this file stands up, calls the setup
// function the bundle default-exports, and compares what it registered with what the manifest
// declares.
import { existsSync, readFileSync } from 'node:fs';
import { register } from 'node:module';
import { fileURLToPath, pathToFileURL } from 'node:url';
import { join } from 'node:path';

// The library, the SDK and the Svelte runtime stay bare in the bundle: the app's import map
// answers them in a browser. Node has none and cannot read the library's `.svelte` sources, so
// they are stood up by `stubs/` for the length of this check, which is why it proves this
// bundle's own registration rather than the library's rendering.
register(new URL('./stubs/hooks.mjs', import.meta.url));

const ROOT = fileURLToPath(new URL('../', import.meta.url));
const BUNDLE = join(ROOT, 'dist');
const ENTRY = join(BUNDLE, 'ui/index.js');

const problems = [];
const fail = (message) => problems.push(message);

/** The manifest's `ui:` block, read without a YAML library: three keys, two of them scalars. */
const manifestUI = () => {
	const text = readFileSync(join(ROOT, '../module.yaml'), 'utf8');
	const lines = text.split('\n');
	const start = lines.findIndex((line) => /^ui:\s*$/.test(line));

	if (start < 0) {
		fail('module.yaml declares no ui block');

		return null;
	}

	const block = [];

	for (const line of lines.slice(start + 1)) {
		if (/^\S/.test(line) && line.trim() !== '') break;
		block.push(line);
	}

	const entry = block.map((line) => /^\s+entry:\s*(.+)$/.exec(line)?.[1]).find(Boolean);
	const pages = block.map((line) => /^\s+-\s+path:\s*(.+)$/.exec(line)?.[1]).find(Boolean);

	return { entry: entry?.trim().replace(/^["']|["']$/g, ''), page: pages?.trim() };
};

const manifest = manifestUI();

if (manifest) {
	if (!manifest.entry) fail('module.yaml ui block names no entry');

	// The built file has to be the tail of the declared entry: `ui/index.js` is served under
	// `/api/v1/modules/<namespace>/ui/`, which is why the served path repeats the segment.
	if (manifest.entry && !manifest.entry.endsWith('ui/index.js')) {
		fail(`module.yaml ui.entry is ${manifest.entry}, and this build writes ui/index.js`);
	}

	if (!existsSync(ENTRY)) fail('dist/ui/index.js is missing: the build produced no bundle');

	if (!existsSync(join(BUNDLE, 'ui/locales/en.json'))) fail('dist/ui/locales/en.json is missing');
}

if (existsSync(ENTRY)) {
	const registered = [];

	const host = {
		client: { transport: { call: async () => ({}) } },
		principal: { id: 'gate' },
		register: {
			page: (path) => registered.push(['pages', path]),
			settings: (id) => registered.push(['settings', id]),
			deviceCard: (id) => registered.push(['device_card', id]),
			deviceSection: (id) => registered.push(['device_section', id]),
			deviceTab: (id) => registered.push(['device_tab', id]),
			card: (id) => registered.push(['cards', id]),
			deviceAction: (id) => registered.push(['device_action', id]),
			fileAction: (id) => registered.push(['file_action', id]),
			printSection: (id) => registered.push(['print_section', id]),
			fileView: (id) => registered.push(['file_view', id]),
			fileTab: (id) => registered.push(['file_tab', id]),
		},
		components: { load: async () => null },
		store: {},
		fleet: {},
		t: (key) => key,
		signal: new AbortController().signal,
		pageHref: (path) => `/m/gate-namespace/${path}`,
	};

	let setup;

	try {
		const bundle = await import(pathToFileURL(ENTRY).href);
		setup = bundle.default;
	} catch (thrown) {
		fail(`dist/ui/index.js could not be imported: ${thrown.message}`);
	}

	if (typeof setup !== 'function') {
		fail('dist/ui/index.js default-exports no setup function, so defineModule was not called');
	} else {
		try {
			await setup(host);
		} catch (thrown) {
			fail(`the setup function threw: ${thrown.message}`);
		}

		if (registered.length === 0) fail('the setup function registered nothing');

		if (manifest?.page) {
			const pages = registered.filter(([slot]) => slot === 'pages').map(([, id]) => id);

			if (!pages.includes(manifest.page)) {
				fail(
					`module.yaml declares contributes.pages path ${manifest.page}, and the bundle registered ${pages.length === 0 ? 'no page' : pages.join(', ')}`,
				);
			}

			if (pages.length !== 1) fail(`the bundle registered ${pages.length} pages; the manifest declares one`);
		}
	}
}

if (problems.length > 0) {
	console.error(`bundle gate: ${problems.length} problem${problems.length === 1 ? '' : 's'}`);

	for (const one of problems) console.error(`  - ${one}`);

	process.exit(1);
}

console.log(`bundle gate: ui.entry ${manifest.entry} matches the built file, and dist/ui/locales/en.json is beside it`);
console.log(`bundle gate: the built entry loaded in node and registered page "${manifest.page}", as the manifest declares`);
