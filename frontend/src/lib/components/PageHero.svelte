<script lang="ts">
	import type { Snippet } from 'svelte';

	let {
		eyebrow = '',
		title,
		description = '',
		meta = '',
		children
	}: {
		eyebrow?: string;
		title: string;
		description?: string;
		meta?: string;
		children?: Snippet;
	} = $props();
</script>

<header class="hero">
	<div class="container">
		<div class="top">
			{#if eyebrow}<p class="eyebrow">{eyebrow}</p>{/if}
			{#if meta}<span class="meta mono">{meta}</span>{/if}
		</div>
		<h1 class="display">{title}</h1>
		{#if description}<p class="description">{description}</p>{/if}
		{#if children}<div class="actions">{@render children()}</div>{/if}
	</div>
</header>

<style>
	.hero {
		padding-block: clamp(34px, 5vw, 72px) clamp(24px, 3vw, 44px);
		border-bottom: 1px solid var(--line);
	}

	.top {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 16px;
		margin-bottom: clamp(18px, 3vw, 32px);
	}

	.meta {
		color: var(--muted);
	}

	h1 {
		font-size: clamp(52px, 11vw, 148px);
	}

	.description {
		margin-top: 18px;
		max-width: 56ch;
		color: var(--muted);
	}

	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: 10px;
		margin-top: 22px;
	}
</style>
