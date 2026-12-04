<script lang="ts">
	import type { Snippet } from 'svelte';
	import Button from './Button.svelte';

	let {
		eyebrow = '',
		title,
		message = '',
		actionLabel = '',
		href = '',
		children
	}: {
		eyebrow?: string;
		title: string;
		message?: string;
		actionLabel?: string;
		href?: string;
		children?: Snippet;
	} = $props();
</script>

<div class="empty">
	{#if eyebrow}<p class="eyebrow">{eyebrow}</p>{/if}
	<h2 class="display">{title}</h2>
	{#if message}<p class="message">{message}</p>{/if}
	{#if children}
		<div class="actions">{@render children()}</div>
	{:else if actionLabel && href}
		<div class="actions"><Button href={href}>{actionLabel}</Button></div>
	{/if}
</div>

<style>
	.empty {
		display: flex;
		flex-direction: column;
		align-items: flex-start;
		gap: 14px;
		padding: clamp(32px, 6vw, 72px) 0;
		border-top: 1px solid var(--line);
		border-bottom: 1px solid var(--line);
	}

	h2 {
		font-size: clamp(34px, 6vw, 72px);
		max-width: 14ch;
	}

	.message {
		max-width: 46ch;
		color: var(--muted);
	}

	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: 10px;
		margin-top: 8px;
	}
</style>
