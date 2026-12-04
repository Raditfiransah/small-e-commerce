<script lang="ts">
	import type { Snippet } from 'svelte';

	type Variant = 'solid' | 'invert' | 'outline' | 'ghost' | 'accent';
	type Size = 'sm' | 'md' | 'lg';

	let {
		href,
		variant = 'solid',
		size = 'md',
		type = 'button',
		disabled = false,
		loading = false,
		block = false,
		onclick,
		children,
		class: className = ''
	}: {
		href?: string;
		variant?: Variant;
		size?: Size;
		type?: 'button' | 'submit' | 'reset';
		disabled?: boolean;
		loading?: boolean;
		block?: boolean;
		onclick?: (event: MouseEvent) => void;
		children: Snippet;
		class?: string;
	} = $props();

	const classes = $derived(
		['btn', `btn-${variant}`, `btn-${size}`, block ? 'btn-block' : '', className]
			.filter(Boolean)
			.join(' ')
	);
</script>

{#if href}
	<a {href} class={classes} aria-disabled={disabled || loading} {onclick}>
		{#if loading}<span class="dot" aria-hidden="true"></span>{/if}
		{@render children()}
	</a>
{:else}
	<button {type} class={classes} {disabled} {onclick}>
		{#if loading}<span class="dot" aria-hidden="true"></span>{/if}
		{@render children()}
	</button>
{/if}

<style>
	.btn {
		--btn-bg: var(--ink);
		--btn-fg: var(--paper);
		--btn-border: var(--ink);
		display: inline-flex;
		align-items: center;
		justify-content: center;
		gap: 10px;
		border: 1px solid var(--btn-border);
		background: var(--btn-bg);
		color: var(--btn-fg);
		font-family: var(--font-mono);
		font-size: 11px;
		letter-spacing: 0.14em;
		text-transform: uppercase;
		padding: 0 22px;
		height: 46px;
		border-radius: var(--radius);
		cursor: pointer;
		transition:
			background 0.2s ease,
			color 0.2s ease,
			border-color 0.2s ease,
			transform 0.2s ease;
		white-space: nowrap;
	}

	.btn:hover {
		transform: translateY(-1px);
	}

	.btn:active {
		transform: translateY(0);
	}

	.btn:disabled,
	.btn[aria-disabled='true'] {
		opacity: 0.45;
		cursor: not-allowed;
		transform: none;
	}

	.btn-sm {
		height: 36px;
		padding: 0 14px;
		font-size: 10px;
	}

	.btn-lg {
		height: 54px;
		padding: 0 30px;
		font-size: 12px;
	}

	.btn-block {
		width: 100%;
	}

	.btn-invert {
		--btn-bg: var(--paper);
		--btn-fg: var(--ink);
		--btn-border: var(--paper);
	}

	.btn-outline {
		--btn-bg: transparent;
		--btn-fg: var(--ink);
		--btn-border: var(--ink);
	}

	.btn-outline:hover {
		--btn-bg: var(--ink);
		--btn-fg: var(--paper);
	}

	.btn-ghost {
		--btn-bg: transparent;
		--btn-fg: var(--ink);
		--btn-border: transparent;
		padding-inline: 0;
	}

	.btn-ghost:hover {
		--btn-border: transparent;
		opacity: 0.6;
	}

	.btn-accent {
		--btn-bg: var(--acid);
		--btn-fg: var(--ink);
		--btn-border: var(--acid);
	}

	.dot {
		width: 6px;
		height: 6px;
		border-radius: 50%;
		background: currentColor;
		animation: pulse 0.9s ease-in-out infinite;
	}

	@keyframes pulse {
		0%,
		100% {
			opacity: 0.25;
		}
		50% {
			opacity: 1;
		}
	}
</style>
