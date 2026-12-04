<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { onMount } from 'svelte';
	import Badge from '#lib/components/Badge.svelte';
	import Button from '#lib/components/Button.svelte';
	import EmptyState from '#lib/components/EmptyState.svelte';
	import Loader from '#lib/components/Loader.svelte';
	import ProductGrid from '#lib/components/ProductGrid.svelte';
	import ProductImage from '#lib/components/ProductImage.svelte';
	import QuantityStepper from '#lib/components/QuantityStepper.svelte';
	import { auth } from '#lib/stores/auth.svelte.ts';
	import { cart } from '#lib/stores/cart.svelte.ts';
	import { toasts } from '#lib/stores/toast.svelte.ts';
	import { errorMessage, createOrder, fetchShopProducts } from '#lib/services.ts';
	import { isSoldOut, orderProductId, orderVariantId, type ShopProduct } from '#lib/products.ts';
	import { formatPrice } from '#lib/format.ts';

	const id = $derived(page.params.id);

	let product = $state<ShopProduct | null>(null);
	let related = $state<ShopProduct[]>([]);
	let loading = $state(true);
	let error = $state('');
	let selectedImage = $state('');
	let selectedVariantId = $state('');
	let quantity = $state(1);
	let adding = $state(false);
	let buying = $state(false);

	const selectedVariant = $derived(
		product?.variants.find((variant) => variant.inventoryId === selectedVariantId) ??
			product?.variants[0] ??
			null
	);
	const hasVariants = $derived(Boolean(product?.variants.length));
	const purchasable = $derived(!hasVariants || Boolean(selectedVariant?.inventoryId));
	const displayPrice = $derived(selectedVariant?.price ?? product?.price ?? 0);
	const selectedStock = $derived(selectedVariant ? selectedVariant.stock : (product?.stock ?? 0));
	const soldOut = $derived(
		product ? (hasVariants ? !selectedVariant || selectedVariant.stock <= 0 : isSoldOut(product)) : false
	);
	const low = $derived(selectedStock > 0 && selectedStock <= 5);
	const maxQuantity = $derived(product ? Math.max(1, selectedStock) : 1);
	const images = $derived(product?.images?.length ? product.images : []);

	$effect(() => {
		if (quantity > maxQuantity) quantity = maxQuantity;
	});

	function selectImage(image: string) {
		selectedImage = image;
	}

	async function addToCart() {
		if (!auth.user || !product) return;
		adding = true;
		try {
			await cart.setItem(
				auth.user.id,
				orderProductId(product),
				orderVariantId(selectedVariant),
				quantity
			);
			toasts.success(`${product.name} added to cart.`);
		} catch (err) {
			toasts.error(errorMessage(err));
		} finally {
			adding = false;
		}
	}

	async function buyNow() {
		if (!auth.user || !product) return;
		buying = true;
		try {
			const order = await createOrder(
				[
					{
						product_id: orderProductId(product),
						variant_id: orderVariantId(selectedVariant),
						quantity
					}
				],
				auth.user.id
			);
			goto(`/orders/${order.id}?placed=1`);
		} catch (err) {
			toasts.error(errorMessage(err));
		} finally {
			buying = false;
		}
	}

	onMount(async () => {
		await auth.init();
		if (!auth.user) {
			loading = false;
			return;
		}
		try {
			const products = await fetchShopProducts();
			product = products.find((item) => item.id === id || item.inventoryId === id) ?? null;
			if (product) {
				selectedImage = product.images[0] ?? '';
				selectedVariantId =
					product.variants.find((variant) => variant.stock > 0)?.inventoryId ??
					product.variants[0]?.inventoryId ??
					'';
				quantity = 1;
				related = products
					.filter(
						(item) =>
							item.id !== product?.id &&
							item.categories.some((category) => product?.categories.includes(category))
					)
					.slice(0, 4);
			}
		} catch (err) {
			error = errorMessage(err);
		} finally {
			loading = false;
		}
	});
</script>

<svelte:head>
	<title>{product ? `${product.name} â€” FORM` : 'Piece â€” FORM'}</title>
</svelte:head>

<section class="page container">
	{#if loading}
		<Loader label="Loading piece" rows={5} />
	{:else if !auth.isAuthenticated}
		<EmptyState
			eyebrow="Members only"
			title="Sign in to view this piece"
			message="Log in to see full product details, live stock, and pricing."
			actionLabel="Log in"
			href={`/login?redirect=${encodeURIComponent(`/shop/${id}`)}`}
		/>
	{:else if error}
		<div class="notice" data-tone="error">{error}</div>
	{:else if !product}
		<EmptyState
			eyebrow="Not found"
			title="Piece not in the archive"
			message="This product may have been removed or the link is wrong."
			actionLabel="Back to shop"
			href="/shop"
		/>
	{:else}
		<nav class="crumbs mono" aria-label="Breadcrumb">
			<a href="/">Home</a>
			<span>/</span>
			<a href="/shop">Shop</a>
			<span>/</span>
			<span class="current">{product.name}</span>
		</nav>

		<div class="layout">
			<div class="gallery">
				<div class="main">
					<ProductImage src={selectedImage} alt={product.name} seed={0} ratio="3 / 4" eager />
					<div class="gallery-badges">
						{#if soldOut}<Badge tone="dark">Sold out</Badge>{/if}
						{#if low}<Badge tone="accent">Low stock</Badge>{/if}
					</div>
				</div>
				{#if images.length > 1}
					<div class="thumbs">
						{#each images as image, index (image)}
							<button
								class="thumb"
								class:active={selectedImage === image}
								onclick={() => selectImage(image)}
								aria-label={`View image ${index + 1}`}
							>
								<ProductImage src={image} alt={`${product.name} ${index + 1}`} seed={index} ratio="1 / 1" />
							</button>
						{/each}
					</div>
				{/if}
			</div>

			<div class="info">
				<div class="head">
					<p class="mono muted">{product.brand || 'FORM'}</p>
					<h1 class="display">{product.name}</h1>
					<div class="price-row">
						<span class="price">{formatPrice(displayPrice)}</span>
						<Badge tone={soldOut ? 'dark' : low ? 'accent' : 'ok'}>
							{soldOut ? 'Sold out' : `${selectedStock} in stock`}
						</Badge>
					</div>
				</div>

				{#if product.description}
					<p class="description">{product.description}</p>
				{/if}

				<div class="specs">
					{#if product.material}
						<div><span class="mono muted">Material</span><span>{product.material}</span></div>
					{/if}
					{#if product.categories.length}
						<div>
							<span class="mono muted">Category</span>
							<span>{product.categories.join(', ')}</span>
						</div>
					{/if}
					{#if product.collections.length}
						<div>
							<span class="mono muted">Collection</span>
							<span>{product.collections.join(', ')}</span>
						</div>
					{/if}
					{#if selectedVariant}
						<div>
							<span class="mono muted">SKU</span>
							<span>{selectedVariant.sku}</span>
						</div>
					{/if}
				</div>

				{#if product.variants.length}
					<div class="variants">
						<p class="mono muted">Available variants</p>
						<div class="chips">
							{#each product.variants as variant (variant.id)}
								<button
									class="chip"
									class:active={selectedVariant?.inventoryId === variant.inventoryId}
									disabled={!variant.inventoryId || variant.stock <= 0}
									onclick={() => (selectedVariantId = variant.inventoryId ?? '')}
								>
									{variant.size} / {variant.color}
									<span class="chip-stock mono">
										{variant.inventoryId ? `${variant.stock} left` : 'not synced'}
									</span>
								</button>
							{/each}
						</div>
						{#if !purchasable}
							<p class="fine">
								This variant is not synced to inventory yet. Choose another variant or ask an admin
								to sync the product.
							</p>
						{/if}
					</div>
				{/if}

				<div class="buy">
					<div class="qty-row">
						<span class="mono muted">Quantity</span>
						<QuantityStepper
							bind:value={quantity}
							min={1}
							max={maxQuantity}
							disabled={soldOut || !purchasable}
						/>
					</div>
					<div class="buy-actions">
						<Button
							variant="solid"
							size="lg"
							block
							loading={adding}
							disabled={soldOut || !purchasable || adding}
							onclick={addToCart}
						>
							{soldOut ? 'Sold out' : 'Add to cart'}
						</Button>
						<Button
							variant="outline"
							size="lg"
							block
							loading={buying}
							disabled={soldOut || !purchasable || buying}
							onclick={buyNow}
						>
							Buy now
						</Button>
					</div>
					<p class="fine">
						Free shipping over IDR 1.000.000. Ships in 48 hours. 14-day returns.
					</p>
				</div>

				<div class="accordions">
					<details open>
						<summary>Details</summary>
						<p>
							{product.description ||
								'Cut in a limited run. Heavyweight fabric, reinforced seams, and a fit that holds its shape.'}
						</p>
					</details>
					<details>
						<summary>Materials & care</summary>
						<p>
							{product.material || 'Premium heavyweight cotton blend.'} Cold wash inside out.
							Hang dry. Do not iron directly on prints.
						</p>
					</details>
					<details>
						<summary>Shipping & returns</summary>
						<p>
							Orders leave Jakarta within 48 hours. Tracked worldwide. Unworn pieces can be
							returned within 14 days in original packaging.
						</p>
					</details>
				</div>
			</div>
		</div>

		{#if related.length}
			<section class="related">
				<div class="related-head">
					<p class="eyebrow">Styled with</p>
					<h2 class="display">More from the drop</h2>
				</div>
				<ProductGrid products={related} />
			</section>
		{/if}
	{/if}
</section>

<style>
	.crumbs {
		display: flex;
		align-items: center;
		gap: 8px;
		color: var(--muted);
		margin-bottom: 22px;
	}

	.crumbs a:hover {
		color: var(--ink);
	}

	.current {
		color: var(--ink);
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
		max-width: 40vw;
	}

	.layout {
		display: grid;
		grid-template-columns: 1.1fr 0.9fr;
		gap: clamp(28px, 5vw, 76px);
		align-items: start;
	}

	.gallery {
		display: flex;
		flex-direction: column;
		gap: 10px;
	}

	.main {
		position: relative;
	}

	.gallery-badges {
		position: absolute;
		top: 12px;
		left: 12px;
		display: flex;
		gap: 6px;
	}

	.thumbs {
		display: grid;
		grid-template-columns: repeat(5, 1fr);
		gap: 8px;
	}

	.thumb {
		padding: 0;
		border: 1px solid transparent;
		background: transparent;
		cursor: pointer;
		opacity: 0.6;
		transition: opacity 0.2s ease;
	}

	.thumb:hover,
	.thumb.active {
		opacity: 1;
	}

	.thumb.active {
		border-color: var(--ink);
	}

	.info {
		position: sticky;
		top: 90px;
		display: flex;
		flex-direction: column;
		gap: 22px;
	}

	.head {
		display: flex;
		flex-direction: column;
		gap: 8px;
	}

	h1 {
		font-size: clamp(36px, 5vw, 66px);
	}

	.price-row {
		display: flex;
		align-items: center;
		gap: 14px;
		margin-top: 4px;
	}

	.price {
		font-family: var(--font-mono);
		font-size: 16px;
	}

	.description {
		color: #3a3833;
		max-width: 48ch;
	}

	.specs {
		display: flex;
		flex-direction: column;
		border-top: 1px solid var(--line);
	}

	.specs > div {
		display: flex;
		justify-content: space-between;
		gap: 16px;
		padding-block: 10px;
		border-bottom: 1px solid var(--line);
		font-size: 13px;
	}

	.variants {
		display: flex;
		flex-direction: column;
		gap: 10px;
	}

	.chips {
		display: flex;
		flex-wrap: wrap;
		gap: 8px;
	}

	.chip {
		display: inline-flex;
		flex-direction: column;
		align-items: flex-start;
		gap: 2px;
		padding: 8px 12px;
		border: 1px solid var(--line);
		border-radius: var(--radius);
		background: transparent;
		color: inherit;
		cursor: pointer;
		font-family: var(--font-mono);
		font-size: 10px;
		letter-spacing: 0.08em;
		text-transform: uppercase;
	}

	.chip.active {
		border-color: var(--ink);
		background: var(--paper-2);
	}

	.chip:disabled {
		opacity: 0.4;
		cursor: not-allowed;
	}

	.chip-stock {
		font-size: 9px;
		letter-spacing: 0;
		text-transform: none;
		color: var(--muted);
	}

	.buy {
		display: flex;
		flex-direction: column;
		gap: 12px;
		padding-top: 6px;
	}

	.qty-row {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 16px;
	}

	.buy-actions {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: 10px;
	}

	.fine {
		font-size: 11px;
		color: var(--muted);
	}

	.accordions {
		border-top: 1px solid var(--line);
	}

	details {
		border-bottom: 1px solid var(--line);
		padding-block: 14px;
	}

	summary {
		cursor: pointer;
		font-family: var(--font-mono);
		font-size: 10px;
		letter-spacing: 0.14em;
		text-transform: uppercase;
		list-style: none;
		display: flex;
		justify-content: space-between;
	}

	summary::after {
		content: '+';
	}

	details[open] summary::after {
		content: 'âˆ’';
	}

	details p {
		margin-top: 10px;
		color: var(--muted);
		font-size: 13px;
		max-width: 52ch;
	}

	.related {
		margin-top: clamp(56px, 8vw, 110px);
		padding-top: clamp(28px, 4vw, 48px);
		border-top: 1px solid var(--line);
	}

	.related-head {
		margin-bottom: clamp(20px, 3vw, 34px);
	}

	.related-head h2 {
		font-size: clamp(32px, 5vw, 64px);
		margin-top: 10px;
	}

	@media (max-width: 900px) {
		.layout {
			grid-template-columns: 1fr;
		}

		.info {
			position: static;
		}

		.buy-actions {
			grid-template-columns: 1fr;
		}
	}
</style>

