<script lang="ts">
	// Band 6: the paging control, at the bottom right of the grid (ui §3.8).
	//
	// Previous, the numbered pages with the current one marked and not a link, next. The window
	// is the current page plus up to two neighbours each side, with the first and the last page
	// always shown and an ellipsis where it skips. When the whole set fits on one page nothing
	// is drawn at all.
	//
	// A page number is a real link — it can be shared, opened in a new tab and returned to with
	// the back button — and activating it with the keyboard or a plain click writes the page
	// into the address (FR-30).
	import { heldHost } from './host';

	interface Props {
		page: number;
		pages: number;
		/** Where one page sits, which is the Explorer's own address with `page` in it. */
		href: (page: number) => string;
		onpage: (page: number) => void;
	}

	let { page, pages, href, onpage }: Props = $props();

	const t = heldHost().t;

	type Slot = number | 'gap';

	/** The window: 1 … 3 4 [5] 6 7 … 13, from page 5 of 13. */
	const window = $derived.by((): Slot[] => {
		if (pages <= 1) return [];

		const held = new Set<number>([1, pages, page]);
		for (let at = page - 2; at <= page + 2; at += 1) {
			if (at >= 1 && at <= pages) held.add(at);
		}

		const ordered = [...held].sort((left, right) => left - right);
		const slots: Slot[] = [];

		for (const [at, one] of ordered.entries()) {
			const previous = at === 0 ? one : ordered[at - 1];
			if (one - previous > 1) slots.push('gap');
			slots.push(one);
		}

		return slots;
	});
</script>

{#if pages > 1}
	<div class="pager">
		<button
			type="button"
			class="step"
			disabled={page <= 1}
			aria-label={t('pager.previous')}
			onclick={() => onpage(page - 1)}
		>
			<span aria-hidden="true">‹</span>
		</button>

		{#each window as slot, at (String(slot) + String(at))}
			{#if slot === 'gap'}
				<span class="gap" aria-hidden="true">…</span>
			{:else if slot === page}
				<span class="current" aria-current="page">{slot}</span>
			{:else}
				<a
					class="page"
					href={href(slot)}
					aria-label={t('pager.page', { page: slot })}
					onclick={(event) => {
						event.preventDefault();
						onpage(slot);
					}}>{slot}</a
				>
			{/if}
		{/each}

		<button
			type="button"
			class="step"
			disabled={page >= pages}
			aria-label={t('pager.next')}
			onclick={() => onpage(page + 1)}
		>
			<span aria-hidden="true">›</span>
		</button>
	</div>
{/if}

<style>
	.pager {
		display: flex;
		align-items: center;
		justify-content: flex-end;
		gap: 4px;
		padding: 10px 0 2px;
	}

	.step,
	.page,
	.current {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		min-width: 30px;
		height: 30px;
		padding: 0 6px;
		border: 1px solid var(--pe-line);
		border-radius: 4px;
		background: var(--pe-panel);
		color: var(--pe-ink);
		font: inherit;
		font-variant-numeric: tabular-nums;
	}

	.step {
		cursor: pointer;
	}

	.step:disabled {
		color: var(--pe-off);
		cursor: not-allowed;
	}

	.page {
		text-decoration: none;
	}

	.page:hover {
		background: var(--pe-hover);
	}

	.current {
		border-color: var(--pe-accent);
		background: var(--pe-accent);
		color: var(--pe-accent-ink);
		font-weight: 600;
	}

	.gap {
		padding: 0 2px;
		color: var(--pe-quiet);
	}
</style>
