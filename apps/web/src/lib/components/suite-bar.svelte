<script lang="ts">
	import { onMount } from 'svelte';
	import { auth } from '#lib/stores/auth.ts';
	import { loadSuiteConfig, mountSuiteBar, type SuiteConfig } from '#lib/suite/suite-bar.ts';

	let config = $state.raw<SuiteConfig | null>(null);
	let host = $state<HTMLDivElement>();
	const name = $derived($auth.user?.display_name ?? '');
	const email = $derived($auth.user?.email ?? '');

	onMount(() => {
		void loadSuiteConfig('/api/v1/suite/config').then((loaded) => {
			config = loaded;
		});
	});
	$effect(() => {
		if (!config || !host || !email) return;
		return mountSuiteBar(host, config, { name, email });
	});
</script>

<!-- The top bar shared by every app of the suite. A standalone instance has none. -->
{#if config && email}<div bind:this={host}></div>{/if}
