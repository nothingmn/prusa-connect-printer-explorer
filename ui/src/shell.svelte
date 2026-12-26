<script lang="ts">
	// The bundle's one page, and the two screens it holds.
	//
	// `#/` is the Explorer and `#/details` is one file (ui §1). The host serves this bundle at
	// its declared entry and registers no catch-all, so the hash is resolved here once the page
	// has loaded: a deep link, a reload and the back button all land on the same screen.
	import { onMount } from 'svelte';

	import Details from './details.svelte';
	import Explorer from './explorer.svelte';
	import { route, watchRoute } from './router.svelte';

	onMount(() => watchRoute());

	const current = $derived(route());
</script>

<div class="prusa-explorer">
	{#if current.screen === 'details'}
		<Details params={current.params} />
	{:else}
		<Explorer params={current.params} />
	{/if}
</div>
