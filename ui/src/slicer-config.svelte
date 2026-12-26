<script lang="ts">
	// The slicer configuration: every key the file carries, grouped into named sections, with
	// an everything-else table.
	//
	// A key is placed by its name, case-insensitively, and by name only — the module did the
	// placing, so a setting from a newer slicer is in `everything_else` rather than mistyped into
	// a section. Labels are the key as the slicer wrote it, never renamed or humanised, because a
	// renamed key can no longer be matched back to the file (FR-79, ui §4.5).
	//
	// **Every section is collapsed on first view, including Everything else.** Several hundred
	// expanded keys would push the print history an unreasonable distance down, and each heading
	// carries its own key count, so folding hides nothing the count does not announce. The open
	// state is deliberately not stored (OQ-8).
	import type { FileDetail, SlicerAnswer } from './api';
	import { costSeconds, costText, countText, dateTimeText, sizeText } from './format';
	import { heldHost } from './host';

	let { file, slicer } = $props<{ file: FileDetail; slicer: SlicerAnswer }>();

	const t = heldHost().t;

	/** The module's eight section names, in the order the page draws them. */
	const SECTIONS = ['filament', 'layers', 'supports', 'adhesion', 'surface', 'speed', 'temperatures', 'multi'] as const;

	const titleOf = (name: (typeof SECTIONS)[number]): string => {
		switch (name) {
			case 'filament':
				return t('slicer.section.filament');
			case 'layers':
				return t('slicer.section.layers');
			case 'supports':
				return t('slicer.section.supports');
			case 'adhesion':
				return t('slicer.section.adhesion');
			case 'surface':
				return t('slicer.section.surface');
			case 'speed':
				return t('slicer.section.speed');
			case 'temperatures':
				return t('slicer.section.temperatures');
			default:
				return t('slicer.section.multi');
		}
	};

	interface Section {
		name: string;
		title: string;
		rows: [string, string][];
	}

	const sections = $derived.by((): Section[] =>
		SECTIONS.map((name) => {
			const held = slicer.sections?.[name] ?? {};
			const rows = Object.entries(held).sort(([left], [right]) => left.localeCompare(right)) as [string, string][];

			return { name, title: titleOf(name), rows };
		}).filter((one) => one.rows.length > 0),
	);

	const everything = $derived(
		Object.entries(slicer.everything_else ?? {}).sort(([left], [right]) => left.localeCompare(right)) as [
			string,
			string,
		][],
	);

	const headingCount = $derived.by((): string => {
		switch (slicer.state) {
			case 'full':
				return slicer.read_at
					? t('slicer.count_full', { count: slicer.keys, when: dateTimeText(slicer.read_at) })
					: t('slicer.count_full_unread', { count: slicer.keys });
			case 'head':
				return t('slicer.count_head', { count: slicer.keys });
			case 'failed':
				return t('slicer.failed');
			default:
				return t('slicer.not_read');
		}
	});

	// The cost of reading a plain `.gcode` is the file's own size at the measured 128 KB/s
	// (FR-87), so it is computed here from the record rather than written down.
	const cost = $derived(
		t('slicer.cost', {
			size: sizeText(file.size_bytes),
			time: costText(t, costSeconds(file.size_bytes)),
		}),
	);

	/** A key the file wrote more than once shows its last value and says so. */
	const written = (key: string): string | null => {
		const times = slicer.duplicates?.[key];

		return times && times > 1 ? t('slicer.written_times', { count: countText(times) }) : null;
	};
</script>

<section class="slicer">
	<header class="head">
		<h2>{t('slicer.heading')}</h2>
		<span class="count">{headingCount}</span>
	</header>

	{#if slicer.state === 'none'}
		<p class="body">{cost}</p>
		<p class="body">{t('slicer.none_note')}</p>
	{:else if slicer.state === 'failed'}
		<p class="body">{t('slicer.failed_body')}</p>
		<p class="body">{cost}</p>
	{:else}
		{#if slicer.state === 'head'}
			<p class="body">{t('slicer.head_note', { count: countText(slicer.keys) })}</p>
		{/if}

		{#each sections as section (section.name)}
			<details class="section">
				<summary>
					<span class="title">{section.title}</span>
					<span class="keys">{t('slicer.keys', { count: section.rows.length })}</span>
				</summary>
				<table>
					<tbody>
						{#each section.rows as [key, value] (key)}
							<tr>
								<th scope="row" class="pe-mono">{key}</th>
								<td class="pe-mono">
									{value}{#if written(key)}<span class="marker">{written(key)}</span>{/if}
								</td>
							</tr>
						{/each}
					</tbody>
				</table>
			</details>
		{/each}

		{#if everything.length > 0}
			<details class="section">
				<summary>
					<span class="title">{t('slicer.section.everything')}</span>
					<span class="keys">{t('slicer.keys', { count: everything.length })}</span>
				</summary>
				<table>
					<tbody>
						{#each everything as [key, value] (key)}
							<tr>
								<th scope="row" class="pe-mono">{key}</th>
								<td class="pe-mono">
									{value}{#if written(key)}<span class="marker">{written(key)}</span>{/if}
								</td>
							</tr>
						{/each}
					</tbody>
				</table>
			</details>
		{/if}
	{/if}
</section>

<style>
	.slicer {
		margin-top: 16px;
		min-width: 0;
	}

	.head {
		display: flex;
		align-items: baseline;
		justify-content: space-between;
		gap: 16px;
		padding-bottom: 6px;
		border-bottom: 1px solid var(--pe-line);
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
		text-align: right;
	}

	.body {
		margin: 10px 0 0;
		max-width: 78ch;
	}

	.section {
		border-bottom: 1px solid var(--pe-line);
	}

	summary {
		display: flex;
		align-items: baseline;
		justify-content: space-between;
		gap: 16px;
		padding: 8px 0;
		cursor: pointer;
	}

	summary:hover {
		background: var(--pe-hover);
	}

	.title {
		font-weight: 600;
	}

	.keys {
		font-size: 12px;
		color: var(--pe-quiet);
	}

	table {
		width: 100%;
		border-collapse: collapse;
		margin: 0 0 8px;
		font-size: 12px;
		table-layout: fixed;
	}

	th,
	td {
		padding: 2px 8px 2px 0;
		border-top: 1px solid var(--pe-line);
		text-align: left;
		vertical-align: top;
		overflow-wrap: anywhere;
	}

	th {
		width: 45%;
		font-weight: 400;
		color: var(--pe-quiet);
	}

	.marker {
		margin-left: 8px;
		color: var(--pe-quiet);
		font-style: italic;
	}
</style>
