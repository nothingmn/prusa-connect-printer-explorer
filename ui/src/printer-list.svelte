<script lang="ts">
	// Band A: one row per printer the caller can see.
	//
	// Each row carries the enabled switch, the name, the printer's own state word, its
	// connection, and a second line saying what its index is doing — the eight states of ui
	// §3.2, in their fixed precedence. The row is a button and not a link: activating it writes
	// `printer=<id>` into the hash and the live pane redraws at once.
	//
	// Rows are ordered by name, case-insensitive, ascending. A printing printer is not moved to
	// the top: a list that reorders under the pointer is a trap.
	import type { PrinterRow } from './api';
	import { heldHost } from './host';
	import { indexLine } from './printer-line';

	let {
		printers,
		selectedId,
		toggling,
		onselect,
		ontoggle,
	} = $props<{
		printers: PrinterRow[];
		selectedId: string;
		toggling: string;
		onselect: (id: string) => void;
		ontoggle: (id: string, enabled: boolean) => void;
	}>();

	const t = heldHost().t;

	const ordered = $derived(
		[...printers].sort((left, right) => left.name.toLowerCase().localeCompare(right.name.toLowerCase())),
	);

	/** The switch's own reason, when the caller may not operate that printer (FR-108). */
	const toggleTitle = (printer: PrinterRow): string | undefined =>
		printer.can_toggle ? undefined : t('printers.toggle_disabled');
</script>

<nav class="pane" aria-label={t('printers.heading')}>
	<h2 class="heading">
		{printers.length > 1 ? `${t('printers.heading')} · ${printers.length}` : t('printers.heading')}
	</h2>

	{#if printers.length === 0}
		<p class="empty">{t('printers.empty')}</p>
	{:else}
		<ul class="list">
			{#each ordered as printer (printer.id)}
				{@const current = printer.id === selectedId}
				<li class="item" class:current>
					<input
						class="switch"
						type="checkbox"
						checked={printer.enabled}
						disabled={!printer.can_toggle || toggling === printer.id}
						title={toggleTitle(printer)}
						aria-label={t('printers.toggle_label', { name: printer.name })}
						onchange={(event) => ontoggle(printer.id, event.currentTarget.checked)}
					/>
					<button
						type="button"
						class="pick"
						aria-current={current ? 'true' : undefined}
						onclick={() => onselect(printer.id)}
					>
						<span class="top">
							<span class="name">{printer.name}</span>
							<span class="state pe-mono">{printer.state}</span>
							<span class="connection">
								<span class="dot" class:filled={printer.connected} aria-hidden="true"></span>
								{printer.connected ? t('printers.connected') : t('printers.not_answering')}
							</span>
						</span>
						<span class="index">{indexLine(t, printer, Date.now())}</span>
					</button>
				</li>
			{/each}
		</ul>
	{/if}
</nav>

<style>
	.pane {
		display: flex;
		flex-direction: column;
		min-height: 0;
		width: 100%;
		overflow-y: auto;
	}

	.heading {
		margin: 0 0 8px;
		font-size: 13px;
		font-weight: 600;
		letter-spacing: 0.04em;
		text-transform: uppercase;
		color: var(--pe-quiet);
	}

	.empty {
		margin: 0;
		padding: 12px 0;
		color: var(--pe-quiet);
	}

	.list {
		margin: 0;
		padding: 0;
		list-style: none;
	}

	.item {
		display: flex;
		align-items: flex-start;
		gap: 8px;
		border-left: 3px solid transparent;
		padding: 6px 4px 6px 5px;
	}

	.item.current {
		border-left-color: var(--pe-accent);
		background: var(--pe-hover);
	}

	.switch {
		margin-top: 4px;
		width: 16px;
		height: 16px;
		accent-color: var(--pe-accent);
	}

	.switch:disabled {
		cursor: not-allowed;
	}

	.pick {
		flex: 1;
		min-width: 0;
		padding: 0;
		border: 0;
		background: none;
		color: inherit;
		font: inherit;
		text-align: left;
		cursor: pointer;
	}

	.pick:hover {
		background: var(--pe-hover);
	}

	.top {
		display: flex;
		align-items: baseline;
		gap: 6px;
		flex-wrap: wrap;
	}

	.name {
		font-weight: 600;
		overflow-wrap: anywhere;
	}

	.state {
		font-size: 11px;
		letter-spacing: 0.02em;
		color: var(--pe-ink);
	}

	.connection {
		display: inline-flex;
		align-items: center;
		gap: 4px;
		font-size: 12px;
		color: var(--pe-quiet);
	}

	/* A filled dot and a hollow one, each beside its word: colour is never the only signal. */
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
		display: block;
		margin-top: 2px;
		font-size: 12px;
		color: var(--pe-quiet);
	}
</style>
