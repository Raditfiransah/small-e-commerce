<script lang="ts">
	import ProductCard from './ProductCard.svelte';
	import EmptyState from './EmptyState.svelte';
	import type { ShopProduct } from '#lib/products.ts';

	let {
		products,
		loading = false,
		emptyEyebrow = '',
		emptyTitle = 'Nothing here yet',
		emptyMessage = '',
		emptyActionLabel = '',
		emptyHref = '',
		skeletonCount = 8
	}: {
		products: ShopProduct[];
		loading?: boolean;
		emptyEyebrow?: string;
		emptyTitle?: string;
		emptyMessage?: string;
		emptyActionLabel?: string;
		emptyHref?: string;
		skeletonCount?: number;
	} = $props();
</script>

{#if loading}
	<div class="grid-products" aria-busy="true" aria-label="Loading products">
		{#each Array(skeletonCount) as _, index (index)}
			<div class="skeleton">
				<div class="thumb"></div>
				<div class="line wide"></div>
				<div class="line"></div>
			</div>
		{/each}
	</div>
{:else if products.length === 0}
	<EmptyState
		eyebrow={emptyEyebrow}
		title={emptyTitle}
		message={emptyMessage}
		actionLabel={emptyActionLabel}
		href={emptyHref}
	/>
{:else}
	<div class="grid-products">
		{#each products as product, index (product.id)}
			<ProductCard {product} {index} />
		{/each}
	</div>
{/if}

<style>
	.skeleton {
		display: flex;
		flex-direction: column;
		gap: 10px;
	}

	.thumb {
		aspect-ratio: 4 / 5;
		background: linear-gradient(
			90deg,
			var(--paper-2) 0%,
			var(--paper-3) 50%,
			var(--paper-2) 100%
		);
		background-size: 200% 100%;
		animation: shimmer 1.2s linear infinite;
	}

	.line {
		height: 10px;
		width: 55%;
		background: var(--paper-2);
	}

	.line.wide {
		width: 80%;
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
