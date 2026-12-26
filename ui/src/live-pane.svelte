<script lang="ts">
	// Bands B and C: the live view of the selected printer, and exactly five states.
	//
	//   nothing selected   one line
	//   printing           the job's state word, progress, time left, job number, then the file
	//   not printing       the printer alone, and no file group at all (FR-103)
	//   not answering      the last state the host reported, and nothing about a file (FR-104)
	//   stick out          the printer's word, and nothing about a file (FR-93)
	//
	// **Band C is fetched once per file version.** The live answer carries the job, the printer
	// and the *identity* of the file (`printer_id`, `path`, `version`), so the pane asks `/file`
	// when the version changes and reuses that answer while the same file prints, rather than
	// re-reading a file's history every 2.5 s (DSG-13).
	import { onMount } from 'svelte';

	import type { FileAnswer, LiveAnswer, PrinterRow } from './api';
	import { moduleApi } from './api';
	import FileGroups from './file-groups.svelte';
	import { agoText, countText, durationText, joinPresent, mmText } from './format';
	import { heldHost } from './host';
	import HistoryGrid from './history-grid.svelte';
	import { indexLine } from './printer-line';
	import SlicerConfig from './slicer-config.svelte';
	import Thumbnail from './thumbnail.svelte';

	let { printer = null, live = null, unreadable = false } = $props<{
		/** The selected printer's row from the list, which is what the index line comes from. */
		printer?: PrinterRow | null;
		live?: LiveAnswer | null;
		/** True when the last `/live` request failed: the printer is not answering. */
		unreadable?: boolean;
	}>();

	const host = heldHost();
	const api = moduleApi(host);
	const t = host.t;

	let bandC = $state<FileAnswer | null>(null);
	let bandCKey = $state('');
	let bandCToken = 0;
	let bandCStale = $state(false);

	const identity = $derived(
		live?.file && live.file.present ? `${live.file.printer_id}|${live.file.path}|${live.file.version}` : '',
	);

	const loadBandC = async (want: string, printerId: string, path: string): Promise<void> => {
		const mine = (bandCToken += 1);

		try {
			const held = await api.readFile(printerId, path);
			if (mine !== bandCToken) return;

			bandC = held;
			bandCKey = want;
			bandCStale = false;
		} catch {
			if (mine !== bandCToken) return;

			bandC = null;
			bandCKey = want;
			bandCStale = true;
		}
	};

	$effect(() => {
		const want = identity;

		if (want === '') {
			if (bandCKey !== '') {
				bandC = null;
				bandCKey = '';
			}

			return;
		}

		if (want === bandCKey) return;

		const current = live?.file;
		if (!current) return;

		void loadBandC(want, current.printer_id, current.path);
	});

	onMount(() => () => {
		bandCToken += 1;
	});

	/** Which of the five states the pane is in. */
	const view = $derived.by((): 'none' | 'waiting' | 'printing' | 'idle' | 'silent' | 'out' => {
		if (printer === null) return 'none';
		if (unreadable) return 'silent';
		if (live === null) return 'waiting';

		if (live.job !== null) return 'printing';
		if (live.printer.storage === 'absent') return 'out';
		if (!live.printer.connected) return 'silent';

		return 'idle';
	});

	const job = $derived(live?.job ?? null);

	const folder = $derived(
		bandC?.file.path.includes('/') ? `/${bandC.file.path.split('/').slice(1, -1).join('/')}` : '/',
	);

	const slicerLine = $derived(
		bandC
			? joinPresent([
					bandC.file.material,
					bandC.file.nozzle_mm === null ? null : t('details.nozzle', { value: mmText(bandC.file.nozzle_mm) }),
					bandC.file.layer_height_mm === null
						? null
						: t('details.layers', { value: mmText(bandC.file.layer_height_mm) }),
					bandC.file.printer_model,
				])
			: '',
	);

	/** The printer's own word: the live answer's when it arrived, the list's when it did not. */
	const word = $derived(live?.printer.state || printer?.state || '');
</script>

<section class="live">
	{#if view === 'none'}
		<p class="one">{t('live.nothing_selected')}</p>
	{:else if view === 'waiting'}
		<p class="one">{t('live.waiting')}</p>
	{:else if view === 'printing' && job}
		<header class="bandb">
			<h2>{t('live.now_printing')}</h2>
			<p class="jobname" title={job.display_name}>{job.display_name}</p>
			<div class="row">
				<span>{joinPresent([live?.printer.model, t('live.progress', { percent: Math.round(job.progress) })])}</span>
				<span class="left">{t('live.left', { duration: durationText(job.time_remaining_seconds) })}</span>
			</div>
			<div
				class="bar"
				role="progressbar"
				aria-label={t('live.progress_label')}
				aria-valuenow={Math.round(job.progress)}
				aria-valuemin={0}
				aria-valuemax={100}
			>
				<span style="width: {Math.min(100, Math.max(0, Math.round(job.progress)))}%"></span>
			</div>
			<p class="jobline pe-mono">
				{t('live.job', { number: job.device_job_id })} · {job.state}
			</p>
		</header>

		{#if identity === '' || !live?.file?.present}
			<p class="gone">{t('live.file_gone')}</p>
		{:else if bandC !== null}
			<div class="bandc">
				<Thumbnail variant="live" printer={bandC.file.printer_id} path={bandC.file.path} hasThumbnail={bandC.file.has_thumbnail} />

				<div class="identity">
					<p class="display" title={bandC.file.display_name}>{bandC.file.display_name}</p>
					<p class="folder pe-quiet">{folder}</p>
					{#if slicerLine !== ''}<p class="slicer pe-quiet">{slicerLine}</p>{/if}
				</div>

				<FileGroups file={bandC.file} stacked />
				<SlicerConfig file={bandC.file} slicer={bandC.slicer} />
				<HistoryGrid history={bandC.history} />
			</div>
		{:else if bandCStale}
			<p class="gone">{t('live.bandc_failed')}</p>
		{:else}
			<p class="gone">{t('live.bandc_loading')}</p>
		{/if}
	{:else if view === 'idle'}
		<header class="bandb">
			<h2>{live?.printer.name ?? printer?.name}</h2>
			<p class="pe-quiet">{joinPresent([live?.printer.model, live?.printer.firmware])}</p>
			<p class="row">
				<span class="word pe-mono">{word}</span>
				<span class="connection">
					<span class="dot" class:filled={live?.printer.connected === true} aria-hidden="true"></span>
					{live?.printer.connected === true ? t('printers.connected') : t('printers.not_answering')}
				</span>
			</p>
			<p class="index pe-quiet">{indexLine(t, printer)}</p>
		</header>
	{:else if view === 'silent'}
		<header class="bandb">
			<h2>{printer?.name}</h2>
			<p class="row">
				<span class="word pe-mono">{word}</span>
				{#if printer?.index.completed_at}
					<span class="pe-quiet">{t('live.last_reported', { when: agoText(t, printer.index.completed_at) })}</span>
				{/if}
			</p>
			<p>{t('live.not_answering')}</p>
			<p class="index pe-quiet">{indexLine(t, printer)}</p>
		</header>
	{:else}
		<header class="bandb">
			<h2>{printer?.name}</h2>
			<p class="row"><span class="word pe-mono">{word}</span></p>
			<p>{t('live.stick_out')}</p>
			<p class="index pe-quiet">{indexLine(t, printer)}</p>
		</header>
	{/if}
</section>

<style>
	.live {
		min-height: 0;
		padding-top: 10px;
		border-top: 1px solid var(--pe-line);
	}

	.one {
		margin: 8px 0;
		color: var(--pe-quiet);
	}

	.bandb {
		margin-bottom: 10px;
	}

	h2 {
		margin: 0 0 4px;
		font-size: 13px;
		font-weight: 600;
		letter-spacing: 0.04em;
		text-transform: uppercase;
		color: var(--pe-quiet);
	}

	.jobname,
	.display {
		margin: 0 0 2px;
		font-weight: 600;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	.row {
		display: flex;
		align-items: baseline;
		justify-content: space-between;
		gap: 8px;
		margin: 2px 0;
	}

	.left {
		color: var(--pe-quiet);
	}

	.bar {
		height: 6px;
		margin: 6px 0;
		border-radius: 3px;
		background: var(--pe-sunken);
		overflow: hidden;
	}

	.bar span {
		display: block;
		height: 100%;
		background: var(--pe-accent);
	}

	.jobline {
		margin: 4px 0 0;
		font-size: 12px;
	}

	.word {
		font-size: 12px;
	}

	.connection {
		display: inline-flex;
		align-items: center;
		gap: 4px;
		font-size: 12px;
		color: var(--pe-quiet);
	}

	.dot {
		width: 8px;
		height: 8px;
		border-radius: 50%;
		border: 1px solid var(--pe-quiet);
	}

	.dot.filled {
		background: var(--pe-ink);
		border-color: var(--pe-ink);
	}

	.index {
		margin: 4px 0 0;
		font-size: 12px;
	}

	.bandc {
		display: flex;
		flex-direction: column;
		gap: 10px;
		min-width: 0;
	}

	.identity {
		min-width: 0;
	}

	.folder,
	.slicer {
		margin: 0;
		font-size: 12px;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	.gone {
		margin: 8px 0;
		color: var(--pe-quiet);
	}
</style>
