<script lang="ts">
	import '../app.css';
	import { onMount } from 'svelte';
	import Header from '#lib/components/Header.svelte';
	import Footer from '#lib/components/Footer.svelte';
	import ToastHost from '#lib/components/ToastHost.svelte';
	import { auth } from '#lib/stores/auth.svelte.ts';
	import { cart } from '#lib/stores/cart.svelte.ts';
	import type { LayoutProps } from './$types';

	let { children }: LayoutProps = $props();

	onMount(() => {
		auth.init();
	});

	$effect(() => {
		if (auth.user) {
			cart.load(auth.user.id);
		} else {
			cart.reset();
		}
	});
</script>

<svelte:head>
	<title>FORM — Independent streetwear</title>
</svelte:head>

<Header />
<main>
	{@render children()}
</main>
<Footer />
<ToastHost />
