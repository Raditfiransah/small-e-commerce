<script lang="ts">
	import { goto } from '$app/navigation';
	import { onMount } from 'svelte';
	import Button from '#lib/components/Button.svelte';
	import EmptyState from '#lib/components/EmptyState.svelte';
	import Input from '#lib/components/Input.svelte';
	import Loader from '#lib/components/Loader.svelte';
	import { auth } from '#lib/stores/auth.svelte.ts';
	import { cart } from '#lib/stores/cart.svelte.ts';
	import { toasts } from '#lib/stores/toast.svelte.ts';
	import { createOrder, errorMessage, fetchShopProducts } from '#lib/services.ts';
	import { indexProducts, resolveProduct, type ShopProduct } from '#lib/products.ts';
	import { formatPrice } from '#lib/format.ts';

	let products = $state<ShopProduct[]>([]);
	let loading = $state(true);
	let placing = $state(false);
	let error = $state('');

	let fullName = $state('');
	let email = $state('');
	let phone = $state('');
	let address = $state('');
	let city = $state('');
	let postal = $state('');
	let notes = $state('');
	let paymentMethod = $state('card');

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
				price: variant?.price ?? product?.price ?? 0
			};
		})
	);
	const subtotal = $derived(
		lines.reduce((total, line) => total + line.price * line.item.quantity, 0)
	);
	const shipping = $derived(subtotal > 0 && subtotal < 1_000_000 ? 25_000 : 0);
	const total = $derived(subtotal + shipping);

	async function placeOrder(event: SubmitEvent) {
		event.preventDefault();
		if (!auth.user || placing) return;

		error = '';
		placing = true;

		try {
			const order = await createOrder(
				cart.items.map((item) => ({
					product_id: item.product_id,
					variant_id: item.variant_id,
					quantity: item.quantity
				})),
				auth.user.id
			);

			await cart.clear(auth.user.id);
			toasts.success('Order placed. Waiting for stock reservation.');
			goto(`/orders/${order.id}?placed=1`);
		} catch (err) {
			error = errorMessage(err);
			toasts.error(error);
		} finally {
			placing = false;
		}
	}

	onMount(async () => {
		await auth.init();
		if (!auth.user) {
			goto('/login?redirect=/checkout');
			return;
		}

		fullName = auth.user.name || '';
		email = auth.user.email || '';

		try {
			await cart.load(auth.user.id);
			products = await fetchShopProducts();
		} catch (err) {
			error = errorMessage(err);
		} finally {
			loading = false;
		}
	});
</script>

<svelte:head>
	<title>Checkout â€” FORM</title>
</svelte:head>

<section class="page container">
	<header class="head">
		<div>
			<p class="eyebrow">Secure checkout</p>
			<h1 class="display">Checkout</h1>
		</div>
		<span class="mono muted">Step 1 of 1</span>
	</header>

	{#if loading}
		<Loader label="Preparing checkout" rows={5} />
	{:else if cart.items.length === 0}
		<EmptyState
			eyebrow="Nothing to pay"
			title="Your cart is empty"
			message="Add a piece before checking out."
			actionLabel="Shop all"
			href="/shop"
		/>
	{:else}
		<form class="layout" onsubmit={placeOrder}>
			<div class="form">
				{#if error}
					<div class="notice" data-tone="error">{error}</div>
				{/if}

				<section class="block">
					<div class="block-head">
						<span class="num mono">01</span>
						<h2>Contact</h2>
					</div>
					<div class="field-row">
						<Input label="Full name" bind:value={fullName} name="full-name" required autocomplete="name" />
						<Input label="Email" type="email" bind:value={email} name="email" required autocomplete="email" />
					</div>
					<Input label="Phone" type="tel" bind:value={phone} name="phone" placeholder="+62 812 3456 7890" autocomplete="tel" />
				</section>

				<section class="block">
					<div class="block-head">
						<span class="num mono">02</span>
						<h2>Shipping</h2>
					</div>
					<Input label="Address" bind:value={address} name="address" placeholder="Street, building, unit" required autocomplete="street-address" />
					<div class="field-row">
						<Input label="City" bind:value={city} name="city" required autocomplete="address-level2" />
						<Input label="Postal code" bind:value={postal} name="postal" required autocomplete="postal-code" />
					</div>
					<label class="notes">
						<span class="mono muted">Delivery notes (optional)</span>
						<textarea bind:value={notes} rows="3" placeholder="Gate code, landmark, preferred timeâ€¦"></textarea>
					</label>
				</section>

				<section class="block">
					<div class="block-head">
						<span class="num mono">03</span>
						<h2>Payment</h2>
					</div>
					<div class="payments">
						<label class="pay" class:active={paymentMethod === 'card'}>
							<input type="radio" name="payment" value="card" bind:group={paymentMethod} />
							<span class="pay-title">Card</span>
							<span class="pay-sub">Visa / Mastercard / JCB</span>
						</label>
						<label class="pay" class:active={paymentMethod === 'transfer'}>
							<input type="radio" name="payment" value="transfer" bind:group={paymentMethod} />
							<span class="pay-title">Bank transfer</span>
							<span class="pay-sub">Manual confirmation</span>
						</label>
					</div>
					<p class="demo-note">
						Payment is verified by the payment service after stock is reserved. The order is
						completed only after that verification.
					</p>
				</section>

				<Button type="submit" size="lg" block loading={placing} disabled={placing}>
					{placing ? 'Placing orderâ€¦' : `Place order â€” ${formatPrice(total)}`}
				</Button>
			</div>

			<aside class="summary">
				<p class="mono muted">Your order</p>
				<div class="items">
					{#each lines as line (`${line.item.product_id}:${line.item.variant_id ?? ''}`)}
						<div class="item">
							<span class="qty mono">{line.item.quantity}Ã—</span>
							<span class="item-name">{line.product?.name ?? 'Unknown piece'}</span>
							<span class="item-price mono">
								{formatPrice(line.price * line.item.quantity)}
							</span>
						</div>
					{/each}
				</div>
				<div class="sum-row">
					<span>Subtotal</span>
					<span class="mono">{formatPrice(subtotal)}</span>
				</div>
				<div class="sum-row">
					<span>Shipping</span>
					<span class="mono">{shipping === 0 ? 'Free' : formatPrice(shipping)}</span>
				</div>
				<div class="sum-total">
					<span>Total</span>
					<span class="mono">{formatPrice(total)}</span>
				</div>
				<p class="fine">Taxes included. 14-day returns. Ships within 48 hours.</p>
			</aside>
		</form>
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
		font-size: clamp(52px, 9vw, 120px);
		margin-top: 12px;
	}

	.layout {
		display: grid;
		grid-template-columns: 1.35fr 0.75fr;
		gap: clamp(28px, 5vw, 70px);
		align-items: start;
	}

	.form {
		display: flex;
		flex-direction: column;
		gap: clamp(24px, 4vw, 40px);
	}

	.block {
		display: flex;
		flex-direction: column;
		gap: 14px;
		padding-bottom: 24px;
		border-bottom: 1px solid var(--line);
	}

	.block-head {
		display: flex;
		align-items: baseline;
		gap: 12px;
		margin-bottom: 4px;
	}

	.num {
		color: var(--muted);
	}

	h2 {
		font-size: clamp(22px, 3vw, 32px);
		font-weight: 600;
		letter-spacing: -0.02em;
	}

	.notes {
		display: flex;
		flex-direction: column;
		gap: 7px;
	}

	textarea {
		border: 1px solid var(--line);
		background: transparent;
		padding: 12px 14px;
		border-radius: var(--radius);
		outline: none;
		resize: vertical;
	}

	textarea:focus {
		border-color: var(--ink);
	}

	.payments {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: 10px;
	}

	.pay {
		display: flex;
		flex-direction: column;
		gap: 4px;
		padding: 16px;
		border: 1px solid var(--line);
		cursor: pointer;
		transition:
			border-color 0.2s ease,
			background 0.2s ease;
	}

	.pay.active {
		border-color: var(--ink);
		background: var(--paper-2);
	}

	.pay input {
		accent-color: var(--ink);
		margin-bottom: 6px;
	}

	.pay-title {
		font-size: 14px;
		font-weight: 600;
	}

	.pay-sub {
		font-size: 11px;
		color: var(--muted);
	}

	.demo-note {
		font-size: 11px;
		color: var(--muted);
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

	.items {
		display: flex;
		flex-direction: column;
		gap: 10px;
		padding-bottom: 14px;
		border-bottom: 1px solid var(--line);
	}

	.item {
		display: grid;
		grid-template-columns: 28px 1fr auto;
		gap: 8px;
		align-items: baseline;
		font-size: 13px;
	}

	.qty {
		color: var(--muted);
	}

	.item-name {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	.item-price {
		font-size: 11px;
		white-space: nowrap;
	}

	.sum-row {
		display: flex;
		justify-content: space-between;
		gap: 16px;
		font-size: 14px;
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
			order: -1;
		}

		.payments {
			grid-template-columns: 1fr;
		}
	}
</style>

