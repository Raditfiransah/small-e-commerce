<script lang="ts">
	let {
		items = ['New season', 'Limited run', 'No restock'],
		tone = 'dark',
		speed = 26
	}: { items?: string[]; tone?: 'light' | 'dark' | 'accent'; speed?: number } = $props();

	const loop = $derived([...items, ...items, ...items]);
</script>

<div class="marquee" data-tone={tone}>
	<div class="track" style:animation-duration={`${speed}s`}>
		{#each [0, 1] as group (group)}
			<div class="group" aria-hidden={group === 1}>
				{#each loop as item, index (index)}
					<span class="item">{item}</span>
					<span class="sep" aria-hidden="true">✦</span>
				{/each}
			</div>
		{/each}
	</div>
</div>

<style>
	.marquee {
		overflow: hidden;
		border-top: 1px solid var(--line);
		border-bottom: 1px solid var(--line);
		background: var(--paper);
		color: var(--ink);
	}

	.marquee[data-tone='dark'] {
		background: var(--ink);
		color: var(--paper);
		border-color: var(--ink);
	}

	.marquee[data-tone='accent'] {
		background: var(--acid);
		color: var(--ink);
		border-color: var(--acid);
	}

	.track {
		display: flex;
		width: max-content;
		animation: scroll linear infinite;
	}

	.group {
		display: flex;
		align-items: center;
		gap: 22px;
		padding: 12px 22px;
	}

	.item {
		font-family: var(--font-mono);
		font-size: 11px;
		letter-spacing: 0.18em;
		text-transform: uppercase;
		white-space: nowrap;
	}

	.sep {
		font-size: 10px;
		opacity: 0.55;
	}

	@keyframes scroll {
		from {
			transform: translateX(0);
		}
		to {
			transform: translateX(-50%);
		}
	}

	@media (prefers-reduced-motion: reduce) {
		.track {
			animation: none;
		}
	}
</style>
