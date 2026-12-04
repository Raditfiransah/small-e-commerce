<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { onMount } from 'svelte';
	import Badge from '#lib/components/Badge.svelte';
	import Button from '#lib/components/Button.svelte';
	import EmptyState from '#lib/components/EmptyState.svelte';
	import Loader from '#lib/components/Loader.svelte';
	import OrderStatus from '#lib/components/OrderStatus.svelte';
	import PageHero from '#lib/components/PageHero.svelte';
	import { auth } from '#lib/stores/auth.svelte.ts';
	import { toasts } from '#lib/stores/toast.svelte.ts';
	import {
		cancelOrder,
		createPayment,
		errorMessage,
		fetchOrder,
		fetchOrderStatus,
		fetchPaymentByOrder,
		fetchShopProducts,
		markReturnReceived,
		refundPayment,
		requestRefund as submitRefundRequest
	} from '#lib/services.ts';
	import { indexProducts, resolveProduct, type ShopProduct } from '#lib/products.ts';
	import { formatDateTime, formatPrice, shortId } from '#lib/format.ts';
	import type { Order, Payment } from '#lib/types.ts';

	const id = $derived(page.params.id ?? '');
	const placed = $derived(page.url.searchParams.get('placed') === '1');

	let order = $state<Order | null>(null);
	let products = $state<ShopProduct[]>([]);
	let payment = $state<Payment | null>(null);
	let loading = $state(true);
	let error = $state('');
	let paying = $state(false);
	let refunding = $state(false);
	let requestingRefund = $state(false);
	let cancelling = $state(false);
	let receivingReturn = $state(false);

	const index = $derived(indexProducts(products));

	const steps = ['PENDING', 'STOCK_RESERVED', 'COMPLETED'] as const;
	const closedStatus = $derived(
		order?.status === 'FAILED' ||
			order?.status === 'CANCELLED' ||
			order?.status === 'EXPIRED'
	);
	const currentStep = $derived.by(() => {
		if (!order) return 0;
		if (order.status === 'COMPLETED' || order.status === 'REFUND_REQUESTED' || order.status === 'REFUNDED') return 2;
		if (order.status === 'STOCK_RESERVED' || order.status === 'FAILED') return 1;
		return 0;
	});

	const canPay = $derived(
		Boolean(
			order &&
				auth.user &&
				!auth.isAdmin &&
				order.customer_id === auth.user.id &&
				order.status === 'STOCK_RESERVED'
		)
	);
	const canRequestRefund = $derived(
		Boolean(
			order &&
				auth.user &&
				!auth.isAdmin &&
				order.customer_id === auth.user.id &&
				order.status === 'COMPLETED'
		)
	);
	const canRefund = $derived(
		Boolean(auth.isAdmin && order?.status === 'REFUND_REQUESTED' && payment?.status === 'PAID')
	);
	const canCancel = $derived(
		Boolean(
			order &&
				auth.user &&
				(order.customer_id === auth.user.id || auth.isAdmin) &&
				(order.status === 'PENDING' || order.status === 'STOCK_RESERVED')
		)
	);
	const canReceiveReturn = $derived(
		Boolean(
			auth.isAdmin &&
				order?.status === 'REFUNDED' &&
				!order.restock_on_refund &&
				!order.return_received_at
		)
	);

	function productName(productId: string): string {
		return resolveProduct(index, productId)?.name ?? `Piece ${shortId(productId, 6)}`;
	}

	async function payNow() {
		if (!order || paying) return;
		paying = true;
		try {
			payment = await createPayment(order.id, order.total_amount, order.currency);
			toasts.success('Payment verified. The order is now complete.');
		} catch (err) {
			toasts.error(errorMessage(err));
		} finally {
			paying = false;
		}
	}

	async function refund() {
		if (!payment || refunding) return;
		if (!window.confirm('Refund this payment?')) return;
		const restock = window.confirm(
			'Return the goods to stock now?\nOK = yes (restock immediately)\nCancel = no (restock after the return arrives)'
		);
		refunding = true;
		try {
			payment = await refundPayment(payment.id, restock);
			order = await fetchOrder(order?.id ?? id).catch(() => order);
			toasts.info(restock ? 'Payment refunded and stock returned.' : 'Payment refunded.');
		} catch (err) {
			toasts.error(errorMessage(err));
		} finally {
			refunding = false;
		}
	}

	async function cancel() {
		if (!order || cancelling) return;
		if (!window.confirm('Cancel this order and release the reserved stock?')) return;
		cancelling = true;
		try {
			order = await cancelOrder(order.id);
			toasts.info('Order cancelled and stock released.');
		} catch (err) {
			toasts.error(errorMessage(err));
		} finally {
			cancelling = false;
		}
	}

	async function receiveReturn() {
		if (!order || receivingReturn) return;
		receivingReturn = true;
		try {
			order = await markReturnReceived(order.id);
			toasts.info('Returned goods received. Stock released.');
		} catch (err) {
			toasts.error(errorMessage(err));
		} finally {
			receivingReturn = false;
		}
	}

	async function requestRefund() {
		if (!order || requestingRefund) return;
		const reason = window.prompt('Why do you need a refund?')?.trim() ?? '';
		if (!reason) return;
		requestingRefund = true;
		try {
			order = await submitRefundRequest(order.id, reason);
			toasts.info('Refund request sent to the admin.');
		} catch (err) {
			toasts.error(errorMessage(err));
		} finally {
			requestingRefund = false;
		}
	}

	$effect(() => {
		const current = order;
		if (!current) return;
		if (current.status !== 'PENDING' && current.status !== 'STOCK_RESERVED') return;

		const timer = setInterval(async () => {
			try {
				const status = await fetchOrderStatus(current.id);
				if (order) order.status = status;
				if (
					status === 'COMPLETED' ||
					status === 'REFUND_REQUESTED' ||
					status === 'REFUNDED' ||
					status === 'FAILED' ||
					status === 'CANCELLED' ||
					status === 'EXPIRED'
				) {
					payment = await fetchPaymentByOrder(current.id).catch(() => payment);
				}
			} catch {
				// keep the last known status on transient polling errors
			}
		}, 3000);

		return () => clearInterval(timer);
	});

	onMount(async () => {
		await auth.init();
		if (!auth.user) {
			goto(`/login?redirect=${encodeURIComponent(page.url.pathname)}`);
			return;
		}
		try {
			const [loadedOrder, loadedProducts] = await Promise.all([
				fetchOrder(id),
				fetchShopProducts().catch(() => [] as ShopProduct[])
			]);
			order = loadedOrder;
			products = loadedProducts;
			payment = await fetchPaymentByOrder(loadedOrder.id).catch(() => null);
			if (placed) toasts.success('Order placed. Reserving stock now.');
		} catch (err) {
			error = errorMessage(err);
		} finally {
			loading = false;
		}
	});
</script>

<svelte:head>
	<title>{order ? `Order #${shortId(order.id)} — FORM` : 'Order — FORM'}</title>
</svelte:head>

{#if loading}
	<section class="page container"><Loader label="Loading order" rows={5} /></section>
{:else if !auth.isAuthenticated}
	<section class="page container">
		<EmptyState
			eyebrow="Members only"
			title="Sign in to view this order"
			message="Order details are only visible to the account that placed them."
			actionLabel="Log in"
			href={`/login?redirect=${encodeURIComponent(`/orders/${id}`)}`}
		/>
	</section>
{:else if error || !order}
	<section class="page container">
		<EmptyState
			eyebrow="Not found"
			title="Order unavailable"
			message={error || 'This order does not exist or you do not have access to it.'}
			actionLabel="Back to orders"
			href="/orders"
		/>
	</section>
{:else}
	<PageHero
		eyebrow="Order detail"
		title={`#${shortId(order.id, 10)}`}
		description={`Placed ${formatDateTime(order.created_at)}. Last update ${formatDateTime(order.updated_at)}.`}
		meta={order.status}
	>
		<OrderStatus status={order.status} />
		<Button href="/orders" variant="ghost">← All orders</Button>
	</PageHero>

	<section class="page container">
		{#if placed}
			<div class="notice" data-tone="success">
				Order placed. The inventory service is reserving stock now. This page refreshes itself
				until the order is complete or fails.
			</div>
		{/if}

		{#if order.status === 'STOCK_RESERVED'}
			<div class="notice" data-tone="muted">
				Stock is reserved. Payment is now available for the customer who placed this order.
			</div>
		{/if}

		{#if order.status === 'FAILED'}
			<div class="notice" data-tone="error">
				This order failed. Stock may have run out before the reservation completed. Try a
				smaller quantity or a different piece.
			</div>
		{:else if order.status === 'CANCELLED'}
			<div class="notice" data-tone="muted">
				This order was cancelled and any reserved stock was released.
			</div>
		{:else if order.status === 'EXPIRED'}
			<div class="notice" data-tone="muted">
				This order expired before payment and its reserved stock was released.
			</div>
		{/if}

		<div class="layout">
			<div class="main">
				<section class="block">
					<div class="block-head">
						<h2>Status</h2>
						<OrderStatus status={order.status} />
					</div>
					<div class="timeline" data-failed={closedStatus}>
						{#each steps as step, i (step)}
							<div class="step" class:done={i <= currentStep} class:current={i === currentStep}>
								<span class="dot"></span>
								<div>
									<span class="step-name mono">{step}</span>
									<span class="step-desc">
										{step === 'PENDING'
											? 'Order received'
											: step === 'STOCK_RESERVED'
												? 'Stock reserved, awaiting payment'
												: 'Payment verified, order complete'}
									</span>
								</div>
							</div>
						{/each}
					</div>
					{#if order.status === 'FAILED'}
						<p class="failed-note">Reservation rejected by inventory. Order closed as FAILED.</p>
					{:else if order.status === 'CANCELLED'}
						<p class="failed-note">Order cancelled. Reserved stock was released.</p>
					{:else if order.status === 'EXPIRED'}
						<p class="failed-note">Order expired before payment. Reserved stock was released.</p>
					{/if}
				</section>

				<section class="block">
					<div class="block-head">
						<h2>Items</h2>
						<span class="mono muted">{order.items.length} {order.items.length === 1 ? 'line' : 'lines'}</span>
					</div>
					<div class="table-wrap">
						<table class="table">
							<thead>
								<tr>
									<th>Piece</th>
									<th>Unit price</th>
									<th>Qty</th>
									<th class="right">Subtotal</th>
								</tr>
							</thead>
							<tbody>
								{#each order.items as item, i (i)}
									<tr>
										<td>
											<a class="piece-link" href={`/shop/${item.product_id}`}>
												{productName(item.product_id)}
											</a>
											{#if item.variant_id}
												<span class="mono muted">Variant {shortId(item.variant_id, 6)}</span>
											{/if}
										</td>
										<td class="mono">{formatPrice(item.unit_price)}</td>
										<td class="mono">{item.quantity}</td>
										<td class="right mono">{formatPrice(item.unit_price * item.quantity)}</td>
									</tr>
								{/each}
							</tbody>
						</table>
					</div>
					<div class="total-row">
						<span>Total</span>
						<span class="mono">{formatPrice(order.total_amount)}</span>
					</div>
				</section>
			</div>

			<aside class="side">
				<div class="card">
					<p class="mono muted">Payment</p>
					{#if payment}
						<div class="pay-status">
							<Badge tone={payment.status === 'PAID' ? 'ok' : 'muted'}>{payment.status}</Badge>
							<span class="mono">{formatPrice(payment.amount)} {payment.currency}</span>
						</div>
						<p class="fine">
							Payment {shortId(payment.id, 8)} · {formatDateTime(payment.created_at)}
						</p>
						{#if auth.isAdmin}
							{#if canRefund}
								<Button
									variant="outline"
									loading={refunding}
									disabled={refunding}
									onclick={refund}
								>
									Refund payment
								</Button>
							{:else if payment.status === 'PAID'}
								<p class="fine">Refunds are available only after the customer requests one.</p>
							{/if}
						{:else if canRequestRefund}
							<Button
								variant="outline"
								loading={requestingRefund}
								disabled={requestingRefund}
								onclick={requestRefund}
							>
								Request refund
							</Button>
						{:else if order.status === 'REFUND_REQUESTED'}
							<p class="fine">Refund requested. Waiting for admin approval.</p>
						{/if}
					{:else if canPay}
						<p class="fine">Stock is reserved. Pay to complete the order.</p>
						<Button variant="solid" block loading={paying} disabled={paying} onclick={payNow}>
							Pay {formatPrice(order.total_amount)}
						</Button>
					{:else if order.status === 'PENDING'}
						<p class="fine">Waiting for stock reservation before payment.</p>
					{:else if order.status === 'FAILED'}
						<p class="fine">Order failed before payment.</p>
					{:else}
						<p class="fine">No payment recorded for this order yet.</p>
					{/if}
					{#if canCancel}
						<Button
							variant="ghost"
							block
							loading={cancelling}
							disabled={cancelling}
							onclick={cancel}
						>
							Cancel order
						</Button>
					{/if}
					{#if canReceiveReturn}
						<Button
							variant="outline"
							block
							loading={receivingReturn}
							disabled={receivingReturn}
							onclick={receiveReturn}
						>
							Mark return received
						</Button>
					{/if}
					{#if order.status === 'REFUNDED'}
						<p class="fine">
							{order.restock_on_refund || order.return_received_at
								? 'Goods returned to stock.'
								: 'Refunded. Stock returns once the goods arrive.'}
						</p>
					{/if}
					{#if order.refund_reason}
						<p class="fine">Refund reason: {order.refund_reason}</p>
					{/if}
				</div>

				<div class="card">
					<p class="mono muted">Details</p>
					<div class="rows">
						<div><span class="mono muted">Order ID</span><span class="mono">{shortId(order.id, 12)}</span></div>
						<div><span class="mono muted">Customer</span><span class="mono">{shortId(order.customer_id, 12)}</span></div>
						<div><span class="mono muted">Created</span><span>{formatDateTime(order.created_at)}</span></div>
						<div><span class="mono muted">Expires</span><span>{formatDateTime(order.expires_at)}</span></div>
						<div><span class="mono muted">Updated</span><span>{formatDateTime(order.updated_at)}</span></div>
					</div>
				</div>

				<div class="card">
					<p class="mono muted">Need help?</p>
					<p class="fine">
						Questions about this order? Write to hello@form.store with the order ID above.
					</p>
					<Button href="/shop" variant="outline" block>Shop again</Button>
				</div>
			</aside>
		</div>
	</section>
{/if}

<style>
	.layout {
		display: grid;
		grid-template-columns: 1.4fr 0.8fr;
		gap: clamp(24px, 4vw, 56px);
		align-items: start;
		margin-top: 22px;
	}

	.main {
		display: flex;
		flex-direction: column;
		gap: clamp(24px, 4vw, 40px);
	}

	.block {
		display: flex;
		flex-direction: column;
		gap: 16px;
		padding-bottom: 24px;
		border-bottom: 1px solid var(--line);
	}

	.block-head {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 16px;
	}

	h2 {
		font-size: clamp(22px, 3vw, 32px);
		font-weight: 600;
		letter-spacing: -0.02em;
	}

	.timeline {
		display: flex;
		flex-direction: column;
		gap: 0;
	}

	.step {
		display: flex;
		gap: 14px;
		padding-block: 12px;
		opacity: 0.45;
	}

	.step.done,
	.step.current {
		opacity: 1;
	}

	.step .dot {
		width: 12px;
		height: 12px;
		margin-top: 4px;
		border: 1px solid var(--ink);
		border-radius: 50%;
		flex-shrink: 0;
	}

	.step.done .dot {
		background: var(--ink);
	}

	.step.current .dot {
		background: var(--acid);
		border-color: var(--ink);
	}

	.timeline[data-failed='true'] .step.current .dot {
		background: var(--accent);
	}

	.step-name {
		display: block;
		font-size: 10px;
	}

	.step-desc {
		font-size: 12px;
		color: var(--muted);
	}

	.failed-note {
		font-size: 12px;
		color: var(--accent);
	}

	.table-wrap {
		overflow-x: auto;
	}

	.piece-link {
		font-weight: 500;
	}

	.piece-link:hover {
		text-decoration: underline;
		text-underline-offset: 3px;
	}

	td .mono.muted {
		display: block;
		font-size: 10px;
		margin-top: 2px;
	}

	.right {
		text-align: right;
	}

	.total-row {
		display: flex;
		justify-content: space-between;
		gap: 16px;
		padding-top: 14px;
		font-size: 17px;
		font-weight: 600;
	}

	.side {
		display: flex;
		flex-direction: column;
		gap: 12px;
	}

	.card {
		display: flex;
		flex-direction: column;
		gap: 12px;
		padding: 20px;
		border: 1px solid var(--line);
		background: var(--paper-2);
	}

	.pay-status {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 12px;
	}

	.rows {
		display: flex;
		flex-direction: column;
	}

	.rows > div {
		display: flex;
		justify-content: space-between;
		gap: 16px;
		padding-block: 9px;
		border-bottom: 1px solid var(--line);
		font-size: 12px;
	}

	.rows > div:last-child {
		border-bottom: 0;
	}

	.fine {
		font-size: 11px;
		color: var(--muted);
	}

	.notice {
		margin-bottom: 12px;
	}

	@media (max-width: 900px) {
		.layout {
			grid-template-columns: 1fr;
		}

		.side {
			order: -1;
		}
	}
</style>
