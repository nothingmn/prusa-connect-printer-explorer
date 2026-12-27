// The module's own routes, reached through the host's client.
//
// `host.client` is the app's PrusaConnect in session mode, so the credential is the cookie the
// browser already holds and the core authorizes every request. Nothing here calls `fetch`: a
// bundle has no token and no other way out.
//
// The paths are absolute because that is what the transport builds a URL from, and the
// namespace in them is the one this bundle was installed under. The manifest names no
// namespace — the host derives it from the module path the operator installed — so it is read
// off `host.pageHref`, which is the host writing it: `/m/<namespace>/<path>`.
import type { Operation, OperationRequest } from '@prusa/connect';
import type { ModuleHost } from '@prusa/connect-ui/slots';

/**
 * One printer in the list. `printerRow` in views.go.
 *
 * `state` is the printer's own word, quoted and never interpreted: `FINISHED`, `PRINTING`,
 * `IDLE`. `not_enabled_reason` is `operator` or `setting` — the two words the module writes
 * (§9.3), which is what lets the row say which of the two switched it off.
 */
export interface PrinterRow {
	id: string;
	name: string;
	model?: string;
	firmware?: string;
	state: string;
	connected: boolean;
	enabled: boolean;
	not_enabled_reason: string | null;
	index: IndexLine;
	storage: string;
	grant: GrantLine;
	can_toggle: boolean;
}

/** One printer's index, as the list and the count line read it. */
export interface IndexLine {
	state: string;
	files: number;
	folders: number;
	completed_at: string | null;
	deferred_folders: number;
	building: boolean;
}

/**
 * This module's own grant on one printer. When it is missing the row carries the paste-ready
 * request, which is the one thing a person can act on (FR-74).
 */
export interface GrantLine {
	held: boolean;
	subject?: string;
	request?: string;
}

/** GET /printers and POST /printers: the caller's own list, filtered. */
export interface PrinterList {
	printers: PrinterRow[];
	count: number;
	enabled_count: number;
}

/** GET /files: one page of rows and everything the grid's own bands need. */
export interface FilesAnswer {
	files: FileRow[];
	page: number;
	pages: number;
	page_size: number;
	total: number;
	matched: number;
	index: GridIndex;
	materials: string[];
	printers: GridPrinter[];
}

/** The count line's own block, served from `/files` rather than `/status` (DSG-30). */
export interface GridIndex {
	files: number;
	printers: number;
	building: boolean;
	completed_at: string | null;
	unmatched_history: number;
	storage: string;
	connection: string;
	/** Which build of each printer's index is live, and when its last full pass completed. */
	generation: number;
	full_pass_at: string | null;
	/** Whether a new generation is being built beside the live one (PMC-06). */
	rebuild_staged: boolean;
}

/** GET /status: one row per printer and a module-wide total (FR-96). */
export interface StatusAnswer {
	printers: StatusPrinter[];
	totals: StatusTotals;
}

/** One printer's counters: its index figures and its deep-read figures. */
export interface StatusPrinter {
	id: string;
	name: string;
	files: number;
	folders: number;
	generation: number;
	full_pass_at: string | null;
	rebuild_staged: boolean;
	storage: string;
	connection: string;
	enrich: StatusEnrich;
}

/** The deep tier's counters, per printer: what it has read and what is waiting. */
export interface StatusEnrich {
	head: { requests: number; bytes: number };
	full: { requests: number; bytes: number };
	queue_depth: number;
	off_reason: string | null;
	skipped: number;
}

/** The module-wide line, computed over the caller's visible and enabled set. */
export interface StatusTotals {
	printers: number;
	files: number;
	raw_documents: number;
	requests: number;
	bytes: number;
	enrich_on: boolean;
	off_reason: string | null;
}

/**
 * One of the five PrusaLink slots (ui §8, data model §16).
 *
 * `host` is the sanitised address and never the value the operator typed, `password_set` says
 * whether a credential is stored and never what it is, and `reason` carries a refused address's
 * own code and sentence.
 */
export interface BridgeView {
	slot: number;
	host?: string;
	configured: boolean;
	user?: string;
	password_set: boolean;
	state: string;
	status: string;
	reason: { code: string; sentence: string } | null;
	printer: { id: string; name: string } | null;
	prefs: BridgePrefs;
	/** The prepopulate hint an empty slot offers with a copy button (FR-118). */
	suggested_host?: string;
}

/** The four per-bridge working choices an operator changes (FR-116). */
export interface BridgePrefs {
	enabled: boolean;
	head_read: boolean;
	full_read: boolean;
	daily_mb: number;
}

/** GET and POST /bridges: the five slots and the two counts the heading line states. */
export interface BridgesAnswer {
	slots: BridgeView[];
	count: number;
	bound: number;
	configured: number;
	/** The caller's own `operate_resource` answer on this module, which is what POST asks. */
	can_change: boolean;
}

/** One bridge's change: the slot, and whichever of the four values moved. */
export interface BridgeChange {
	slot: number;
	enabled?: boolean;
	head_read?: boolean;
	full_read?: boolean;
	daily_mb?: number;
}

/** One row of the grid's printer filter, over the caller's visible and enabled set. */
export interface GridPrinter {
	id: string;
	name: string;
	files: number;
}

/**
 * One grid row: the eight columns and the two decisions behind Start Print.
 *
 * `duration_seconds` is the estimate from the name, falling back to the last actual duration;
 * `duration_source` says which, which is what the cell's `printed` word follows.
 */
export interface FileRow {
	path: string;
	folder: string;
	display_name: string;
	printer_id: string;
	printer_name: string;
	material: string | null;
	modified: string;
	last_printed_at: string | null;
	duration_seconds: number | null;
	duration_source: string | null;
	times_printed: number;
	printing_now: boolean;
	extension: string;
	thumbnail: string;
	printable: Printable;
	size_bytes: number;
}

/** FR-44's answer for one row: whether Start Print is drawn, and the one reason it is not. */
export interface Printable {
	allowed: boolean;
	reason: string | null;
	device_record_age_seconds: number | null;
}

/** GET /file: the record, its slicer configuration and its history. */
export interface FileAnswer {
	file: FileDetail;
	slicer: SlicerAnswer;
	history: HistoryRow[];
	groups_note: { sha256: string };
	printable: FilePrintable;
}

/** One file, with its folder rendered for display. */
export interface FileDetail {
	path: string;
	folder: string;
	short_name: string;
	display_name: string;
	printer_id: string;
	printer_name: string;
	size_bytes: number;
	modified: string;
	read_only: boolean;
	extension: string;
	material: string | null;
	nozzle_mm: number | null;
	layer_height_mm: number | null;
	printer_model: string | null;
	estimated_seconds: number | null;
	filament_g: number | null;
	config_state: string;
	config_keys: number;
	tool_changes: number | null;
	tools_used: number[];
	sha256: string | null;
	has_thumbnail: string;
	times_printed: number;
	last_printed_at: string | null;
	last_outcome: string | null;
	last_duration_seconds: number | null;
	total_print_seconds: number;
	folder_read_at: string;
	version: string;
}

/**
 * The configuration block, its eight sections and the rest.
 *
 * `sections` is keyed by the module's own section names — `filament`, `layers`, `supports`,
 * `adhesion`, `surface`, `speed`, `temperatures`, `multi` — and `duplicates` counts the keys
 * the file wrote more than once, which the cell marks rather than hides.
 */
export interface SlicerAnswer {
	state: string;
	keys: number;
	read_at: string | null;
	source: string;
	complete: boolean;
	sections: Record<string, Record<string, string>>;
	everything_else: Record<string, string>;
	duplicates?: Record<string, number>;
}

/** One print of one file, as the history grid lists it. */
export interface HistoryRow {
	job_id: string;
	device_job_id: string;
	started: string;
	ended: string | null;
	duration_seconds: number | null;
	outcome: string;
	state: string;
}

/** The details page's Start Print answer, with the confirmation it carries. */
export interface FilePrintable {
	allowed: boolean;
	reason: string | null;
	confirmation?: { nonce: string; expires_at: string };
}

/** GET /live: band B only — the printer, the running job, and the identity of its file. */
export interface LiveAnswer {
	printer: LivePrinter;
	job: LiveJob | null;
	file: LiveFile | null;
}

/** One printer as the host reports it now. */
export interface LivePrinter {
	id: string;
	name: string;
	model?: string;
	firmware?: string;
	state: string;
	connected: boolean;
	storage: string;
	index: IndexLine;
	grant: GrantLine;
}

/** The print on the bed: the job's own number, its progress and what it is printing. */
export interface LiveJob {
	id: string;
	device_job_id: string;
	state: string;
	progress: number;
	time_remaining_seconds: number;
	started: string;
	path: string;
	display_name: string;
}

/**
 * The identity of the file a running job names — and not the file. Band C asks `/file` once
 * per `version` and reuses that answer while the same file prints (DSG-13).
 */
export interface LiveFile {
	printer_id: string;
	path: string;
	version: string;
	present: boolean;
}

/** GET /printer-state: one device read, at the moment the line is shown (FR-92). */
export interface StateAnswer {
	state: string;
	read_at: string;
}

/** POST /print: what the command did, and the printer's own answer to the read-back. */
export interface PrintAnswer {
	outcome: string;
	printer_state: string;
	read_at: string;
	job_id: string | null;
	device_job_id: string | null;
}

/** One printer's switch: the body POST /printers reads. */
export interface EnabledRequest {
	id: string;
	enabled: boolean;
}

const operation = (
	id: string,
	method: Operation['method'],
	path: string,
	response: Operation['response'],
	body?: string,
): Operation => ({ id, method, path, response, anonymous: false, ...(body ? { body } : {}) });

/**
 * The routes this module's screens drive.
 *
 * The last one is not the module's: the host's own device thumbnail route, which the preview
 * asks with the caller's session when the module answers `PREVIEW_UNAVAILABLE` (PMC-02). It
 * goes through the same transport so its 401, 403 and 404 can be told apart — an `<img
 * src>` shows one broken picture for all three, and the placeholder has to name which.
 */
const routes = (namespace: string) => {
	const base = `/api/v1/modules/${namespace}`;

	return {
		listPrinters: operation('list-printers', 'GET', `${base}/printers`, 'json'),
		setPrinterEnabled: operation('set-printer-enabled', 'POST', `${base}/printers`, 'json', 'application/json'),
		listBridges: operation('list-bridges', 'GET', `${base}/bridges`, 'json'),
		setBridge: operation('set-bridge', 'POST', `${base}/bridges`, 'json', 'application/json'),
		listFiles: operation('list-files', 'GET', `${base}/files`, 'json'),
		readFile: operation('read-file', 'GET', `${base}/file`, 'json'),
		readLive: operation('read-live', 'GET', `${base}/live`, 'json'),
		readPrinterState: operation('read-printer-state', 'GET', `${base}/printer-state`, 'json'),
		readStatus: operation('read-status', 'GET', `${base}/status`, 'json'),
		readThumbnail: operation('read-thumbnail', 'GET', `${base}/thumbnail`, 'raw'),
		startPrint: operation('start-print', 'POST', `${base}/print`, 'json', 'application/json'),
		deviceThumbnail: operation('device-thumbnail', 'GET', '/api/v1/devices/{id}/files/thumbnail', 'raw'),
	};
};

/** What a caller sends: the generated clients narrow this; the transport works at this width. */
export interface Call extends OperationRequest {}

/** The query the grid sends. Every value is a string already; the route owns the vocabulary. */
export interface FilesQuery {
	[param: string]: string | undefined;
}

/**
 * The screens' whole surface on the module. Every call carries the host's signal, so a person
 * who signs out stops the requests they started.
 */
export const moduleApi = (host: ModuleHost) => {
	const held = routes(namespaceOf(host));
	const transport = host.client.transport;

	return {
		namespace: namespaceOf(host),

		listPrinters: () => transport.call<PrinterList>(held.listPrinters, {}, host.signal),

		/** The answer to a refused toggle is the route's own refusal; nothing is guessed here. */
		setPrinterEnabled: (body: EnabledRequest) =>
			transport.call<PrinterList>(held.setPrinterEnabled, { body }, host.signal),

		/** The five PrusaLink slots: one request, and no device read of its own (ui §8.1). */
		listBridges: () => transport.call<BridgesAnswer>(held.listBridges, {}, host.signal),

		/** One slot's four choices. The answer is the whole screen's state, read back. */
		setBridge: (body: BridgeChange) =>
			transport.call<BridgesAnswer>(held.setBridge, { body }, host.signal),

		/** The counters the Explorer's tier line reads: what the deep tier has read and queued. */
		readStatus: () => transport.call<StatusAnswer>(held.readStatus, {}, host.signal),

		listFiles: (query: FilesQuery) =>
			transport.call<FilesAnswer>(held.listFiles, { query }, host.signal),

		readFile: (printer: string, path: string) =>
			transport.call<FileAnswer>(held.readFile, { query: { printer, path } }, host.signal),

		readLive: (printer: string) =>
			transport.call<LiveAnswer>(held.readLive, { query: { printer } }, host.signal),

		readPrinterState: (printer: string, path: string) =>
			transport.call<StateAnswer>(held.readPrinterState, { query: { printer, path } }, host.signal),

		/** The module's own relay. A `Response`, whose status is what the placeholder branches on. */
		readThumbnail: (printer: string, path: string) =>
			transport.call<Response>(held.readThumbnail, { query: { printer, path } }, host.signal),

		/** The host's device thumbnail route, with the caller's own session. */
		deviceThumbnail: (id: string, path: string) =>
			transport.call<Response>(held.deviceThumbnail, { path: { id }, query: { path } }, host.signal),

		startPrint: (printer: string, path: string, nonce: string) =>
			transport.call<PrintAnswer>(held.startPrint, { body: { printer, path, nonce } }, host.signal),
	};
};

/**
 * The namespace this module is installed under, out of the host's own spelling of one of its
 * addresses. A module is not told its namespace and must not choose one, so the address is
 * the way to read it.
 */
const namespaceOf = (host: ModuleHost): string => {
	const parts = host.pageHref('files').split('/').filter(Boolean);
	const namespace = parts[1];

	if (!namespace) {
		throw new Error(`this module was given no namespace: pageHref answered ${host.pageHref('files')}`);
	}

	return namespace;
};

/**
 * The last segment of a refusal's code.
 *
 * A registered code is `domain/REASON`, and the domain is derived from the module's own path,
 * so a screen that compared the whole code would break the day the module moved. The reason is
 * the part that means something to a reader here.
 */
export const reasonOf = (code: string | undefined): string => (code ?? '').split('/').pop() ?? '';
