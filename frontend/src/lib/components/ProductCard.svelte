<script lang="ts">
	import Badge from './Badge.svelte';
	import ProductImage from './ProductImage.svelte';
	import { formatPrice } from '#lib/format.ts';
	import { isLowStock, isSoldOut, type ShopProduct } from '#lib/products.ts';

	let { product, index = 0 }: { product: ShopProduct; index?: number } = $props();

	const soldOut = $derived(isSoldOut(product));
	const low = $derived(isLowStock(product));
	const category = $derived(product.categories[0] ?? product.collections[0] ?? 'Collection');
</script>

<a class="card" href={`/shop/${product.id}`} class:sold-out={soldOut}>
	<div class="media-wrap">
		<ProductImage src={product.images[0]} alt={product.name} seed={index} />
		<div class="badges">
			{#if soldOut}
				<Badge tone="dark">Sold out</Badge>
			{:else if low}
				<Badge tone="accent">Low stock</Badge>
			{/if}
		</div>
		<span class="view">View piece <span aria-hidden="true">↗</span></span>
	</div>
	<div class="meta">
		<div class="row">
			<h3>{product.name}</h3>
			<span class="price">{formatPrice(product.price)}</span>
		</div>
		<p class="sub">{[product.brand, category].filter(Boolean).join(' / ')}</p>
	</div>
</a>

<style>
	.card {
		display: flex;
		flex-direction: column;
		gap: 12px;
		min-width: 0;
	}

	.media-wrap {
		position: relative;
		overflow: hidden;
		background: var(--paper-2);
	}

	.badges {
		position: absolute;
		top: 10px;
		left: 10px;
		display: flex;
		gap: 6px;
		z-index: 2;
	}

	.view {
		position: absolute;
		left: 0;
		right: 0;
		bottom: 0;
		padding: 12px 14px;
		background: var(--ink);
		color: var(--paper);
		font-family: var(--font-mono);
		font-size: 10px;
		letter-spacing: 0.16em;
		text-transform: uppercase;
		display: flex;
		justify-content: space-between;
		transform: translateY(101%);
		transition: transform 0.3s cubic-bezier(0.2, 0.7, 0.2, 1);
		z-index: 2;
	}

	.card:hover .view {
		transform: translateY(0);
	}

	.card.sold-out :global(.media) {
		opacity: 0.72;
	}

	.meta {
		display: flex;
		flex-direction: column;
		gap: 3px;
	}

	.row {
		display: flex;
		align-items: baseline;
		justify-content: space-between;
		gap: 10px;
	}

	h3 {
		font-size: 13px;
		font-weight: 600;
		letter-spacing: 0.01em;
		line-height: 1.3;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	.price {
		font-family: var(--font-mono);
		font-size: 11px;
		white-space: nowrap;
	}

	.sub {
		font-family: var(--font-mono);
		font-size: 9px;
		letter-spacing: 0.12em;
		text-transform: uppercase;
		color: var(--muted);
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	@media (hover: none) {
		.view {
			display: none;
		}
	}
</style>
