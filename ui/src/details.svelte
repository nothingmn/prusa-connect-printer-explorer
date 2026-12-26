<script lang="ts">
	// Screen 2: one file, top to bottom in the order ui §4.1 locks.
	//
	// The back control returns to the grid with its query, filters, sort, page and selected
	// printer intact (FR-50): the grid's address was kept when View Details was pressed, and
	// this page navigates to exactly that. A hash with a path and no printer still opens when
	// exactly one printer is visible, and otherwise draws its not-found statement rather than
	// guessing which printer the reader meant (ui §1).
	//
	// The state line under the heading is a second call — `GET /printer-state` — one device read
	// per details view, never stored in the index (FR-92). `/file` itself makes no device read.
	import type { FileAnswer, PrinterList, StateAnswer } from './api';
	import { moduleApi } from './api';
	import { clockText, durationText, joinPresent, mmText } from './format';
	import FileGroups from './file-groups.svelte';
	import { heldHost } from './host';
	import HistoryGrid from './history-grid.svelte';
	import { refusalText } from './printable';
	import { recallGrid } from './router.svelte';
	import SlicerConfig from './slicer-config.svelte';
	import StartPrint from './start-print.svelte';
	import Thumbnail from './thumbnail.svelte';

	let { params } = $props<{ params: URLSearchParams }>();

	const host = heldHost();
	const api = moduleApi(host);
	const t = host.t;

	let answer = $state<FileAnswer | null>(null);
	let reported = $state<StateAnswer | null>(null);
	let stateFailed = $state(false);
	let missing = $state(false);
	let failed = $state(false);
	let loading = $state(true);
	let asking = $state(false);

	let printerId = $state('');
	const filePath = $derived(params.get('path') ?? '');
	const back = $derived(recallGrid());

	const load = async (): Promise<void> => {
		loading = true;
		missing = false;
		failed = false;

		try {
			printerId = await printerFor();
			if (printerId === '') {
				missing = true;
				loading = false;

				return;
			}

			const held = await api.readFile(printerId, filePath);
			answer = held;
			loading = false;

			void readState();
		} catch (thrown) {
			loading = false;

			// A path nothing holds, and a path two printers hold with no printer named, are the
			// same statement to the reader; anything else is the screen failing to load (FR-68).
			const refused = thrown as { status?: number } | null;
			const code = refused?.status ?? 0;

			if (code === 404 || code === 409 || code === 0) missing = true;
			else failed = true;
		}
	};

	/**
	 * The printer to read this file on.
	 *
	 * The address names it, which is the ordinary case (DSG-06). A path alone names one only
	 * when the caller can see exactly one printer — the same rule the Explorer uses for its
	 * live pane — and with two visible printers this answers nothing and the page says so.
	 */
	const printerFor = async (): Promise<string> => {
		const named = params.get('printer') ?? '';
		if (named !== '') return named;

		const list: PrinterList = await api.listPrinters();

		return list.count === 1 ? list.printers[0].id : '';
	};

	const readState = async (): Promise<void> => {
		stateFailed = false;

		try {
			reported = await api.readPrinterState(printerId, filePath);
		} catch {
			reported = null;
			stateFailed = true;
		}
	};

	$effect(() => {
		const key = `${params.get('printer') ?? ''}|${filePath}`;

		if (key.endsWith('|')) return;

		void load();
	});

	const stateLine = $derived(
		stateFailed
			? t('details.state_unknown')
			: reported !== null && reported.state !== ''
				? t('details.state_line', { state: reported.state, when: clockText(reported.read_at) })
				: '',
	);

	const summary = $derived(
		answer
			? joinPresent([
					answer.file.material,
					answer.file.nozzle_mm === null ? null : t('details.nozzle', { value: mmText(answer.file.nozzle_mm) }),
					answer.file.layer_height_mm === null
						? null
						: t('details.layers', { value: mmText(answer.file.layer_height_mm) }),
					answer.file.printer_model,
					answer.file.estimated_seconds === null ? null : durationText(answer.file.estimated_seconds),
				])
			: '',
	);

	const why = $derived(
		answer === null ? '' : refusalText(t, answer.printable.reason, answer.file.printer_model ?? ''),
	);

	const opened = (outcome: 'sent' | 'none' | 'cancelled'): void => {
		asking = false;

		if (outcome !== 'sent') return;

		// The state line is read again, and the file with it: a job that started moves the
		// printable answer and the record's own count at the next completed read.
		void readState();
		void load();
	};
</script>

<div class="details">
	<a class="back" href={back}>{t('details.back')}</a>

	{#if missing}
		<div class="block">
			<p class="lead">{t('details.not_found')}</p>
			<p>{t('details.not_found_note')}</p>
		</div>
	{:else if failed}
		<div class="block">
			<p class="lead">{t('details.unreadable')}</p>
			<button type="button" class="retry" onclick={() => void load()}>{t('state.error.retry')}</button>
		</div>
	{:else if loading && answer === null}
		<p class="quiet">{t('details.loading')}</p>
	{:else if answer !== null}
		<section class="identity">
			<Thumbnail
				variant="wide"
				printer={answer.file.printer_id}
				path={answer.file.path}
				hasThumbnail={answer.file.has_thumbnail}
			/>

			<div class="about">
				<h1>{answer.file.display_name}</h1>
				<p class="folder">{answer.file.folder}</p>
				{#if summary !== ''}<p class="summary">{summary}</p>{/if}
				{#if stateLine !== ''}
					<p class="state">{stateLine}</p>
				{/if}

				<div class="start">
					<button
						type="button"
						class="primary"
						disabled={!answer.printable.allowed}
						title={why}
						onclick={() => {
							asking = true;
						}}>{t('row.start_print')}</button
					>
					{#if !answer.printable.allowed && why !== ''}<span class="why">{why}</span>{/if}
				</div>
			</div>
		</section>

		<FileGroups file={answer.file} />

		<SlicerConfig file={answer.file} slicer={answer.slicer} />

		<HistoryGrid history={answer.history} />
	{/if}
</div>

{#if asking && answer !== null}
	<StartPrint
		printer={answer.file.printer_id}
		path={answer.file.path}
		stateWord={reported?.state ?? ''}
		onclose={opened}
	/>
{/if}

<style>
	.details {
		display: flex;
		flex-direction: column;
		gap: 14px;
		padding: 4px 0 24px;
		max-width: 1180px;
	}

	.back {
		align-self: flex-start;
		color: var(--pe-accent);
		font-size: 13px;
		text-decoration: none;
	}

	.back:hover {
		text-decoration: underline;
	}

	.identity {
		display: flex;
		align-items: flex-start;
		gap: 20px;
		flex-wrap: wrap;
		padding-bottom: 12px;
		border-bottom: 1px solid var(--pe-line);
	}

	.about {
		flex: 1 1 320px;
		min-width: 0;
	}

	h1 {
		margin: 0 0 4px;
		font-size: 18px;
		line-height: 1.3;
		overflow-wrap: anywhere;
	}

	.folder {
		margin: 0 0 6px;
		color: var(--pe-quiet);
		font-family: var(--pe-mono);
		font-size: 12px;
		overflow-wrap: anywhere;
	}

	.summary {
		margin: 0 0 6px;
	}

	.state {
		margin: 0 0 12px;
		color: var(--pe-quiet);
		font-size: 13px;
	}

	.start {
		display: flex;
		align-items: center;
		gap: 10px;
		flex-wrap: wrap;
	}

	.primary {
		padding: 6px 14px;
		border: 1px solid var(--pe-accent);
		border-radius: 6px;
		background: var(--pe-accent);
		color: var(--pe-accent-ink);
		font: inherit;
		font-weight: 600;
		cursor: pointer;
	}

	.primary:disabled {
		border-color: var(--pe-line);
		background: var(--pe-sunken);
		color: var(--pe-off);
		cursor: not-allowed;
	}

	.why {
		color: var(--pe-quiet);
		font-size: 12px;
	}

	.block {
		padding: 32px 0;
	}

	.lead {
		font-size: 15px;
		font-weight: 600;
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

	.quiet {
		color: var(--pe-quiet);
	}
</style>
