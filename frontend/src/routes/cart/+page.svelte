<script lang="ts">
	import { goto } from '$app/navigation';
	import { onMount } from 'svelte';
	import Button from '#lib/components/Button.svelte';
	import EmptyState from '#lib/components/EmptyState.svelte';
	import Loader from '#lib/components/Loader.svelte';
	import ProductImage from '#lib/components/ProductImage.svelte';
	import QuantityStepper from '#lib/components/QuantityStepper.svelte';
	import { auth } from '#lib/stores/auth.svelte.ts';
	import { cart } from '#lib/stores/cart.svelte.ts';
	import { toasts } from '#lib/stores/toast.svelte.ts';
	import { errorMessage, fetchShopProducts } from '#lib/services.ts';
	import { indexProducts, resolveProduct, type ShopProduct } from '#lib/products.ts';
	import { formatPrice } from '#lib/format.ts';

	let products = $state<ShopProduct[]>([]);
	let loading = $state(true);
	let busyId = $state<string | null>(null);

	const index = $derived(indexProducts(products));

	const lines = $derived(
		cart.items.map((item) => {
			const product = resolveProduct(index, item.product_id);
			const variant =
				product?.variants.find((entry) => entry.inventoryId === item.variant_id) ?? null;
			return {
				item,
				product,
				variant,
				price: variant?.price ?? product?.price ?? 0,
				key: `${item.product_id}:${item.variant_id ?? ''}`
			};
		})
	);

	const subtotal = $derived(
		lines.reduce((total, line) => total + line.price * line.item.quantity, 0)
	);

	const shipping = $derived(subtotal > 0 && subtotal < 1_000_000 ? 25_000 : 0);
	const total = $derived(subtotal + shipping);

	async function updateQuantity(productId: string, variantId: string | undefined, quantity: number) {
		if (!auth.user) return;
		busyId = `${productId}:${variantId ?? ''}`;
		try {
			await cart.setItem(auth.user.id, productId, variantId, quantity);
		} catch (err) {
			toasts.error(errorMessage(err));
		} finally {
			busyId = null;
		}
	}

	async function removeLine(productId: string, variantId: string | undefined) {
		if (!auth.user) return;
		busyId = `${productId}:${variantId ?? ''}`;
		try {
			await cart.removeItem(auth.user.id, productId, variantId);
			toasts.info('Piece removed from cart.');
		} catch (err) {
			toasts.error(errorMessage(err));
		} finally {
			busyId = null;
		}
	}

	async function clearAll() {
		if (!auth.user) return;
		if (!window.confirm('Remove every piece from your cart?')) return;
		try {
			await cart.clear(auth.user.id);
			toasts.info('Cart cleared.');
		} catch (err) {
			toasts.error(errorMessage(err));
		}
	}

	onMount(async () => {
		await auth.init();
		if (!auth.user) {
			loading = false;
			return;
		}
		try {
			await cart.load(auth.user.id);
			products = await fetchShopProducts();
		} catch (err) {
			toasts.error(errorMessage(err));
		} finally {
			loading = false;
		}
	});
</script>

<svelte:head>
	<title>Cart â€” FORM</title>
</svelte:head>

<section class="page container">
	<header class="head">
		<div>
			<p class="eyebrow">Your selection</p>
			<h1 class="display">Cart</h1>
		</div>
		{#if cart.count > 0}
			<span class="mono muted">{cart.count} {cart.count === 1 ? 'piece' : 'pieces'}</span>
		{/if}
	</header>

	{#if loading}
		<Loader label="Loading cart" rows={4} />
	{:else if !auth.isAuthenticated}
		<EmptyState
			eyebrow="Members only"
			title="Sign in to see your cart"
			message="Your cart is tied to your account. Log in to keep building your selection."
			actionLabel="Log in"
			href="/login?redirect=/cart"
		/>
	{:else if lines.length === 0}
		<EmptyState
			eyebrow="Empty"
			title="Your cart is quiet"
			message="No pieces selected yet. Browse the current drop and add something heavy."
			actionLabel="Shop all"
			href="/shop"
		/>
	{:else}
		<div class="layout">
			<div class="lines">
				{#each lines as line (line.key)}
					<article class="line" data-busy={busyId === line.key}>
						<a
							class="thumb"
							href={line.product ? `/shop/${line.product.id}` : '/shop'}
							aria-label={line.product?.name ?? 'View piece'}
						>
							<ProductImage
								src={line.product?.images[0]}
								alt={line.product?.name ?? 'Piece'}
								seed={0}
								ratio="1 / 1"
							/>
						</a>

						<div class="details">
							<div class="line-head">
								<div>
									<a class="name" href={line.product ? `/shop/${line.product.id}` : '/shop'}>
										{line.product?.name ?? 'Unknown piece'}
									</a>
									<p class="mono muted">
										{line.product?.brand || 'FORM'}
										{line.variant ? ` / ${line.variant.size} / ${line.variant.color}` : ''}
										{line.product?.categories?.[0] ? ` / ${line.product.categories[0]}` : ''}
									</p>
								</div>
								<span class="line-price">
									{formatPrice(line.price * line.item.quantity)}
								</span>
							</div>

							<div class="line-actions">
								<QuantityStepper
									value={line.item.quantity}
									min={1}
									max={99}
									disabled={busyId === line.key}
									onchange={(value) =>
										updateQuantity(line.item.product_id, line.item.variant_id, value)}
								/>
								<span class="unit mono muted">
									{formatPrice(line.price)} each
								</span>
								<button
									class="remove mono"
									disabled={busyId === line.key}
									onclick={() => removeLine(line.item.product_id, line.item.variant_id)}
								>
									Remove
								</button>
							</div>
						</div>
					</article>
				{/each}

				<div class="line-foot">
					<Button href="/shop" variant="ghost">â† Continue shopping</Button>
					<button class="clear mono" onclick={clearAll}>Clear cart</button>
				</div>
			</div>

			<aside class="summary">
				<p class="mono muted">Order summary</p>
				<div class="sum-row">
					<span>Subtotal</span>
					<span class="mono">{formatPrice(subtotal)}</span>
				</div>
				<div class="sum-row">
					<span>Shipping</span>
					<span class="mono">{shipping === 0 ? 'Free' : formatPrice(shipping)}</span>
				</div>
				{#if subtotal > 0 && subtotal < 1_000_000}
					<p class="ship-note">
						Add {formatPrice(1_000_000 - subtotal)} more for free shipping.
					</p>
				{/if}
				<div class="sum-total">
					<span>Total</span>
					<span class="mono">{formatPrice(total)}</span>
				</div>
				<Button href="/checkout" variant="solid" size="lg" block>Checkout</Button>
				<p class="fine">
					Taxes included. Payment is captured securely at checkout. 14-day returns.
				</p>
			</aside>
		</div>
	{/if}
</section>

<style>
	.head {
		display: flex;
		align-items: flex-end;
		justify-content: space-between;
		gap: 16px;
		padding-bottom: 24px;
		border-bottom: 1px solid var(--line);
		margin-bottom: clamp(20px, 3vw, 36px);
	}

	h1 {
		font-size: clamp(56px, 10vw, 130px);
		margin-top: 12px;
	}

	.layout {
		display: grid;
		grid-template-columns: 1.5fr 0.8fr;
		gap: clamp(28px, 5vw, 70px);
		align-items: start;
	}

	.lines {
		display: flex;
		flex-direction: column;
	}

	.line {
		display: grid;
		grid-template-columns: 110px 1fr;
		gap: 18px;
		padding-block: 20px;
		border-bottom: 1px solid var(--line);
		transition: opacity 0.2s ease;
	}

	.line[data-busy='true'] {
		opacity: 0.55;
	}

	.thumb {
		display: block;
		border: 1px solid var(--line);
	}

	.details {
		display: flex;
		flex-direction: column;
		justify-content: space-between;
		gap: 16px;
		min-width: 0;
	}

	.line-head {
		display: flex;
		justify-content: space-between;
		gap: 16px;
	}

	.name {
		font-size: 16px;
		font-weight: 600;
		letter-spacing: -0.01em;
	}

	.name:hover {
		text-decoration: underline;
	}

	.line-head p {
		margin-top: 4px;
	}

	.line-price {
		font-family: var(--font-mono);
		font-size: 12px;
		white-space: nowrap;
	}

	.line-actions {
		display: flex;
		align-items: center;
		flex-wrap: wrap;
		gap: 14px;
	}

	.unit {
		font-size: 10px;
	}

	.remove {
		background: transparent;
		border: 0;
		padding: 0;
		cursor: pointer;
		color: var(--muted);
		text-decoration: underline;
		text-underline-offset: 3px;
	}

	.remove:hover {
		color: var(--accent);
	}

	.remove:disabled {
		opacity: 0.4;
		cursor: not-allowed;
	}

	.line-foot {
		display: flex;
		align-items: center;
		justify-content: space-between;
		padding-top: 18px;
	}

	.clear {
		background: transparent;
		border: 0;
		cursor: pointer;
		color: var(--muted);
		text-decoration: underline;
		text-underline-offset: 3px;
	}

	.clear:hover {
		color: var(--accent);
	}

	.summary {
		position: sticky;
		top: 90px;
		display: flex;
		flex-direction: column;
		gap: 14px;
		padding: clamp(20px, 3vw, 30px);
		background: var(--paper-2);
		border: 1px solid var(--line);
	}

	.sum-row {
		display: flex;
		justify-content: space-between;
		gap: 16px;
		font-size: 14px;
	}

	.ship-note {
		font-size: 12px;
		color: var(--muted);
	}

	.sum-total {
		display: flex;
		justify-content: space-between;
		gap: 16px;
		padding-top: 14px;
		border-top: 1px solid var(--line);
		font-size: 17px;
		font-weight: 600;
	}

	.fine {
		font-size: 11px;
		color: var(--muted);
	}

	@media (max-width: 900px) {
		.layout {
			grid-template-columns: 1fr;
		}

		.summary {
			position: static;
		}

		.line {
			grid-template-columns: 84px 1fr;
		}
	}
</style>

