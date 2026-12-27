<script lang="ts">
	// The right pane: the results grid, exactly as ui §3.4 to §3.10 lock it.
	//
	// Search first, with a 250 ms debounce and `q` in the URL; the printer filter only when the
	// caller can see more than one printer; the count line drawn from `/files`' own `index`
	// block, never from `/status` (DSG-30); eight columns in one order with their filters under
	// their headers and their sort controls inside them; 25 rows; the paging band bottom right.
	//
	// The grid asks `/files` again when its parameters change and at no other time: a left-pane
	// refresh never re-fetches it, so scroll position and an open dialog survive (FR-105).
	import { onMount } from 'svelte';

	import type { FileRow, FilesAnswer, PrinterRow, StatusAnswer } from './api';
	import { moduleApi } from './api';
	import { agoText, countText, dateText, dateTimeText, durationText, middleCut, DASH } from './format';
	import { heldHost } from './host';
	import Pager from './pager.svelte';
	import { refusalText } from './printable';
	import { bridgesHash, detailsHash, filesQueryOf, gridOf, rememberGrid, writeExplorer } from './router.svelte';
	import StartPrint from './start-print.svelte';
	import Thumbnail from './thumbnail.svelte';

	interface Props {
		params: URLSearchParams;
		printers: PrinterRow[];
		/** Told which printer a print went to, so the live pane can follow it (FR-106). */
		onstarted: (printerId: string) => void;
	}

	let { params, printers, onstarted }: Props = $props();

	const host = heldHost();
	const api = moduleApi(host);
	const t = host.t;

	let answer = $state<FilesAnswer | null>(null);
	let loading = $state(true);
	let failed = $state(false);
	let first = true;
	let token = 0;

	/**
	 * The counters the tier line reads (FR-96): what the light index holds and what the deep tier
	 * has read and queued. `/status` is asked once per grid load, never on the grid's 2.5 s cadence,
	 * and the count line itself still comes from `/files` alone (DSG-30).
	 */
	let status = $state<StatusAnswer | null>(null);
	let statusFailed = $state(false);

	/** The dialog, while it is open: the row it was opened for. */
	let asking = $state<{ printer: string; path: string; state: string } | null>(null);

	let searchField = $state<HTMLInputElement | null>(null);
	let searchText = $state('');
	let debounce: ReturnType<typeof setTimeout> | undefined;

	// The field follows the address: a clear control, a back navigation and a shared link all
	// arrive as a `q`, and the field has to show what the grid is showing. While a keystroke is
	// still inside the debounce the field is the truth, so this stands aside.
	$effect(() => {
		const wanted = params.get('q') ?? '';

		if (debounce !== undefined) return;
		if (wanted !== searchText) searchText = wanted;
	});

	// ── the parameters ─────────────────────────────────────────────────────────

	const query = $derived(filesQueryOf(params).toString());

	const filtersOn = $derived(
		['material', 'modified', 'last', 'duration', 'count'].some((key) => (params.get(key) ?? '') !== ''),
	);

	const searching = $derived((params.get('q') ?? '') !== '');

	const materialValues = $derived(
		(params.get('material') ?? '')
			.split(',')
			.map((one) => one.trim())
			.filter((one) => one !== ''),
	);

	const printerValues = $derived(
		(params.get('printer_filter') ?? '')
			.split(',')
			.map((one) => one.trim())
			// `all` is the word a hand-written address may carry, and it means every printer.
			.filter((one) => one !== '' && one !== 'all'),
	);

	const sortKey = $derived(params.get('sort') ?? 'filename');
	const sortDir = $derived(params.get('dir') === 'desc' ? 'desc' : 'asc');
	const page = $derived(Number.parseInt(params.get('page') ?? '1', 10) || 1);

	const enabledCount = $derived(printers.filter((one) => one.enabled).length);

	/** Writes one decision into the address bar. Every change returns the grid to page 1. */
	const decide = (patch: Record<string, string | null>, mode: 'push' | 'replace' = 'push'): void => {
		const next = gridOf(params);

		for (const [key, value] of Object.entries(patch)) {
			if (value === null || value === '') next.delete(key);
			else next.set(key, value);
		}

		if (!('page' in patch)) next.delete('page');

		writeExplorer(next, mode);
	};

	// ── the request ────────────────────────────────────────────────────────────

	const load = async (want: string): Promise<void> => {
		const mine = (token += 1);

		if (first) loading = true;

		try {
			const next = await api.listFiles(Object.fromEntries(new URLSearchParams(want)));
			if (mine !== token) return;

			answer = next;
			failed = false;
		} catch {
			if (mine !== token) return;

			answer = null;
			failed = true;
		}

		loading = false;
		first = false;
	};

	/**
	 * The tier figures: the deep read's counters, which `/files` does not carry and `/status`
	 * does. A failed read leaves the last answer on screen and does not fail the grid.
	 */
	const loadStatus = async (): Promise<void> => {
		try {
			status = await api.readStatus();
			statusFailed = false;
		} catch {
			statusFailed = true;
		}
	};

	$effect(() => {
		const want = query;

		void load(want);
		void loadStatus();
	});

	onMount(() => {
		// Focused on the first load when the URL carries no query (FR-9).
		if (!searching) searchField?.focus();

		return () => clearTimeout(debounce);
	});

	// ── the search field ───────────────────────────────────────────────────────

	const applySearch = (value: string): void => {
		decide({ q: value.trim() === '' ? null : value }, 'replace');
	};

	const onSearchInput = (event: Event): void => {
		searchText = event.currentTarget instanceof HTMLInputElement ? event.currentTarget.value : searchText;

		clearTimeout(debounce);
		debounce = setTimeout(() => {
			debounce = undefined;
			applySearch(searchText);
		}, 250);
	};

	const onSearchKey = (event: KeyboardEvent): void => {
		if (event.key === 'Enter') {
			event.preventDefault();
			clearTimeout(debounce);
			debounce = undefined;
			applySearch(searchText);

			return;
		}

		if (event.key === 'Escape') {
			event.preventDefault();
			clearTimeout(debounce);
			debounce = undefined;
			searchText = '';
			decide({ q: null });
		}
	};

	const clearSearch = (): void => {
		clearTimeout(debounce);
		debounce = undefined;
		searchText = '';
		decide({ q: null });
		searchField?.focus();
	};

	// ── the body's state ───────────────────────────────────────────────────────

	type Body = 'error' | 'no-printers' | 'no-enabled' | 'building' | 'empty' | 'read-failed' | 'no-match' | 'grid';

	const body = $derived.by((): Body => {
		if (failed) return 'error';
		if (printers.length === 0) return 'no-printers';
		if (enabledCount === 0) return 'no-enabled';
		if (answer === null) return 'grid';

		const index = answer.index;

		// The first pass, with nothing completed yet: files found and folders read, never a
		// fraction of a total the module cannot know (FR-65).
		if (index.building && index.files === 0) return 'building';

		if (!index.building && index.files === 0) {
			// A first pass that ended with nothing read is not empty storage, and the two are
			// never drawn as each other.
			return index.connection === 'not answering' ? 'read-failed' : 'empty';
		}

		if (answer.matched === 0) return 'no-match';

		return 'grid';
	});

	const folderCount = $derived(printers.reduce((total, one) => total + one.index.folders, 0));
	const granted = $derived(printers.filter((one) => !one.grant.held));

	// ── the count line ─────────────────────────────────────────────────────────

	const countLine = $derived.by((): string => {
		if (printers.length === 0) return t('count.none_visible');
		if (enabledCount === 0) return t('count.none_enabled');

		if (failed) return t('count.unknown');

		const got = answer;
		if (got === null) return '…';

		const index = got.index;
		const fleet = got.printers.length > 1;

		if (index.building) return t('count.building', { files: index.files });

		if (granted.length > 0) return t('count.grant_missing', { files: index.files });

		// The last read, when it is not current: a stick that is out and a printer that stopped
		// answering both keep their index, and the line says how old it is (FR-93).
		const when = index.completed_at ? agoText(t, index.completed_at) : null;

		if (index.storage === 'absent' && when !== null) {
			return t('count.stick_out', { files: index.files, when });
		}

		if (index.connection === 'not answering' && when !== null) {
			return t('count.not_answering', { files: index.files, when });
		}

		// An empty storage is `0 files`; only a first pass that ended with nothing read is the
		// failed sentence, and the two are never drawn as each other.
		if (index.files === 0 && index.connection === 'not answering') return t('count.first_failed');

		const narrowed = searching || filtersOn || printerValues.length > 0;

		if (narrowed) {
			return fleet
				? t('count.matched_fleet', { matched: got.matched, files: index.files, printers: got.printers.length })
				: t('count.matched', { matched: got.matched, files: index.files });
		}

		if (when !== null) {
			// The generation's own line (FR-120, PMC-06): the last full pass, and the word
			// `rebuilding` while a new generation is being built beside the live one. An older
			// index carries no full-pass instant, so the read time stands in rather than nothing.
			const pass = index.full_pass_at !== null ? agoText(t, index.full_pass_at) : null;

			if (pass !== null) {
				if (index.rebuild_staged) {
					return fleet
						? t('count.rebuilt_fleet', { files: index.files, printers: got.printers.length, when: pass })
						: t('count.rebuilt', { files: index.files, when: pass });
				}

				return fleet
					? t('count.full_pass_fleet', { files: index.files, printers: got.printers.length, when: pass })
					: t('count.full_pass', { files: index.files, when: pass });
			}

			return fleet ? t('count.read_fleet', { files: index.files, printers: got.printers.length, when }) : t('count.read', { files: index.files, when });
		}

		return fleet ? t('count.files_fleet', { files: index.files, printers: got.printers.length }) : t('count.files', { files: index.files });
	});

	/**
	 * The two tiers in one line: which generation is live, whether its light index is complete, and
	 * how far the deep reads have got (FR-119 to FR-122).
	 *
	 * The light half is the `/files` index block's own figures; the deep half is `/status`'s
	 * counters, because a file's head read is a fact only that route counts.
	 */
	const tierLine = $derived.by((): string => {
		const got = answer;
		if (got === null) return '';

		const index = got.index;

		let light = t('tier.light.none');
		if (index.building) light = t('tier.light.building');
		else if (index.completed_at !== null) light = t('tier.light.complete');

		let deep = t('tier.unknown');

		if (status !== null && !statusFailed) {
			if (!status.totals.enrich_on) {
				deep = t('tier.deep.off');
			} else {
				let done = 0;
				let queued = 0;

				for (const printer of status.printers) {
					done += printer.enrich.head.requests;
					queued += printer.enrich.queue_depth;
				}

				if (queued > 0 && done > 0) {
					deep = t('tier.deep.progress', { done: countText(done), queued: countText(queued) });
				} else if (queued > 0) {
					deep = t('tier.deep.queued', { queued: countText(queued) });
				} else {
					deep = t('tier.deep.done', { done: countText(done) });
				}
			}
		}

		return index.generation > 0
			? t('tier.line', { generation: countText(index.generation), light, deep })
			: t('tier.line_no_generation', { light, deep });
	});

	const unmatchedLine = $derived(
		answer !== null && answer.index.unmatched_history > 0
			? t('count.unmatched', { count: answer.index.unmatched_history })
			: '',
	);

	// ── column controls ────────────────────────────────────────────────────────

	const sortBy = (key: string): void => {
		const direction = key === sortKey ? (sortDir === 'asc' ? 'desc' : 'asc') : 'asc';

		// The default sort is not written into the URL, so a bare address always means it.
		if (key === 'filename' && direction === 'asc') decide({ sort: null, dir: null });
		else decide({ sort: key, dir: direction });
	};

	const sortState = (key: string): 'ascending' | 'descending' | 'none' =>
		key === sortKey ? (sortDir === 'asc' ? 'ascending' : 'descending') : 'none';

	const sortMark = (key: string): string =>
		key === sortKey ? (sortDir === 'asc' ? '▲' : '▼') : '↕';

	const toggleMaterial = (value: string, on: boolean): void => {
		const next = on ? [...new Set([...materialValues, value])] : materialValues.filter((one) => one !== value);
		decide({ material: next.length > 0 ? next.join(',') : null });
	};

	/**
	 * A printer is in the narrowing unless one has been taken out of it: the resting state is
	 * every printer, so every box is ticked while the address says nothing.
	 */
	const printerChosen = (id: string): boolean => printerValues.length === 0 || printerValues.includes(id);

	const togglePrinter = (value: string, on: boolean): void => {
		const all = (answer?.printers ?? []).map((one) => one.id);
		const now = printerValues.length === 0 ? all : printerValues;
		const next = on ? [...new Set([...now, value])] : now.filter((one) => one !== value);

		// Nothing left ticked, or everything ticked again, is the same picture as `all printers`.
		if (next.length === 0 || next.length >= all.length) decide({ printer_filter: null });
		else decide({ printer_filter: next.join(',') });
	};

	const materialText = $derived(
		materialValues.length === 0
			? t('filter.any')
			: materialValues.length === 1
				? materialValues[0] === 'none'
					? t('filter.material.none')
					: materialValues[0]
				: t('filter.material.chosen', { count: materialValues.length }),
	);

	const printerText = $derived(
		printerValues.length === 0
			? t('filter.printers.all')
			: t('filter.printers.chosen', { count: printerValues.length }),
	);

	/** The one line beside a disabled Start Print, in FR-44's five reasons. */
	const reasonOfRow = (row: FileRow): string =>
		refusalText(t, row.printable.reason, stateOf(row.printer_id));

	const stateOf = (printerId: string): string => printers.find((one) => one.id === printerId)?.state ?? '';

	/**
	 * The filename's second line: the folder, prefixed with the printer's name and an em dash
	 * once there is a fleet, because two printers' rows then sit in one list (FR-99).
	 */
	const folderOf = (row: FileRow): string =>
		printers.length > 1 ? t('row.folder_with_printer', { printer: row.printer_name, folder: row.folder }) : row.folder;

	const openDialog = (row: FileRow): void => {
		asking = { printer: row.printer_id, path: row.path, state: stateOf(row.printer_id) };
	};

	const closeDialog = (outcome: 'sent' | 'none' | 'cancelled'): void => {
		const went = outcome === 'sent' ? asking?.printer : undefined;
		asking = null;

		if (went) onstarted(went);
	};

	/** Where one page of the grid sits, so a page number can be a link and not a button. */
	const pageHref = (wanted: number): string => {
		const next = gridOf(params);

		if (wanted <= 1) next.delete('page');
		else next.set('page', String(wanted));

		return `#/?${next.toString()}`;
	};

	const clearAll = (): void => {
		writeExplorer(new URLSearchParams(), 'push');
		searchText = '';
	};
</script>

<section class="grid">
	<div class="toprow">
		<a class="bridges" href={bridgesHash}>{t('bridges.link')}</a>

		<div class="search">
			<label class="pe-visually-hidden" for="file-search">{t('search.label')}</label>
			<input
				id="file-search"
				bind:this={searchField}
				type="search"
				placeholder={t('search.placeholder')}
				value={searchText}
				disabled={body === 'building'}
				title={body === 'building' ? t('search.disabled_building') : undefined}
				oninput={onSearchInput}
				onkeydown={onSearchKey}
			/>
			{#if searchText !== ''}
				<button type="button" class="clear" aria-label={t('search.clear')} onclick={clearSearch}>✕</button>
			{/if}
		</div>

		{#if printers.length > 1}
			<details class="menu">
				<summary class:active={printerValues.length > 0} aria-label={t('filter.printers.label')}>
					{printerText}<span class="caret" aria-hidden="true">▾</span>
				</summary>
				<div class="panel">
					<button type="button" class="any" onclick={() => decide({ printer_filter: null })}>
						{t('filter.printers.all')}
					</button>
					{#each answer?.printers ?? [] as one (one.id)}
						<label>
							<input
								type="checkbox"
								checked={printerChosen(one.id)}
								onchange={(event) => togglePrinter(one.id, event.currentTarget.checked)}
							/>
							<span>{one.name}</span>
							<span class="tally">{t('filter.printers.files', { count: one.files })}</span>
						</label>
					{/each}
				</div>
			</details>
		{/if}

		<p class="counts" aria-live="polite">
			{countLine}
			{#if unmatchedLine !== ''}<span class="unmatched">{unmatchedLine}</span>{/if}
			{#if tierLine !== ''}<span class="tier">{tierLine}</span>{/if}
		</p>
	</div>

	{#if body === 'grid' && answer !== null && answer.index.building}
		<p class="pe-note">{t('state.building.note')}</p>
	{/if}
	{#if body === 'grid' && answer !== null && answer.index.storage === 'absent'}
		<p class="pe-note">{t('state.stick_out.note')}</p>
	{/if}
	{#if body === 'grid' && answer !== null && answer.index.storage !== 'absent' && answer.index.connection === 'not answering'}
		<p class="pe-note">{t('state.not_answering.note')}</p>
	{/if}

	{#if body === 'error'}
		<div class="block">
			<p class="lead">{t('state.error.title')}</p>
			<button type="button" class="retry" onclick={() => void load(query)}>{t('state.error.retry')}</button>
		</div>
	{:else if body === 'no-printers'}
		<div class="block">
			<p class="lead">{t('state.none_visible')}</p>
		</div>
	{:else if body === 'no-enabled'}
		<div class="block">
			<p class="lead">{t('state.none_enabled.title')}</p>
			<p>{t('state.none_enabled.note')}</p>
		</div>
	{:else if body === 'building'}
		<div class="block">
			<p class="lead">{t('state.building.title')}</p>
			<p>{t('state.building.count', { files: countText(answer?.index.files ?? 0), folders: countText(folderCount) })}</p>
			<div class="bar" role="progressbar" aria-label={t('state.building.title')} aria-valuetext={t('state.building.bar')}>
				<span></span>
			</div>
		</div>
	{:else if body === 'empty'}
		<div class="block">
			<p class="lead">{t('state.empty.title')}</p>
			<p>{t('state.empty.note')}</p>
		</div>
	{:else if body === 'read-failed'}
		<div class="block">
			<p class="lead">{t('state.failed.title')}</p>
			<p>{t('state.failed.note')}</p>
			{#if answer?.index.completed_at}
				<p class="quiet">{t('state.failed.last_attempt', { when: agoText(t, answer.index.completed_at) })}</p>
			{/if}
		</div>
	{:else if body === 'no-match'}
		<div class="block">
			<p class="lead">
				{searching
					? t('state.no_match.query', { query: params.get('q') ?? '' })
					: t('state.no_match.filters')}
			</p>
			<button type="button" class="retry" onclick={clearAll}>{t('state.no_match.clear')}</button>
		</div>
	{:else}
		<div class="scroll">
			<table>
				<colgroup>
					<col class="col-icon" />
					<col class="col-name" />
					<col class="col-material" />
					<col class="col-modified" />
					<col class="col-last" />
					<col class="col-duration" />
					<col class="col-count" />
					<col class="col-actions" />
				</colgroup>
				<thead>
					<tr class="headers">
						<th scope="col"><span class="pe-visually-hidden">{t('column.icon')}</span></th>
						<th scope="col" aria-sort={sortState('filename')}>
							<button type="button" class="head" onclick={() => sortBy('filename')}>
								{t('column.filename')}<span class="mark" aria-hidden="true">{sortMark('filename')}</span>
							</button>
						</th>
						<th scope="col" aria-sort={sortState('material')}>
							<button type="button" class="head" onclick={() => sortBy('material')}>
								{t('column.material')}<span class="mark" aria-hidden="true">{sortMark('material')}</span>
							</button>
						</th>
						<th scope="col" aria-sort={sortState('modified')}>
							<button type="button" class="head" onclick={() => sortBy('modified')}>
								{t('column.modified')}<span class="mark" aria-hidden="true">{sortMark('modified')}</span>
							</button>
						</th>
						<th scope="col" aria-sort={sortState('last')}>
							<button type="button" class="head" onclick={() => sortBy('last')}>
								{t('column.last_printed')}<span class="mark" aria-hidden="true">{sortMark('last')}</span>
							</button>
						</th>
						<th scope="col" aria-sort={sortState('duration')}>
							<button type="button" class="head" onclick={() => sortBy('duration')}>
								{t('column.duration')}<span class="mark" aria-hidden="true">{sortMark('duration')}</span>
							</button>
						</th>
						<th scope="col" aria-sort={sortState('count')}>
							<button type="button" class="head" onclick={() => sortBy('count')}>
								{t('column.count')}<span class="mark" aria-hidden="true">{sortMark('count')}</span>
							</button>
						</th>
						<th scope="col"><span class="plain">{t('column.actions')}</span></th>
					</tr>

					<tr class="filters">
						<td></td>
						<td></td>
						<td>
							<details class="menu">
								<summary class:active={materialValues.length > 0} aria-label={t('filter.material.label')}>
									{materialText}<span class="caret" aria-hidden="true">▾</span>
								</summary>
								<div class="panel">
									<button type="button" class="any" onclick={() => decide({ material: null })}>
										{t('filter.any')}
									</button>
									{#each answer?.materials ?? [] as value (value)}
										<label>
											<input
												type="checkbox"
												checked={materialValues.includes(value)}
												onchange={(event) => toggleMaterial(value, event.currentTarget.checked)}
											/>
											<span>{value}</span>
										</label>
									{/each}
									<label>
										<input
											type="checkbox"
											checked={materialValues.includes('none')}
											onchange={(event) => toggleMaterial('none', event.currentTarget.checked)}
										/>
										<span>{t('filter.material.none')}</span>
									</label>
								</div>
							</details>
						</td>
						<td>
							<select
								aria-label={t('filter.modified.label')}
								class:active={params.get('modified')}
								value={params.get('modified') ?? ''}
								onchange={(event) => decide({ modified: event.currentTarget.value || null })}
							>
								<option value="">{t('filter.any')}</option>
								<option value="7d">{t('filter.modified.7d')}</option>
								<option value="30d">{t('filter.modified.30d')}</option>
								<option value="12m">{t('filter.modified.12m')}</option>
								<option value="older">{t('filter.modified.older')}</option>
							</select>
						</td>
						<td>
							<select
								aria-label={t('filter.last.label')}
								class:active={params.get('last')}
								value={params.get('last') ?? ''}
								onchange={(event) => decide({ last: event.currentTarget.value || null })}
							>
								<option value="">{t('filter.any')}</option>
								<option value="never">{t('filter.last.never')}</option>
								<option value="printed">{t('filter.last.printed')}</option>
								<option value="7d">{t('filter.modified.7d')}</option>
								<option value="30d">{t('filter.modified.30d')}</option>
								<option value="12m">{t('filter.modified.12m')}</option>
							</select>
						</td>
						<td>
							<select
								aria-label={t('filter.duration.label')}
								class:active={params.get('duration')}
								value={params.get('duration') ?? ''}
								onchange={(event) => decide({ duration: event.currentTarget.value || null })}
							>
								<option value="">{t('filter.any')}</option>
								<option value="none">{t('filter.duration.none')}</option>
								<option value="lt30">{t('filter.duration.lt30')}</option>
								<option value="30to120">{t('filter.duration.30to120')}</option>
								<option value="120to360">{t('filter.duration.120to360')}</option>
								<option value="gt360">{t('filter.duration.gt360')}</option>
							</select>
						</td>
						<td>
							<select
								aria-label={t('filter.count.label')}
								class:active={params.get('count')}
								value={params.get('count') ?? ''}
								onchange={(event) => decide({ count: event.currentTarget.value || null })}
							>
								<option value="">{t('filter.any')}</option>
								<option value="never">{t('filter.count.never')}</option>
								<option value="once">{t('filter.count.once')}</option>
								<option value="2plus">{t('filter.count.2plus')}</option>
							</select>
						</td>
						<td></td>
					</tr>
				</thead>

				<tbody>
					{#if answer === null}
						{#each Array.from({ length: 25 }, (_, at) => at) as at (at)}
							<tr class="placeholder">
								<td colspan="8"></td>
							</tr>
						{/each}
					{:else}
						{#each answer.files as row (row.printer_id + '|' + row.path)}
							<tr class:printing={row.printing_now}>
								<td class="icon">
									<Thumbnail variant="icon" printer={row.printer_id} path={row.path} />
								</td>
								<td class="filename">
									<span class="name" title={row.display_name}>{middleCut(row.display_name)}</span>
									<span class="folder" title={folderOf(row)}>{middleCut(folderOf(row))}</span>
								</td>
								<td>{row.material ?? DASH}</td>
								<td title={dateTimeText(row.modified)}>{dateText(row.modified)}</td>
								<td title={row.last_printed_at ? dateTimeText(row.last_printed_at) : ''}>
									{row.last_printed_at ? agoText(t, row.last_printed_at) : t('row.never')}
								</td>
								<td class="right">
									{row.duration_seconds === null
										? DASH
										: `${durationText(row.duration_seconds)}${row.duration_source === 'printed' ? ` ${t('row.printed')}` : ''}`}
								</td>
								<td class="right">{row.times_printed}</td>
								<td class="actions">
									<button
										type="button"
										class="start"
										disabled={!row.printable.allowed}
										title={reasonOfRow(row)}
										onclick={() => openDialog(row)}>{t('row.start_print')}</button
									>
									<a
										class="details"
										href={detailsHash(row.printer_id, row.path)}
										onclick={() => rememberGrid(`#/?${gridOf(params).toString()}`)}
										>{t('row.view_details')}</a
									>
									{#if !row.printable.allowed && reasonOfRow(row) !== ''}
										<span class="why">{reasonOfRow(row)}</span>
									{/if}
								</td>
							</tr>
						{/each}
					{/if}
				</tbody>
			</table>
		</div>

		{#if body === 'grid' && answer !== null}
			<Pager
				page={answer.page}
				pages={answer.pages}
				href={pageHref}
				onpage={(next) => decide({ page: next <= 1 ? null : String(next) })}
			/>
		{:else if loading}
			<span class="pe-visually-hidden">{t('state.loading')}</span>
		{/if}
	{/if}

	{#if granted.length > 0 && body !== 'no-printers'}
		{#each granted as printer (printer.id)}
			<div class="grant">
				<p class="lead">{t('state.grant.title')}</p>
				<p>{t('state.grant.note')}</p>
				{#if printer.grant.request}
					<pre>{printer.grant.request}</pre>
					<button
						type="button"
						class="retry"
						onclick={() => {
							if (printer.grant.request) void navigator.clipboard?.writeText(printer.grant.request);
						}}>{t('state.grant.copy')}</button
					>
				{/if}
			</div>
		{/each}
	{/if}
</section>

{#if asking}
	<StartPrint printer={asking.printer} path={asking.path} stateWord={asking.state} onclose={closeDialog} />
{/if}

<style>
	.grid {
		display: flex;
		flex-direction: column;
		min-height: 0;
		min-width: 0;
	}

	.toprow {
		display: flex;
		align-items: center;
		gap: 12px;
		padding-bottom: 10px;
	}

	.search {
		position: relative;
		display: flex;
		align-items: center;
		flex: 0 1 420px;
		min-width: 240px;
		max-width: 420px;
	}

	.search input {
		width: 100%;
		height: 32px;
		padding: 0 30px 0 10px;
		border: 1px solid var(--pe-line-strong);
		border-radius: 6px;
		background: var(--pe-panel);
		color: var(--pe-ink);
		font: inherit;
	}

	.search input:disabled {
		background: var(--pe-sunken);
		color: var(--pe-off);
	}

	.clear {
		position: absolute;
		right: 4px;
		width: 24px;
		height: 24px;
		border: 0;
		border-radius: 4px;
		background: none;
		color: var(--pe-quiet);
		font-size: 13px;
		cursor: pointer;
	}

	.clear:hover {
		background: var(--pe-hover);
	}

	.counts {
		margin: 0 0 0 auto;
		white-space: nowrap;
		font-variant-numeric: tabular-nums;
	}

	.unmatched {
		display: block;
		font-size: 12px;
		color: var(--pe-quiet);
	}

	/* The tier line: which generation is live, and what the deep read has done so far. */
	.tier {
		display: block;
		font-size: 12px;
		color: var(--pe-quiet);
		font-variant-numeric: tabular-nums;
		white-space: normal;
	}

	/* The one navigation link on this screen: the Bridges screen is a hash route of this page. */
	.bridges {
		color: var(--pe-accent);
		font-size: 12px;
		text-decoration: none;
		white-space: nowrap;
	}

	.menu {
		position: relative;
	}

	.menu summary {
		display: inline-flex;
		align-items: center;
		gap: 4px;
		white-space: nowrap;
		height: 28px;
		padding: 0 8px;
		border: 1px solid var(--pe-line);
		border-radius: 4px;
		background: var(--pe-panel);
		cursor: pointer;
		list-style: none;
		font-size: 12px;
	}

	.menu summary::-webkit-details-marker {
		display: none;
	}

	.menu summary.active {
		border-color: var(--pe-accent);
		color: var(--pe-accent);
		font-weight: 600;
	}

	.caret {
		font-size: 10px;
		color: var(--pe-quiet);
	}

	.panel {
		position: absolute;
		top: calc(100% + 4px);
		left: 0;
		z-index: 20;
		display: flex;
		flex-direction: column;
		gap: 2px;
		min-width: 190px;
		max-height: 260px;
		overflow: auto;
		padding: 8px;
		border: 1px solid var(--pe-line);
		border-radius: 6px;
		background: var(--pe-panel);
		box-shadow: 0 6px 18px rgb(0 0 0 / 12%);
	}

	.panel label {
		display: flex;
		align-items: center;
		gap: 6px;
		padding: 3px 4px;
		border-radius: 4px;
		cursor: pointer;
	}

	.panel label:hover {
		background: var(--pe-hover);
	}

	.tally {
		margin-left: auto;
		color: var(--pe-quiet);
		font-size: 12px;
	}

	.any {
		padding: 3px 4px;
		border: 0;
		background: none;
		color: var(--pe-ink);
		font: inherit;
		text-align: left;
		cursor: pointer;
	}

	.any:hover {
		background: var(--pe-hover);
	}

	.scroll {
		overflow-x: auto;
		min-width: 0;
	}

	table {
		width: 100%;
		/* The eight columns' fixed widths plus the filename's 260 px minimum: below this the
		   grid scrolls sideways, and above it the filename takes the remainder (ui §3.6). */
		min-width: 1074px;
		border-collapse: collapse;
		table-layout: fixed;
		font-size: 13px;
	}

	.col-icon {
		width: 64px;
	}

	.col-material {
		width: 110px;
	}

	.col-modified {
		width: 120px;
	}

	.col-last {
		width: 140px;
	}

	.col-duration {
		width: 110px;
	}

	.col-count {
		width: 80px;
	}

	.col-actions {
		width: 190px;
	}

	thead th {
		padding: 0;
		border-bottom: 1px solid var(--pe-line);
		text-align: left;
		font-weight: 600;
		vertical-align: bottom;
	}

	.head {
		display: inline-flex;
		align-items: center;
		gap: 4px;
		width: 100%;
		padding: 6px 4px;
		border: 0;
		background: none;
		color: inherit;
		font: inherit;
		font-weight: 600;
		text-align: left;
		cursor: pointer;
	}

	.head:hover {
		background: var(--pe-hover);
	}

	.mark {
		color: var(--pe-quiet);
		font-size: 11px;
	}

	.plain {
		display: block;
		padding: 6px 4px;
	}

	.filters td {
		padding: 4px;
		border-bottom: 1px solid var(--pe-line);
	}

	.filters select {
		width: 100%;
		height: 28px;
		padding: 0 4px;
		border: 1px solid var(--pe-line);
		border-radius: 4px;
		background: var(--pe-panel);
		color: var(--pe-ink);
		font: inherit;
		font-size: 12px;
	}

	.filters select.active {
		border-color: var(--pe-accent);
		color: var(--pe-accent);
		font-weight: 600;
	}

	tbody td {
		/* Fixed at 56 px, and a cell never wraps, so the paging band does not move as rows
		   change (ui §3.6). */
		height: 56px;
		padding: 4px;
		border-bottom: 1px solid var(--pe-line);
		vertical-align: middle;
		overflow: hidden;
		white-space: nowrap;
	}

	tr.printing td {
		background: var(--pe-sunken);
	}

	.icon {
		text-align: center;
	}

	.filename {
		min-width: 260px;
	}

	.name,
	.folder {
		display: block;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	.name {
		font-weight: 500;
	}

	.folder {
		color: var(--pe-quiet);
		font-size: 12px;
	}

	.right {
		text-align: right;
		font-variant-numeric: tabular-nums;
	}

	.actions {
		text-align: right;
		white-space: normal;
	}

	.start {
		padding: 4px 8px;
		border: 1px solid var(--pe-accent);
		border-radius: 4px;
		background: var(--pe-accent);
		color: var(--pe-accent-ink);
		font: inherit;
		font-size: 12px;
		font-weight: 600;
		cursor: pointer;
	}

	.start:disabled {
		border-color: var(--pe-line);
		background: var(--pe-sunken);
		color: var(--pe-off);
		cursor: not-allowed;
	}

	.details {
		margin-left: 8px;
		color: var(--pe-accent);
		font-size: 12px;
	}

	.why {
		display: block;
		margin-top: 2px;
		color: var(--pe-quiet);
		font-size: 11px;
		line-height: 1.3;
	}

	.placeholder td {
		background: var(--pe-sunken);
		opacity: 0.5;
	}

	.block {
		padding: 40px 8px;
		text-align: center;
		color: var(--pe-ink);
	}

	.block p {
		margin: 0 0 8px;
	}

	.lead {
		font-size: 15px;
		font-weight: 600;
	}

	.bar {
		width: min(320px, 60%);
		height: 6px;
		margin: 16px auto 0;
		border-radius: 3px;
		background: var(--pe-sunken);
		overflow: hidden;
	}

	.bar span {
		display: block;
		width: 40%;
		height: 100%;
		background: var(--pe-accent);
		animation: slide 1.4s ease-in-out infinite;
	}

	@keyframes slide {
		from {
			transform: translateX(-100%);
		}

		to {
			transform: translateX(250%);
		}
	}

	.retry {
		padding: 6px 12px;
		border: 1px solid var(--pe-line-strong);
		border-radius: 6px;
		background: var(--pe-panel);
		color: var(--pe-ink);
		font: inherit;
		cursor: pointer;
	}

	.grant {
		margin-top: 12px;
		padding: 12px;
		border: 1px solid var(--pe-line);
		border-radius: 6px;
		background: var(--pe-sunken);
	}

	.grant pre {
		margin: 8px 0;
		padding: 8px;
		overflow-x: auto;
		border: 1px solid var(--pe-line);
		border-radius: 4px;
		background: var(--pe-panel);
		font-family: var(--pe-mono);
		font-size: 12px;
	}

	.quiet {
		color: var(--pe-quiet);
	}
</style>
