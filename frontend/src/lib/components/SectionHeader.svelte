<script lang="ts">
	let {
		eyebrow = '',
		title,
		href = '',
		linkLabel = 'View all'
	}: { eyebrow?: string; title: string; href?: string; linkLabel?: string } = $props();
</script>

<div class="head">
	<div>
		{#if eyebrow}<p class="eyebrow">{eyebrow}</p>{/if}
		<h2 class="display">{title}</h2>
	</div>
	{#if href}
		<a class="link link-underline mono" {href}>{linkLabel} <span aria-hidden="true">↗</span></a>
	{/if}
</div>

<style>
	.head {
		display: flex;
		align-items: flex-end;
		justify-content: space-between;
		gap: 20px;
		margin-bottom: clamp(22px, 3vw, 38px);
	}

	h2 {
		font-size: clamp(34px, 6vw, 78px);
		margin-top: 10px;
	}

	.link {
		flex-shrink: 0;
		padding-bottom: 6px;
	}

	@media (max-width: 640px) {
		.head {
			align-items: flex-start;
			flex-direction: column;
			gap: 12px;
		}
	}
</style>
