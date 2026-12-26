<script lang="ts">
	// Screen 1: the landing page.
	//
	// Left pane: the printer list and the live view of the selected printer, refreshed every
	// 2.5 s from `/printers` and `/live`. Right pane: the results grid, which refreshes only
	// when its own parameters change — a left-pane refresh never moves it, never re-fetches it
	// and never closes a dialog (FR-105).
	//
	// There is no page reload anywhere on this screen: a refresh replaces bands A to C in place
	// and the grid keeps its scroll position.
	import { onMount } from 'svelte';

	import type { LiveAnswer, PrinterList, PrinterRow } from './api';
	import { moduleApi } from './api';
	import FilesGrid from './files-grid.svelte';
	import { heldHost } from './host';
	import LivePane from './live-pane.svelte';
	import PrinterListPane from './printer-list.svelte';
	import { gridOf, writeExplorer } from './router.svelte';

	let { params } = $props<{ params: URLSearchParams }>();

	const host = heldHost();
	const api = moduleApi(host);
	const t = host.t;

	/** The refresh interval FR-105 fixes: never faster than 2 s, never slower than 3 s. */
	const REFRESH_MS = 2500;

	let printers = $state<PrinterRow[]>([]);
	let enabledCount = $state(0);
	let listState = $state<'loading' | 'ready' | 'error'>('loading');
	let listToken = 0;

	let live = $state<LiveAnswer | null>(null);
	let liveUnreadable = $state(false);
	let liveToken = 0;

	let toggling = $state('');
	let toggleFailure = $state(false);

	let ticker: ReturnType<typeof setInterval> | undefined;

	/**
	 * The printer being watched. A missing `printer` means nothing is selected, except that a
	 * caller who can see exactly one printer is watching it (FR-101).
	 */
	const selectedId = $derived(params.get('printer') ?? (printers.length === 1 ? printers[0].id : ''));

	const selected = $derived(printers.find((one) => one.id === selectedId) ?? null);

	const loadPrinters = async (): Promise<void> => {
		const mine = (listToken += 1);

		try {
			const held: PrinterList = await api.listPrinters();
			if (mine !== listToken) return;

			printers = held.printers;
			enabledCount = held.enabled_count;
			listState = 'ready';
		} catch {
			if (mine !== listToken) return;

			listState = 'error';
		}
	};

	const loadLive = async (printerId: string): Promise<void> => {
		const mine = (liveToken += 1);

		try {
			const held = await api.readLive(printerId);
			if (mine !== liveToken) return;

			live = held;
			liveUnreadable = false;
		} catch {
			if (mine !== liveToken) return;

			// The last state the host reported stays on screen; the pane says it is not
			// answering and what it last said, rather than guessing a new word.
			liveUnreadable = true;
		}
	};

	/** One tick: the list, and the live view when a printer is selected. */
	const refresh = async (): Promise<void> => {
		await loadPrinters();

		const watching = selectedId;
		if (watching === '') {
			live = null;
			liveUnreadable = false;

			return;
		}

		await loadLive(watching);
	};

	const start = (): void => {
		if (ticker !== undefined) return;

		ticker = setInterval(() => {
			// A hidden tab asks nothing: the interval pauses and resumes when it is shown.
			if (document.hidden) return;

			void refresh();
		}, REFRESH_MS);
	};

	const stop = (): void => {
		if (ticker === undefined) return;

		clearInterval(ticker);
		ticker = undefined;
	};

	onMount(() => {
		void refresh();
		start();

		const onVisibility = (): void => {
			if (document.hidden) stop();
			else {
				start();
				void refresh();
			}
		};

		document.addEventListener('visibilitychange', onVisibility);

		const onAbort = (): void => {
			stop();
		};

		host.signal.addEventListener('abort', onAbort, { once: true });

		return () => {
			stop();
			document.removeEventListener('visibilitychange', onVisibility);
			host.signal.removeEventListener('abort', onAbort);
			liveToken += 1;
			listToken += 1;
		};
	});

	// A printer chosen in the list is watched at once, without waiting for the next tick.
	$effect(() => {
		const watching = selectedId;

		if (watching === '') return;

		void loadLive(watching);
	});

	const select = (printerId: string): void => {
		const next = gridOf(params);
		next.set('printer', printerId);
		writeExplorer(next);
	};

	const toggle = async (printerId: string, enabled: boolean): Promise<void> => {
		toggling = printerId;
		toggleFailure = false;

		try {
			const held = await api.setPrinterEnabled({ id: printerId, enabled });
			printers = held.printers;
			enabledCount = held.enabled_count;
		} catch {
			toggleFailure = true;
		}

		toggling = '';
	};

	/** A print was sent: the pane follows the printer the command went to (FR-106). */
	const started = (printerId: string): void => {
		select(printerId);
		void refresh();
	};
</script>

<div class="explorer">
	<aside class="left">
		{#if listState === 'error'}
			<div class="failed">
				<p>{t('state.error.title')}</p>
				<button type="button" onclick={() => void loadPrinters()}>{t('state.error.retry')}</button>
			</div>
		{:else}
			<PrinterListPane
				printers={printers}
				selectedId={selectedId}
				toggling={toggling}
				onselect={select}
				ontoggle={(id, on) => void toggle(id, on)}
			/>

			{#if toggleFailure}
				<p class="failure">{t('printers.toggle_failed')}</p>
			{/if}

			<LivePane printer={selected} {live} unreadable={liveUnreadable} />
		{/if}
	</aside>

	<section class="right">
		<FilesGrid {params} {printers} onstarted={started} />
	</section>
</div>

<style>
	.explorer {
		display: grid;
		grid-template-columns: minmax(300px, 360px) minmax(0, 1fr);
		gap: 0;
		height: 100%;
		min-height: 0;
	}

	/* The pane scrolls on its own, and a refresh in it never moves the grid (FR-105). */
	.left {
		display: flex;
		flex-direction: column;
		min-height: 0;
		min-width: 0;
		padding-right: 16px;
		border-right: 1px solid var(--pe-line);
		overflow-y: auto;
	}

	.right {
		display: flex;
		flex-direction: column;
		min-height: 0;
		min-width: 0;
		padding-left: 16px;
	}

	.failed {
		padding: 12px 0;
	}

	.failed p {
		margin: 0 0 8px;
	}

	.failed button {
		padding: 6px 12px;
		border: 1px solid var(--pe-line-strong);
		border-radius: 6px;
		background: var(--pe-panel);
		color: var(--pe-ink);
		font: inherit;
		cursor: pointer;
	}

	.failure {
		margin: 8px 0 0;
		color: var(--pe-quiet);
		font-size: 12px;
	}
</style>
