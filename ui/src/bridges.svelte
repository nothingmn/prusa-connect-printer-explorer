<script lang="ts">
	// Screen 3: the five PrusaLink slots (ui §8).
	//
	// One request draws it: `GET /bridges`. It never calls a printer, never re-reads a folder and
	// never starts a rebuild — the binding it shows is the one the module holds. Every change is
	// one `POST /bridges` with the slot and the changed value, and the answer replaces this
	// screen's state, so a refusal is drawn from the module's own words rather than a guess.
	//
	// It never shows a password and never offers a field that takes one: the credential is a
	// setting, and this screen only says `password set` or `no password`.
	import { ApiError } from '@prusa/connect';
	import { onMount } from 'svelte';

	import type { BridgeChange, BridgesAnswer, BridgeView } from './api';
	import { moduleApi, reasonOf } from './api';
	import { DASH } from './format';
	import { heldHost } from './host';
	import { recallGrid } from './router.svelte';

	const host = heldHost();
	const api = moduleApi(host);
	const t = host.t;

	let answer = $state<BridgesAnswer | null>(null);
	let loading = $state(true);
	let failed = $state(false);
	let token = 0;

	/** The slot a change is being saved for, so its own controls stay put while it lands. */
	let saving = $state(0);

	/** One line per slot whose change was refused, in the module's own words. */
	let refusals = $state<Record<number, string>>({});

	/** The slot whose suggested address was just copied, for the two seconds `copied` reads. */
	let copied = $state(0);
	let copyTimer: ReturnType<typeof setTimeout> | undefined;

	const load = async (): Promise<void> => {
		const mine = (token += 1);

		try {
			const held = await api.listBridges();
			if (mine !== token) return;

			answer = held;
			failed = false;
		} catch {
			if (mine !== token) return;

			answer = null;
			failed = true;
		}

		loading = false;
	};

	onMount(() => {
		void load();

		return () => {
			token += 1;
			clearTimeout(copyTimer);
		};
	});

	/** The refusal sentence a failed change earns, picked by the code the route refused with. */
	const refusalOf = (thrown: unknown): string => {
		const refused = thrown instanceof ApiError ? thrown : null;

		return reasonOf(refused?.code) === 'NOT_PERMITTED'
			? t('bridges.refused_printer')
			: t('bridges.change_failed');
	};

	/** One slot's change. The answer is the whole screen, read back as it now stands. */
	const change = async (slot: BridgeView, patch: Omit<BridgeChange, 'slot'>): Promise<void> => {
		saving = slot.slot;

		const left = { ...refusals };
		delete left[slot.slot];
		refusals = left;

		try {
			const held = await api.setBridge({ slot: slot.slot, ...patch });
			answer = held;
		} catch (thrown) {
			refusals = { ...refusals, [slot.slot]: refusalOf(thrown) };
		}

		saving = 0;
	};

	/**
	 * Why this slot's controls cannot be used, or an empty string when they can.
	 *
	 * The module's own `operate_resource` answer on this module is what `POST /bridges` asks
	 * first, so it is what disables the whole screen — shown, never hidden, because the reason is
	 * the useful part (ui §8.5).
	 */
	const blockedBy = (slot: BridgeView): string => {
		if (answer !== null && !answer.can_change) return t('bridges.refused_module');
		if (slot.state === 'refused') return slot.reason?.sentence ?? slot.status;

		return '';
	};

	/** `enabled` is the one control an empty slot cannot use: there is nothing to dial (FR-116). */
	const enabledBlockedBy = (slot: BridgeView): string => {
		const held = blockedBy(slot);

		if (held !== '') return held;
		if (slot.state === 'empty') return t('bridges.empty_reason');

		return '';
	};

	const credential = (slot: BridgeView): string => {
		const word = slot.password_set ? t('bridges.password_set') : t('bridges.no_password');

		return slot.user ? `${slot.user} · ${word}` : word;
	};

	const stateLine = (slot: BridgeView): string => {
		switch (slot.state) {
			case 'bound':
				return slot.printer
					? t('bridges.bound_to', { printer: slot.printer.name })
					: slot.status;
			case 'refused':
				return slot.reason?.sentence ?? slot.status;
			case 'unbound':
				return slot.status;
			default:
				return '';
		}
	};

	const copy = async (slot: BridgeView): Promise<void> => {
		if (!slot.suggested_host) return;

		try {
			await navigator.clipboard?.writeText(slot.suggested_host);
		} catch {
			// A browser that refuses the clipboard leaves the address on screen to be typed,
			// which is what the operator does next anyway.
		}

		copied = slot.slot;

		clearTimeout(copyTimer);
		copyTimer = setTimeout(() => {
			copied = 0;
		}, 2000);
	};

	const onBudget = (slot: BridgeView, event: Event): void => {
		const field = event.currentTarget;
		if (!(field instanceof HTMLInputElement)) return;

		const wanted = Number.parseInt(field.value, 10);

		// A field left empty or holding no number keeps the value the module holds: the route
		// clamps a number out of range, and the answer shows the value that was used.
		if (Number.isNaN(wanted)) {
			field.value = String(slot.prefs.daily_mb);

			return;
		}

		void change(slot, { daily_mb: wanted });
	};

	const headingLine = $derived(
		answer === null
			? ''
			: t('bridges.heading_line', {
					configured: answer.configured,
					slots: answer.count,
					bound: answer.bound,
				}),
	);

	const anyConfigured = $derived(answer !== null && answer.slots.some((one) => one.configured));
</script>

<section class="bridges">
	<header class="head">
		<a class="back" href={recallGrid()}>{t('details.back')}</a>
		<h1>{t('bridges.title')}</h1>

		{#if answer !== null}
			<p class="tally">{headingLine}</p>
		{/if}
	</header>

	{#if failed}
		<div class="block">
			<p class="lead">{t('bridges.failed')}</p>
			<button type="button" class="retry" onclick={() => void load()}>{t('state.error.retry')}</button>
		</div>
	{:else if loading}
		<p class="pe-quiet">{t('bridges.loading')}</p>
	{:else if answer !== null}
		{#if !anyConfigured}
			<p class="pe-note">{t('bridges.none')}</p>
		{/if}

		<ul class="slots">
			{#each answer.slots as slot (slot.slot)}
				{@const blocked = blockedBy(slot)}
				{@const enableBlocked = enabledBlockedBy(slot)}
				{@const busy = saving === slot.slot}
				<li class="slot">
					<div class="line">
						<span class="number">{slot.slot}</span>
						<span class="host" class:struck={slot.state === 'refused'}>
							{slot.host ?? t('bridges.no_address')}
						</span>
						<span class="credential">{slot.configured ? credential(slot) : ''}</span>
						<span class="state">{stateLine(slot)}</span>
					</div>

					<div class="prefs">
						<label title={enableBlocked}>
							<input
								type="checkbox"
								checked={slot.prefs.enabled}
								disabled={enableBlocked !== '' || busy}
								onchange={(event) => void change(slot, { enabled: event.currentTarget.checked })}
							/>
							<span>{t('bridges.enabled')}</span>
						</label>

						<label title={blocked}>
							<input
								type="checkbox"
								checked={slot.prefs.head_read}
								disabled={blocked !== '' || busy}
								onchange={(event) => void change(slot, { head_read: event.currentTarget.checked })}
							/>
							<span>{t('bridges.head_read')}</span>
						</label>

						<label title={blocked}>
							<input
								type="checkbox"
								checked={slot.prefs.full_read}
								disabled={blocked !== '' || busy}
								onchange={(event) => void change(slot, { full_read: event.currentTarget.checked })}
							/>
							<span>{t('bridges.full_read')}</span>
							<span class="quiet">{t('bridges.full_read_hint')}</span>
						</label>

						<label class="budget" title={blocked}>
							<span>{t('bridges.daily_mb')}</span>
							<input
								type="number"
								min="1"
								max="10240"
								step="1"
								value={slot.prefs.daily_mb}
								disabled={blocked !== '' || busy}
								onchange={(event) => onBudget(slot, event)}
							/>
						</label>
					</div>

					{#if enableBlocked !== '' && blocked === ''}
						<p class="why">{enableBlocked}</p>
					{:else if blocked !== ''}
						<p class="why">{blocked}</p>
					{/if}

					{#if slot.state === 'empty'}
						<p class="hint">
							{#if slot.suggested_host}
								<span class="suggested">{t('bridges.suggested', { host: slot.suggested_host })}</span>
								<button type="button" class="copy" onclick={() => void copy(slot)}>
									{copied === slot.slot ? t('bridges.copied') : t('bridges.copy')}
								</button>
							{/if}
							<span class="quiet">{t('bridges.settings_hint')}</span>
						</p>
					{/if}

					{#if refusals[slot.slot]}
						<p class="failure">{refusals[slot.slot]}</p>
					{/if}
				</li>
			{/each}
		</ul>

		<p class="footnote">{t('bridges.footnote')}</p>
	{:else}
		<p class="pe-quiet">{DASH}</p>
	{/if}
</section>

<style>
	.bridges {
		display: flex;
		flex-direction: column;
		min-height: 0;
		padding: 0 4px;
	}

	.head {
		display: flex;
		align-items: baseline;
		gap: 12px;
		padding-bottom: 10px;
		border-bottom: 1px solid var(--pe-line);
	}

	.head h1 {
		margin: 0;
		font-size: 16px;
		font-weight: 600;
	}

	.back {
		color: var(--pe-accent);
		font-size: 12px;
		text-decoration: none;
		white-space: nowrap;
	}

	.tally {
		margin: 0 0 0 auto;
		color: var(--pe-quiet);
		font-size: 12px;
		white-space: nowrap;
		font-variant-numeric: tabular-nums;
	}

	.slots {
		margin: 0;
		padding: 0;
		list-style: none;
	}

	.slot {
		padding: 12px 0;
		border-bottom: 1px solid var(--pe-line);
	}

	.line {
		display: flex;
		align-items: baseline;
		gap: 14px;
		flex-wrap: wrap;
	}

	.number {
		min-width: 14px;
		color: var(--pe-quiet);
		font-variant-numeric: tabular-nums;
	}

	.host {
		min-width: 150px;
		font-family: var(--pe-mono);
		font-weight: 500;
	}

	.host.struck {
		text-decoration: line-through;
	}

	.credential {
		color: var(--pe-quiet);
		font-size: 12px;
	}

	.state {
		font-size: 12px;
	}

	.prefs {
		display: flex;
		align-items: center;
		gap: 18px;
		flex-wrap: wrap;
		margin-top: 8px;
	}

	.prefs label {
		display: inline-flex;
		align-items: center;
		gap: 6px;
		font-size: 12px;
	}

	.budget input {
		width: 84px;
		height: 26px;
		padding: 0 6px;
		border: 1px solid var(--pe-line-strong);
		border-radius: 4px;
		background: var(--pe-panel);
		color: var(--pe-ink);
		font: inherit;
		font-size: 12px;
	}

	.quiet,
	.why,
	.hint,
	.failure {
		color: var(--pe-quiet);
		font-size: 12px;
	}

	.why,
	.hint,
	.failure {
		margin: 6px 0 0;
	}

	.failure {
		color: var(--pe-accent);
	}

	.suggested {
		margin-right: 8px;
		font-family: var(--pe-mono);
	}

	.copy {
		margin-right: 8px;
		padding: 2px 8px;
		border: 1px solid var(--pe-line);
		border-radius: 4px;
		background: var(--pe-panel);
		color: var(--pe-ink);
		font: inherit;
		font-size: 11px;
		cursor: pointer;
	}

	.footnote {
		margin: 14px 0 0;
		color: var(--pe-quiet);
		font-size: 12px;
	}

	.block {
		padding: 40px 8px;
		text-align: center;
	}

	.lead {
		margin: 0 0 8px;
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
</style>
