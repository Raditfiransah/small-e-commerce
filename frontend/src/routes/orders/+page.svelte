<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { onMount } from 'svelte';
	import Button from '#lib/components/Button.svelte';
	import EmptyState from '#lib/components/EmptyState.svelte';
	import Loader from '#lib/components/Loader.svelte';
	import OrderStatus from '#lib/components/OrderStatus.svelte';
	import PageHero from '#lib/components/PageHero.svelte';
	import { auth } from '#lib/stores/auth.svelte.ts';
	import { errorMessage, fetchOrders, fetchShopProducts } from '#lib/services.ts';
	import { indexProducts, resolveProduct, type ShopProduct } from '#lib/products.ts';
	import { formatDate, formatPrice, shortId } from '#lib/format.ts';
	import type { Order } from '#lib/types.ts';

	let orders = $state<Order[]>([]);
	let products = $state<ShopProduct[]>([]);
	let loading = $state(true);
	let error = $state('');

	const index = $derived(indexProducts(products));

	function firstItemName(order: Order): string {
		const first = order.items[0];
		if (!first) return 'No items';
		const product = resolveProduct(index, first.product_id);
		return product?.name ?? `Piece ${shortId(first.product_id, 6)}`;
	}

	onMount(async () => {
		await auth.init();
		if (!auth.user) {
			goto(`/login?redirect=${encodeURIComponent(page.url.pathname)}`);
			return;
		}
		try {
			const [orderList, productList] = await Promise.all([
				fetchOrders(),
				fetchShopProducts().catch(() => [] as ShopProduct[])
			]);
			orders = orderList;
			products = productList;
		} catch (err) {
			error = errorMessage(err);
		} finally {
			loading = false;
		}
	});
</script>

<svelte:head>
	<title>Orders — FORM</title>
</svelte:head>

<PageHero
	eyebrow={auth.isAdmin ? 'All customers' : 'Your history'}
	title="Orders"
	description={auth.isAdmin
		? 'Every order across the store. Status updates arrive from the inventory and payment services.'
		: 'Track what you ordered, what is processing, and what has landed.'}
	meta={`${orders.length} total`}
/>

<section class="page container">
	{#if loading}
		<Loader label="Loading orders" rows={5} />
	{:else if error}
		<div class="notice" data-tone="error">{error}</div>
	{:else if orders.length === 0}
		<EmptyState
			eyebrow="No orders"
			title="Nothing ordered yet"
			message="Your order history is empty. The current drop is waiting."
			actionLabel="Shop all"
			href="/shop"
		/>
	{:else}
		<div class="table-wrap">
			<table class="table">
				<thead>
					<tr>
						<th>Order</th>
						<th>Piece</th>
						{#if auth.isAdmin}<th>Customer</th>{/if}
						<th>Date</th>
						<th>Status</th>
						<th class="right">Total</th>
						<th></th>
					</tr>
				</thead>
				<tbody>
					{#each orders as order (order.id)}
						<tr>
							<td>
								<a class="order-id mono" href={`/orders/${order.id}`}>
									#{shortId(order.id, 8)}
								</a>
							</td>
							<td>
								<span class="piece">{firstItemName(order)}</span>
								<span class="mono muted">
									{order.items.length} {order.items.length === 1 ? 'line' : 'lines'}
								</span>
							</td>
							{#if auth.isAdmin}
								<td class="mono muted">{shortId(order.customer_id, 8)}</td>
							{/if}
							<td class="mono muted">{formatDate(order.created_at)}</td>
							<td><OrderStatus status={order.status} /></td>
							<td class="right mono">{formatPrice(order.total_amount)}</td>
							<td class="right">
								<a class="view mono" href={`/orders/${order.id}`}>View ↗</a>
							</td>
						</tr>
					{/each}
				</tbody>
			</table>
		</div>

		<div class="foot">
			<Button href="/shop" variant="ghost">← Continue shopping</Button>
		</div>
	{/if}
</section>

<style>
	.table-wrap {
		overflow-x: auto;
		border-top: 1px solid var(--line);
	}

	.table {
		min-width: 760px;
	}

	.right {
		text-align: right;
	}

	.order-id {
		font-size: 11px;
		text-decoration: underline;
		text-underline-offset: 3px;
	}

	.piece {
		display: block;
		font-size: 14px;
		font-weight: 500;
		margin-bottom: 2px;
	}

	td .mono.muted {
		font-size: 10px;
	}

	.view {
		font-size: 10px;
		white-space: nowrap;
	}

	.view:hover {
		text-decoration: underline;
		text-underline-offset: 3px;
	}

	.foot {
		padding-top: 20px;
	}

	@media (max-width: 720px) {
		.table {
			min-width: 640px;
		}
	}
</style>
