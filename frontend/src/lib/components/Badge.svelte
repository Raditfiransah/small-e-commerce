<script lang="ts">
	import type { Snippet } from 'svelte';

	let {
		tone = 'default',
		children
	}: {
		tone?: 'default' | 'dark' | 'accent' | 'ok' | 'warn' | 'outline' | 'muted';
		children: Snippet;
	} = $props();
</script>

<span class="badge badge-{tone}">{@render children()}</span>

<style>
	.badge {
		display: inline-flex;
		align-items: center;
		gap: 6px;
		padding: 5px 9px;
		border: 1px solid transparent;
		border-radius: var(--radius);
		font-family: var(--font-mono);
		font-size: 9px;
		letter-spacing: 0.14em;
		text-transform: uppercase;
		line-height: 1;
		white-space: nowrap;
	}

	.badge-default {
		background: var(--paper-2);
		color: var(--ink);
	}

	.badge-dark {
		background: var(--ink);
		color: var(--paper);
	}

	.badge-accent {
		background: var(--accent);
		color: #fff;
	}

	.badge-ok {
		background: rgba(18, 115, 74, 0.12);
		color: var(--ok);
		border-color: rgba(18, 115, 74, 0.25);
	}

	.badge-warn {
		background: rgba(154, 91, 0, 0.1);
		color: var(--warn);
		border-color: rgba(154, 91, 0, 0.25);
	}

	.badge-outline {
		background: transparent;
		color: var(--ink);
		border-color: var(--line);
	}

	.badge-muted {
		background: transparent;
		color: var(--muted);
		border-color: var(--line);
	}
</style>
