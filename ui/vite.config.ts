import { copyFileSync, cpSync, mkdirSync, rmSync } from 'node:fs';
import { fileURLToPath } from 'node:url';

import { moduleBuild } from '@prusa/connect-ui/build';

// The bundle the host serves. `moduleBuild()` makes the choices every module makes — one ES
// entry with a fixed name, the app's import map kept bare, runes, and the module's styles
// folded into the one file — so the only thing written here is where the files go and what
// travels beside them.
//
// The bundle root is `dist/`: the release layout `prusa-connect module add` reads is
// module.yaml at the root and the entry under `ui/`, which is what module.yaml's
// `ui.entry: ui/index.js` names. The marketplace builder copies `ui/dist/ui` into
// `release/ui`, so the two spellings have to agree.
const BUNDLE_ROOT = fileURLToPath(new URL('./dist/', import.meta.url));
const MANIFEST = fileURLToPath(new URL('../module.yaml', import.meta.url));
const LOCALES = fileURLToPath(new URL('./src/locales/', import.meta.url));

/**
 * Puts the module's own manifest at the root of the bundle, which is where the host reads the
 * ui block from, and the catalogue beside the entry, which is where it reads that.
 *
 * Without the catalogue copy the bundle ships no `en.json`, the host drops the catalogue, and
 * every `t()` renders its own key — a failure a source-level gate cannot see, because the
 * source file is right there and correct.
 *
 * The directory is cleared first rather than written over: a file left behind by an earlier
 * build would be part of what the host serves and what a second build's diff compares.
 */
const bundleLayout = () => ({
	name: 'printer-explorer:bundle-layout',
	buildStart: {
		order: 'pre' as const,
		handler: () => {
			rmSync(BUNDLE_ROOT, { recursive: true, force: true });
			mkdirSync(BUNDLE_ROOT, { recursive: true });
		},
	},
	closeBundle: {
		order: 'post' as const,
		handler: () => {
			copyFileSync(MANIFEST, `${BUNDLE_ROOT}module.yaml`);
			cpSync(LOCALES, `${BUNDLE_ROOT}ui/locales`, { recursive: true });
		},
	},
});

const bundle = moduleBuild({ entry: 'src/index.ts', outDir: 'dist/ui' });

// `pnpm build` writes the release. There is no dev server: the host serves the bundle, so the
// screen is developed against an installed module.
export default { ...bundle, plugins: [...(bundle.plugins ?? []), bundleLayout()] };
