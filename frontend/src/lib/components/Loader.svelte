<script lang="ts">
	let { label = 'Loading', rows = 3 }: { label?: string; rows?: number } = $props();
</script>

<div class="loader" role="status" aria-live="polite">
	<span class="sr-only">{label}</span>
	{#each Array(rows) as _, index (index)}
		<span class="bar" style:width={`${100 - index * 18}%`}></span>
	{/each}
</div>

<style>
	.loader {
		display: flex;
		flex-direction: column;
		gap: 10px;
		padding-block: 24px;
	}

	.bar {
		height: 12px;
		background: linear-gradient(
			90deg,
			var(--paper-2) 0%,
			var(--paper-3) 50%,
			var(--paper-2) 100%
		);
		background-size: 200% 100%;
		animation: shimmer 1.2s linear infinite;
	}

	@keyframes shimmer {
		from {
			background-position: 200% 0;
		}
		to {
			background-position: -200% 0;
		}
	}
</style>
