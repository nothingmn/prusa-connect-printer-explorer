<script lang="ts">
	// One file's preview, in one of four boxes and never a fifth.
	//
	// The picture is asked for through the host's client transport and not as an `<img src>`,
	// because the four outcomes are told apart by a status and an image element shows one broken
	// picture for all of them (ui §4.2, design §13.4):
	//
	//   404 from the resolved source            → `no preview`
	//   401 or 403                              → the permission reason
	//   503 PREVIEW_UNAVAILABLE                 → the host's own device route, with this session
	//   anything else, or a request that failed  → `the preview could not be loaded`
	//
	// The host's device route is asked the same way, so its 403 (an operator sees the picture, a
	// viewer sees the reason) is a status this component can read rather than a blank box
	// (PMC-02).
	//
	// The box never changes size, whatever it holds: a missing image may not shift the layout.
	import { ApiError } from '@prusa/connect';
	import { onDestroy } from 'svelte';

	import { moduleApi, reasonOf } from './api';
	import { heldHost } from './host';

	let {
		printer,
		path,
		variant = 'wide',
		hasThumbnail = 'unknown',
	} = $props<{
		printer: string;
		path: string;
		/** `icon` is the grid's 48x32 cell, `live` the pane's 240 px, `wide` the page's 320 px. */
		variant?: 'icon' | 'live' | 'wide';
		/** The record's own `has_thumbnail`: `present`, `absent` or `unknown`. */
		hasThumbnail?: string;
	}>();

	const host = heldHost();
	const api = moduleApi(host);
	const t = host.t;

	type Status = 'pending' | 'shown' | 'none' | 'needs' | 'failed';

	let status = $state<Status>('pending');
	let shownUrl = $state('');

	let token = 0;

	const release = (): void => {
		if (shownUrl !== '') {
			URL.revokeObjectURL(shownUrl);
			shownUrl = '';
		}
	};

	const pictureOf = async (response: Response): Promise<string> => URL.createObjectURL(await response.blob());

	/** The host's own device thumbnail route: what an operator sees when PrusaLink is absent. */
	const fromHost = async (mine: number, which: { printer: string; path: string }): Promise<void> => {
		try {
			const response = await api.deviceThumbnail(which.printer, which.path);
			if (mine !== token) return;

			shownUrl = await pictureOf(response);
			if (mine !== token) return;

			status = 'shown';
		} catch (thrown) {
			if (mine !== token) return;

			const refused = thrown instanceof ApiError ? thrown : null;

			switch (refused?.status) {
				case 404:
					status = 'none';
					break;
				case 401:
				case 403:
					status = 'needs';
					break;
				default:
					status = 'failed';
			}
		}
	};

	const load = async (mine: number, which: { printer: string; path: string; hasThumbnail: string }): Promise<void> => {
		release();
		status = 'pending';

		// The record already says the printer has no picture for this file: the module is not
		// asked, and the box says so rather than showing a failure.
		if (which.hasThumbnail === 'absent') {
			status = 'none';

			return;
		}

		try {
			const response = await api.readThumbnail(which.printer, which.path);
			if (mine !== token) return;

			const next = await pictureOf(response);
			if (mine !== token) {
				URL.revokeObjectURL(next);

				return;
			}

			shownUrl = next;
			status = 'shown';
		} catch (thrown) {
			if (mine !== token) return;

			const refused = thrown instanceof ApiError ? thrown : null;
			const code = refused?.status ?? 0;
			const reason = reasonOf(refused?.code);

			// `no preview` is only ever the printer's own 404 after a successful resolve. A
			// failure that merely could not say is not the same answer (FR-91, R-2).
			if (code === 404 || reason === 'NO_THUMBNAIL') {
				status = 'none';

				return;
			}

			if (code === 401 || code === 403) {
				status = 'needs';

				return;
			}

			// PrusaLink is not configured for this printer: the host's own route is the source
			// an operator can reach, and this is the only place the bundle asks it.
			if (code === 503 || reason === 'PREVIEW_UNAVAILABLE') {
				await fromHost(mine, which);

				return;
			}

			status = 'failed';
		}
	};

	$effect(() => {
		const which = { printer, path, hasThumbnail };
		const mine = (token += 1);

		void load(mine, which);
	});

	onDestroy(release);

	const word = $derived(
		status === 'none'
			? t('preview.none')
			: status === 'needs'
				? t('preview.needs_operator')
				: status === 'failed'
					? t('preview.failed')
					: '',
	);

	const caption = $derived(
		status === 'none'
			? t('preview.none_caption')
			: status === 'needs'
				? t('preview.needs_operator')
				: status === 'failed'
					? t('preview.failed')
					: t('preview.caption'),
	);
</script>

<div class="thumb thumb--{variant}" class:thumb--absent={status === 'none'}>
	{#if status === 'shown'}
		<img src={shownUrl} alt="" decoding="async" loading="lazy" />
	{:else if variant === 'icon'}
		<span class="glyph" aria-hidden="true">▭</span>
	{:else if status === 'pending'}
		<span class="pending" aria-hidden="true"></span>
	{:else}
		<span class="word">{word}</span>
	{/if}
</div>

{#if variant === 'wide' && status !== 'pending'}
	<p class="caption">{caption}</p>
{/if}

<style>
	.thumb {
		display: flex;
		align-items: center;
		justify-content: center;
		overflow: hidden;
		border: 1px solid var(--pe-line);
		border-radius: 6px;
		background: var(--pe-sunken);
		color: var(--pe-quiet);
	}

	/* The three sizes ui §3.6, §3.3 and §4.2 name, and no fourth. */
	.thumb--icon {
		width: 48px;
		height: 32px;
		border-radius: 4px;
	}

	.thumb--live {
		width: 240px;
		min-height: 133px;
	}

	.thumb--wide {
		width: 320px;
		min-height: 177px;
	}

	img {
		display: block;
		width: 100%;
		height: auto;
	}

	.thumb--icon img {
		width: 100%;
		height: 100%;
		object-fit: contain;
	}

	.glyph {
		font-size: 16px;
		line-height: 1;
		color: var(--pe-off);
	}

	.word {
		padding: 8px 12px;
		text-align: center;
		font-size: 12px;
	}

	.thumb--wide .word {
		font-size: 13px;
	}

	.caption {
		margin: 6px 0 0;
		color: var(--pe-quiet);
		font-size: 12px;
	}
</style>
