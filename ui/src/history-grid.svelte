<script lang="ts">
	// One file's print history: full width, newest first, every record the index holds.
	//
	// Five columns and no sort control and no filter, because this is one file's record and
	// reordering it serves nothing (ui §4.6). The job number is the printer's own — the number
	// on its screen — and the record's UUID is its key and is not drawn.
	import type { HistoryRow } from './api';
	import { dateTimeText, durationText, DASH } from './format';
	import { heldHost } from './host';

	let { history, heading = true } = $props<{ history: HistoryRow[]; heading?: boolean }>();

	const t = heldHost().t;

	/** Newest first by `started`, always: the grid has no sort control and needs none. */
	const rows = $derived([...history].sort((left, right) => Date.parse(right.started) - Date.parse(left.started)));

	/** The outcome as one word, and `unknown` is never drawn as a failure. */
	const outcomeText = (outcome: string): string => {
		switch (outcome) {
			case 'finished':
				return t('outcome.finished');
			case 'failed':
				return t('outcome.failed');
			case 'cancelled':
				return t('outcome.cancelled');
			default:
				return t('outcome.unknown');
		}
	};
</script>

<section class="history">
	{#if heading}
		<header class="head">
			<h2>{t('history.heading')}</h2>
			{#if rows.length > 0}
				<span class="count">{t('history.count', { count: rows.length })}</span>
			{/if}
		</header>
	{/if}

	{#if rows.length === 0}
		<p class="empty">{t('history.empty')}</p>
	{:else}
		<table>
			<thead>
				<tr>
					<th scope="col">{t('history.started')}</th>
					<th scope="col">{t('history.ended')}</th>
					<th scope="col">{t('history.duration')}</th>
					<th scope="col">{t('history.outcome')}</th>
					<th scope="col">{t('history.job')}</th>
				</tr>
			</thead>
			<tbody>
				{#each rows as row (row.job_id)}
					<tr>
						<td class="pe-mono">{dateTimeText(row.started)}</td>
						<td class="pe-mono">{row.ended ? dateTimeText(row.ended) : DASH}</td>
						<td>{durationText(row.duration_seconds)}</td>
						<td>{outcomeText(row.outcome)}</td>
						<td class="pe-mono selectable">{row.device_job_id}</td>
					</tr>
				{/each}
			</tbody>
		</table>
	{/if}
</section>

<style>
	.history {
		margin-top: 16px;
		min-width: 0;
	}

	.head {
		display: flex;
		align-items: baseline;
		justify-content: space-between;
		gap: 12px;
		margin-bottom: 6px;
	}

	h2 {
		margin: 0;
		font-size: 13px;
		font-weight: 600;
		letter-spacing: 0.04em;
		text-transform: uppercase;
		color: var(--pe-quiet);
	}

	.count {
		font-size: 12px;
		color: var(--pe-quiet);
	}

	.empty {
		margin: 0;
		color: var(--pe-quiet);
	}

	table {
		width: 100%;
		border-collapse: collapse;
		table-layout: fixed;
		font-size: 13px;
	}

	th {
		padding: 4px 8px 4px 0;
		border-bottom: 1px solid var(--pe-line);
		color: var(--pe-quiet);
		font-weight: 500;
		text-align: left;
	}

	td {
		padding: 4px 8px 4px 0;
		border-bottom: 1px solid var(--pe-line);
		/* At the live pane's width the columns truncate rather than introducing a scrollbar. */
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	.selectable {
		user-select: text;
	}
</style>
