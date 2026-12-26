<script lang="ts">
	// The Start Print confirmation: one dialog, used by the row action and by the details page.
	//
	// Nothing is sent before **Start print** is activated, and **Cancel** sends nothing at all
	// (FR-54). While the request is in flight both buttons are disabled, the confirming one reads
	// `Sending…`, and neither `Escape` nor a click outside dismisses it (FR-57). One confirmation
	// sends at most one command.
	//
	// The dialog opens with a read of the file, which is where the nonce and the module's own
	// answer about this printer's guard come from: the state is re-read at the send, so a print
	// begun on the printer's own panel in the meantime is seen and refused (FR-56).
	//
	// What it says afterwards is the printer's own word, and never a claim made from the module's
	// request alone: `Sent` only when the read-back reports a job (FR-58).
	import { ApiError } from '@prusa/connect';
	import { onMount } from 'svelte';

	import { moduleApi, reasonOf, type FileAnswer } from './api';
	import { durationText, DASH } from './format';
	import { heldHost } from './host';

	let { printer, path, stateWord = '', onclose } = $props<{
		printer: string;
		path: string;
		/** The printer's own state word, as the list last reported it, for the guard's sentence. */
		stateWord?: string;
		onclose: (outcome: 'sent' | 'none' | 'cancelled') => void;
	}>();

	const host = heldHost();
	const api = moduleApi(host);
	const t = host.t;

	type Phase = 'loading' | 'ready' | 'sending' | 'result';

	let element = $state<HTMLDialogElement | null>(null);
	let cancelButton = $state<HTMLButtonElement | null>(null);

	let phase = $state<Phase>('loading');
	let answer = $state<FileAnswer | null>(null);
	let unreadable = $state(false);
	let result = $state('');
	let sent = $state(false);

	onMount(() => {
		element?.showModal();
		void open();
	});

	const open = async (): Promise<void> => {
		try {
			const held = await api.readFile(printer, path);
			answer = held;

			if (!held.printable.allowed || !held.printable.confirmation) {
				phase = 'ready';

				return;
			}

			phase = 'ready';
		} catch {
			unreadable = true;
			phase = 'ready';
		}

		// Focus lands on Cancel rather than on the confirming button (ui §4.7).
		cancelButton?.focus();
	};

	const close = (): void => {
		const outcome = sent ? 'sent' : 'cancelled';

		element?.close();
		onclose(outcome);
	};

	const dismiss = (): void => {
		// While the request is in flight the dialog is modal and stays so.
		if (phase === 'sending') return;

		close();
	};

	const onCancelEvent = (event: Event): void => {
		event.preventDefault();

		if (phase !== 'sending') close();
	};

	const onBackdrop = (event: MouseEvent): void => {
		if (event.target !== element) return;

		dismiss();
	};

	const send = async (): Promise<void> => {
		const held = answer?.printable.confirmation;
		if (!held || phase !== 'ready') return;

		phase = 'sending';

		try {
			const done = await api.startPrint(printer, path, held.nonce);

			sent = true;
			result = done.printer_state
				? t('dialog.sent_state', { state: done.printer_state })
				: t('dialog.sent_unread');
		} catch (thrown) {
			const refused = thrown instanceof ApiError ? thrown : null;

			result = refusalLine(reasonOf(refused?.code), refused?.status ?? 0);
		}

		phase = 'result';
	};

	/** One of ui §4.8's lines, picked by the code the route refused with. */
	const refusalLine = (reason: string, status: number): string => {
		switch (reason) {
			case 'FILE_GONE':
				return t('dialog.not_sent_gone');
			case 'NOT_PERMITTED':
				return t('dialog.not_sent_permitted');
			case 'GRANT_MISSING':
				return t('dialog.not_sent_grant');
			case 'PRINTER_UNREACHABLE':
				return t('dialog.not_sent_unreachable');
			case 'CONFIRMATION_STALE':
				return t('dialog.not_sent_stale');
			case 'PRINT_REFUSED':
				return t('dialog.not_sent_refused');
			default:
				return status === 0 ? t('dialog.not_sent_offline') : t('dialog.not_sent_refused');
		}
	};

	const displayName = $derived(answer?.file.display_name ?? DASH);
	const printerName = $derived(answer?.file.printer_name ?? '');
	const printerModel = $derived(answer?.file.printer_model ?? '');
	const estimate = $derived(answer?.file.estimated_seconds ?? null);
	const allowed = $derived(answer?.printable.allowed === true && answer?.printable.confirmation !== undefined);
</script>

<dialog bind:this={element} oncancel={onCancelEvent} onclick={onBackdrop} aria-labelledby="start-print-title">
	<h2 id="start-print-title">{t('dialog.title')}</h2>

	{#if phase === 'loading'}
		<p class="quiet">{t('dialog.loading')}</p>
	{:else if unreadable}
		<p>{t('dialog.unreadable')}</p>
	{:else}
		<p class="name">{displayName}</p>
		<p class="on">
			{printerModel
				? t('dialog.on', { printer: printerName, model: printerModel })
				: t('dialog.on_no_model', { printer: printerName })}
		</p>

		{#if phase === 'result'}
			<p class="result">{result}</p>
		{:else if !allowed}
			<p class="result">
				{t('dialog.refused', { state: stateWord || t('dialog.no_state') })}
			</p>
		{:else if estimate !== null}
			<p class="what">{t('dialog.estimate', { duration: durationText(estimate) })}</p>
		{:else}
			<p class="what">{t('dialog.immediate')}</p>
		{/if}
	{/if}

	<div class="buttons">
		{#if phase === 'result'}
			<button type="button" class="primary" onclick={close}>{t('dialog.close')}</button>
		{:else}
			<button
				type="button"
				bind:this={cancelButton}
				disabled={phase === 'sending'}
				onclick={dismiss}>{t('dialog.cancel')}</button
			>
			<button
				type="button"
				class="primary"
				disabled={phase === 'sending' || phase === 'loading' || unreadable || !allowed}
				onclick={() => void send()}
			>
				{phase === 'sending' ? t('dialog.sending') : t('dialog.confirm')}
			</button>
		{/if}
	</div>
</dialog>

<style>
	dialog {
		width: min(460px, calc(100vw - 32px));
		padding: 20px;
		border: 1px solid var(--pe-line);
		border-radius: 8px;
		background: var(--pe-panel);
		color: var(--pe-ink);
		font-family: var(--font-sans, ui-sans-serif, system-ui, sans-serif);
		font-size: 14px;
		line-height: 1.5;
	}

	dialog::backdrop {
		background: rgb(0 0 0 / 40%);
	}

	h2 {
		margin: 0 0 12px;
		font-size: 16px;
	}

	p {
		margin: 0 0 6px;
	}

	.name {
		font-weight: 600;
		overflow-wrap: anywhere;
	}

	.on {
		color: var(--pe-quiet);
	}

	.what,
	.result {
		margin-top: 12px;
	}

	.quiet {
		color: var(--pe-quiet);
	}

	.buttons {
		display: flex;
		justify-content: flex-end;
		gap: 8px;
		margin-top: 18px;
	}

	button {
		padding: 7px 14px;
		border: 1px solid var(--pe-line-strong);
		border-radius: 6px;
		background: var(--pe-panel);
		color: var(--pe-ink);
		font: inherit;
		cursor: pointer;
	}

	button:disabled {
		color: var(--pe-off);
		cursor: not-allowed;
	}

	.primary {
		border-color: var(--pe-accent);
		background: var(--pe-accent);
		color: var(--pe-accent-ink);
		font-weight: 600;
	}

	.primary:disabled {
		border-color: var(--pe-line);
		background: var(--pe-sunken);
		color: var(--pe-off);
	}
</style>
