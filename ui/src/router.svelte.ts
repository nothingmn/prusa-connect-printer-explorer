// The two screens, as hash routes of this one page.
//
// The host gives a module a page and no router, so `#/…` is resolved here: a reload, a shared
// link and the browser's back button all land on the same screen with the same content, and
// the address the OpenAPI path set carries is unchanged (ui §1).
//
//   #/                                   the Explorer
//   #/?printer=<device id>               the Explorer with one printer live
//   #/details?printer=<id>&path=<path>   one file
//   #/bridges                            the five PrusaLink slots (ui §8)
//
// Every value a screen reads is a query parameter and nothing is held in memory across a
// navigation, which is what makes FR-50's "returns with its state intact" true by
// construction.
export type Screen = 'explorer' | 'details' | 'bridges';

export interface Route {
	screen: Screen;
	params: URLSearchParams;
}

/** The parameter names this page reads, in the order it writes them. */
export const PARAM_KEYS = [
	'q',
	'material',
	'modified',
	'last',
	'duration',
	'count',
	'printer_filter',
	'sort',
	'dir',
	'page',
	'printer',
	'path',
] as const;

/**
 * The Explorer's own state: the grid's query and narrowing, and which printer is being watched.
 * Every one of them is rewritten together whenever one of them changes, which is what keeps a
 * filter change from dropping the selection.
 */
export const EXPLORER_KEYS = [
	'q',
	'material',
	'modified',
	'last',
	'duration',
	'count',
	'printer_filter',
	'sort',
	'dir',
	'page',
	'printer',
] as const;

/**
 * What `/files` reads: the query, the five filters, the printer narrowing, the sort and the page.
 * The watched printer is not here, because watching a printer and searching a printer's files are
 * two different questions and the grid's request must not move when the left pane's does (FR-105).
 */
export const FILES_KEYS = [
	'q',
	'material',
	'modified',
	'last',
	'duration',
	'count',
	'printer_filter',
	'sort',
	'dir',
	'page',
] as const;

/** Reads the address bar into a route. Anything this module does not serve is the Explorer. */
export const readRoute = (hash: string = globalThis.location?.hash ?? ''): Route => {
	const raw = hash.replace(/^#/, '');
	const at = raw.indexOf('?');
	const path = at < 0 ? raw : raw.slice(0, at);
	const query = at < 0 ? '' : raw.slice(at + 1);

	return {
		screen: path === '/details' ? 'details' : path === '/bridges' ? 'bridges' : 'explorer',
		params: new URLSearchParams(query),
	};
};

/** The Explorer's address, from the parameters given. `#/` when there are none. */
export const explorerHash = (params: URLSearchParams): string => {
	const query = params.toString();

	return query === '' ? '#/' : `#/?${query}`;
};

/** One file's address. The printer travels with the path: a path alone is ambiguous (DSG-06). */
export const detailsHash = (printer: string, path: string): string => {
	const params = new URLSearchParams({ printer, path });

	return `#/details?${params.toString()}`;
};

/**
 * The Bridges screen's address (ui §8).
 *
 * It carries no parameters: the screen reads the five slots and nothing else, so a reload and a
 * shared link land on the same screen.
 */
export const bridgesHash = '#/bridges';

/** A set of parameters, copied out of a route's and nothing else. */
const pick = (params: URLSearchParams, keys: readonly string[]): URLSearchParams => {
	const held = new URLSearchParams();

	for (const key of keys) {
		const value = params.get(key);
		if (value !== null && value !== '') held.set(key, value);
	}

	return held;
};

/** The Explorer's state, copied out of a route's parameters: the grid's and the live pane's. */
export const gridOf = (params: URLSearchParams): URLSearchParams => pick(params, EXPLORER_KEYS);

/** The request the grid sends, which is the grid's own state and never the watched printer. */
export const filesQueryOf = (params: URLSearchParams): URLSearchParams => pick(params, FILES_KEYS);

// ── The store the screens read ───────────────────────────────────────────────

let current = $state<Route>(readRoute());

/** The route in force. Components read `route.screen` and `route.params`. */
export const route = (): Route => current;

/**
 * Writes one screen's state into the address bar.
 *
 * `push` is for a decision a person made and may want to undo with the back button — a filter,
 * a sort, a page, a printer chosen. `replace` is for the search field's own typing, where every
 * keystroke would otherwise be a history entry and the back button would become a second
 * backspace.
 */
export const write = (hash: string, mode: 'push' | 'replace' = 'push'): void => {
	if (hash === globalThis.location.hash) {
		current = readRoute(hash);

		return;
	}

	if (mode === 'replace') {
		globalThis.history.replaceState(null, '', hash);
	} else {
		globalThis.history.pushState(null, '', hash);
	}

	current = readRoute(hash);
};

/** Replaces the Explorer's state, keeping the screen. */
export const writeExplorer = (params: URLSearchParams, mode: 'push' | 'replace' = 'push'): void => {
	write(explorerHash(params), mode);
};

/** Every change to the address bar, from a link, a form or the back button. */
export const watchRoute = (): (() => void) => {
	const onHashChange = (): void => {
		current = readRoute();
	};

	// A `pushState` above does not fire `hashchange`, so `write` sets the store itself and this
	// listener exists for the navigations the browser makes: back, forward, and a link.
	globalThis.addEventListener('hashchange', onHashChange);
	globalThis.addEventListener('popstate', onHashChange);

	return () => {
		globalThis.removeEventListener('hashchange', onHashChange);
		globalThis.removeEventListener('popstate', onHashChange);
	};
};

// ── The grid's state, kept across a visit to one file ────────────────────────

const GRID_KEY = 'prusa-connect-printer-explorer.grid';

/**
 * Remembers the grid as it stood when a row's View Details was pressed.
 *
 * The details route carries the printer and the path and nothing else (ui §1), so the grid's
 * query, filters, sort, page and selected printer have to be kept beside it. `‹ Back to files`
 * reads this and returns to exactly that address, which is what makes FR-50 true for a link
 * opened in a new tab as well as for one followed in this one.
 */
export const rememberGrid = (hash: string): void => {
	try {
		globalThis.sessionStorage?.setItem(GRID_KEY, hash);
	} catch {
		// A browser with storage refused keeps the address in the page and loses it on a
		// reload, which is a smaller failure than a screen that will not draw.
	}
};

/** The grid as it last stood, or the default view. */
export const recallGrid = (): string => {
	try {
		return globalThis.sessionStorage?.getItem(GRID_KEY) ?? '#/';
	} catch {
		return '#/';
	}
};
