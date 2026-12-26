<script lang="ts">
	// The four metadata groups, drawn the same way on the details page and in band C.
	//
	// A value the module does not have is an em dash with the reason in its title, never a blank
	// and never a zero standing in for unknown (FR-49, ui §4.4). The group order is the page's:
	// File, Slicer, Print summary, Enrichment.
	import type { FileDetail } from './api';
	import { agoText, countText, dateTimeText, durationText, gramsText, mmText, shortHash, sizeText, DASH } from './format';
	import { heldHost } from './host';

	let { file, stacked = false } = $props<{ file: FileDetail; stacked?: boolean }>();

	const t = heldHost().t;

	interface Field {
		label: string;
		value: string;
		/** The full value, for a cell that shows an abbreviated one. */
		title?: string;
		/** A plain note under the value, when the value alone would mislead. */
		note?: string;
		mono?: boolean;
		selectable?: boolean;
		absent?: boolean;
	}

	const absent = (reason: string): Field => ({
		label: '',
		value: DASH,
		title: reason,
		absent: true,
	});

	/** A field with its own label, and a dash carrying the reason when the value is absent. */
	const field = (label: string, value: string | null | undefined, reason: string, extra: Partial<Field> = {}): Field =>
		value === null || value === undefined || value === ''
			? { ...absent(reason), label }
			: { label, value, ...extra };

	const fileFields = $derived<Field[]>([
		{ label: t('field.display_name'), value: file.display_name, selectable: true },
		field(t('field.printer'), file.printer_name, t('reason.no_printer_name')),
		{ label: t('field.folder'), value: file.folder },
		{ label: t('field.path'), value: file.path, mono: true, selectable: true },
		field(t('field.short_name'), file.short_name, t('reason.no_short_name'), { mono: true }),
		{
			label: t('field.size'),
			value: sizeText(file.size_bytes),
			title: t('field.size_title', { bytes: countText(file.size_bytes) }),
		},
		{ label: t('field.modified'), value: dateTimeText(file.modified), mono: true },
		{ label: t('field.type'), value: file.extension },
		{ label: t('field.read_only'), value: file.read_only ? t('value.yes') : t('value.no') },
	]);

	const slicerFields = $derived<Field[]>([
		field(t('field.material'), file.material, t('reason.no_material')),
		field(t('field.nozzle'), file.nozzle_mm === null ? null : mmText(file.nozzle_mm), t('reason.not_in_name')),
		field(
			t('field.layer_height'),
			file.layer_height_mm === null ? null : mmText(file.layer_height_mm),
			t('reason.not_in_name'),
		),
		field(t('field.printer_model'), file.printer_model, t('reason.not_in_name')),
		field(
			t('field.estimated'),
			file.estimated_seconds === null ? null : durationText(file.estimated_seconds),
			t('reason.not_in_name'),
		),
		field(t('field.filament'), file.filament_g === null ? null : gramsText(file.filament_g), t('reason.not_in_name')),
		{
			label: t('field.tool_changes'),
			value:
				file.tool_changes === null
					? t('value.tool_changes_uncounted')
					: t('value.tool_changes', {
							count: countText(file.tool_changes),
							last: countText(file.tools_used.length > 0 ? Math.max(...file.tools_used) : 0),
						}),
			absent: file.tool_changes === null,
		},
	]);

	const summaryFields = $derived<Field[]>([
		{
			label: t('field.times_printed'),
			value: countText(file.times_printed),
			note: file.times_printed === 0 ? t('value.never_printed') : undefined,
		},
		field(
			t('field.last_printed'),
			file.last_printed_at === null
				? null
				: `${dateTimeText(file.last_printed_at)} · ${agoText(t, file.last_printed_at)}`,
			t('reason.never_printed'),
		),
		field(
			t('field.last_outcome'),
			file.last_outcome === null ? null : outcomeText(file.last_outcome),
			t('reason.no_outcome'),
			{ note: file.last_outcome === 'unknown' ? t('value.unknown_outcome') : undefined },
		),
		field(
			t('field.last_duration'),
			file.last_duration_seconds === null ? null : durationText(file.last_duration_seconds),
			t('value.not_recorded'),
		),
		{
			label: t('field.total_time'),
			value: durationText(file.total_print_seconds),
			title: t('reason.totals_only_measured'),
		},
	]);

	/**
	 * Where the metadata came from. The record carries the settings and the state they were read
	 * in, and not a sentence, so this says which of the three it is from those two facts: the
	 * settings were read from the file, or the name carried what is here, or neither did.
	 */
	const metadataSource = $derived.by((): string => {
		if (file.config_state === 'full' || file.config_state === 'head') return t('value.source_settings');

		const named = [file.material, file.nozzle_mm, file.layer_height_mm, file.printer_model, file.estimated_seconds];
		if (named.some((one) => one !== null)) return t('value.source_name');

		return t('value.source_none');
	});

	/** What the settings read inside the file did, in the record's own state. */
	const settingsInside = $derived.by((): string => {
		switch (file.config_state) {
			case 'full':
				return t('value.config_full', { count: file.config_keys });
			case 'head':
				return t('value.config_head', { count: file.config_keys });
			case 'failed':
				return t('value.config_failed');
			default:
				return t('value.config_none');
		}
	});

	const previewValue = $derived.by((): string => {
		switch (file.has_thumbnail) {
			case 'present':
				return t('value.preview_available');
			case 'absent':
				return t('value.preview_none');
			default:
				return t('value.preview_unknown');
		}
	});

	const enrichmentFields = $derived<Field[]>([
		{ label: t('field.metadata_source'), value: metadataSource },
		{ label: t('field.settings_inside'), value: settingsInside },
		{ label: t('field.preview'), value: previewValue },
		file.sha256 === null || file.sha256 === ''
			? { label: t('field.sha256'), value: t('value.sha_none'), absent: true }
			: {
					label: t('field.sha256'),
					value: shortHash(file.sha256),
					title: file.sha256,
					mono: true,
					selectable: true,
				},
	]);

	/** A label as one word of the catalogue, from the record's own outcome enum. */
	function outcomeText(outcome: string): string {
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
	}
</script>

<div class="groups" class:stacked>
	<section>
		<h3>{t('group.file')}</h3>
		<dl>
			{#each fileFields as one (one.label)}
				<div class="pair">
					<dt>{one.label}</dt>
					<dd
						class:mono={one.mono}
						class:selectable={one.selectable}
						class:absent={one.absent}
						title={one.title ?? ''}>{one.value}</dd
					>
				</div>
			{/each}
		</dl>
	</section>

	<section>
		<h3>{t('group.slicer')}</h3>
		<dl>
			{#each slicerFields as one (one.label)}
				<div class="pair">
					<dt>{one.label}</dt>
					<dd class:absent={one.absent} title={one.title ?? ''}>{one.value}</dd>
				</div>
			{/each}
		</dl>
	</section>

	<section>
		<h3>{t('group.summary')}</h3>
		<dl>
			{#each summaryFields as one (one.label)}
				<div class="pair">
					<dt>{one.label}</dt>
					<dd class:absent={one.absent} title={one.title ?? ''}>
						{one.value}
						{#if one.note}<span class="note">{one.note}</span>{/if}
					</dd>
				</div>
			{/each}
		</dl>
	</section>

	<section>
		<h3>{t('group.enrichment')}</h3>
		<dl>
			{#each enrichmentFields as one (one.label)}
				<div class="pair">
					<dt>{one.label}</dt>
					<dd
						class:mono={one.mono}
						class:selectable={one.selectable}
						class:absent={one.absent}
						title={one.title ?? ''}>{one.value}</dd
					>
				</div>
			{/each}
		</dl>
	</section>
</div>

<style>
	.groups {
		display: grid;
		grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
		gap: 16px 24px;
		min-width: 0;
	}

	/* Band C stacks the same four groups in a single column. */
	.groups.stacked {
		grid-template-columns: minmax(0, 1fr);
		gap: 12px;
	}

	section {
		min-width: 0;
	}

	h3 {
		margin: 0 0 6px;
		font-size: 12px;
		font-weight: 600;
		letter-spacing: 0.04em;
		text-transform: uppercase;
		color: var(--pe-quiet);
	}

	dl {
		margin: 0;
	}

	.pair {
		display: grid;
		grid-template-columns: minmax(96px, 34%) minmax(0, 1fr);
		gap: 8px;
		padding: 3px 0;
		border-bottom: 1px solid var(--pe-line);
		font-size: 13px;
	}

	dt {
		color: var(--pe-quiet);
	}

	dd {
		margin: 0;
		min-width: 0;
		overflow-wrap: anywhere;
	}

	.mono {
		font-family: var(--pe-mono);
		font-size: 12px;
	}

	.selectable {
		user-select: text;
	}

	.absent {
		color: var(--pe-quiet);
		font-style: italic;
	}

	.note {
		display: block;
		color: var(--pe-quiet);
		font-size: 12px;
	}
</style>
