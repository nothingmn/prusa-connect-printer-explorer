// The library stand-ins the bundle gate loads the built entry against.
//
// `dist/ui/index.js` keeps five specifiers bare, because the app's import map answers them in a
// browser and a module never carries its own copy of the library, the SDK or the Svelte runtime.
// Node has no import map, and the library's own ESM build imports `.svelte` files that only a
// compiler can read — so this gate stands the five up as the smallest thing that satisfies an
// import, and the bundle's own behaviour is what it then proves.
//
// Nothing here is called: the gate registers a page and inspects what was registered, and it
// never mounts a component. A stand-in that returned real values would be a second library to
// keep in step with the first.
const HERE = new URL('./', import.meta.url);

const STUBS = new Map([
	['@prusa/connect-ui/slots', new URL('connect-ui-slots.mjs', HERE).href],
	['@prusa/connect', new URL('connect.mjs', HERE).href],
	['svelte', new URL('svelte.mjs', HERE).href],
	['svelte/internal/client', new URL('svelte-client.mjs', HERE).href],
	['svelte/internal/disclose-version', new URL('empty.mjs', HERE).href],
]);

export async function resolve(specifier, context, next) {
	const stub = STUBS.get(specifier);

	if (stub !== undefined) return { url: stub, shortCircuit: true };

	return next(specifier, context);
}
