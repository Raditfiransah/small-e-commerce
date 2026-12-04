<script lang="ts">
	import { page } from '$app/state';
	import Button from '#lib/components/Button.svelte';

	const title = $derived(page.status === 404 ? 'Lost in the archive' : 'Something broke');
	const message = $derived(
		page.status === 404
			? 'This page does not exist, or the piece has already left the store.'
			: page.error?.message || 'An unexpected error interrupted the page.'
	);
</script>

<svelte:head>
	<title>{page.status} — FORM</title>
</svelte:head>

<section class="page container">
	<p class="eyebrow">Error {page.status}</p>
	<h1 class="display">{title}</h1>
	<p class="message">{message}</p>
	<div class="actions">
		<Button href="/">Back home</Button>
		<Button href="/shop" variant="outline">Shop all</Button>
	</div>
</section>

<style>
	h1 {
		font-size: clamp(48px, 10vw, 130px);
		margin-top: 18px;
		max-width: 12ch;
	}

	.message {
		margin-top: 20px;
		max-width: 52ch;
		color: var(--muted);
	}

	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: 10px;
		margin-top: 26px;
	}
</style>
