<script lang="ts">
	import { goto } from '$app/navigation';
	import { onMount } from 'svelte';
	import Badge from '#lib/components/Badge.svelte';
	import Button from '#lib/components/Button.svelte';
	import Loader from '#lib/components/Loader.svelte';
	import OrderStatus from '#lib/components/OrderStatus.svelte';
	import PageHero from '#lib/components/PageHero.svelte';
	import { auth } from '#lib/stores/auth.svelte.ts';
	import { toasts } from '#lib/stores/toast.svelte.ts';
	import {
		errorMessage,
		fetchCatalogProducts,
		fetchInventoryProducts,
		fetchNotifications,
		fetchOrders
	} from '#lib/services.ts';
	import { indexProducts, mergeProducts, resolveProduct } from '#lib/products.ts';
	import { formatDate, formatDateTime, formatPrice, shortId } from '#lib/format.ts';
	import type { CatalogProduct, InventoryProduct, Notification, Order } from '#lib/types.ts';

	interface Alert {
		tone: 'accent' | 'warn' | 'outline' | 'ok';
		label: string;
		detail: string;
		href: string;
	}

	let loading = $state(true);
	let error = $state('');
	let orders = $state<Order[]>([]);
	let catalog = $state<CatalogProduct[]>([]);
	let inventory = $state<InventoryProduct[]>([]);
	let notifications = $state<Notification[]>([]);

	const roleLabel = $derived(auth.user?.role === 'SUPER_ADMIN' ? 'Super admin' : 'Admin');
	const isSuper = $derived(auth.user?.role === 'SUPER_ADMIN');

	const shopProducts = $derived(mergeProducts(catalog, inventory));
	const productIndex = $derived(indexProducts(shopProducts));

	const completedOrders = $derived(orders.filter((order) => order.status === 'COMPLETED'));
	const activeOrders = $derived(
		orders.filter((order) => order.status === 'PENDING' || order.status === 'STOCK_RESERVED')
	);
	const refundRequests = $derived(orders.filter((order) => order.status === 'REFUND_REQUESTED'));
	const failedOrders = $derived(orders.filter((order) => order.status === 'FAILED'));
	const revenue = $derived(
		completedOrders.reduce((total, order) => total + order.total_amount, 0)
	);

	const totalStock = $derived(
		inventory.reduce((total, product) => total + product.stock_quantity, 0)
	);
	const lowStock = $derived(
		inventory.filter((product) => product.stock_quantity > 0 && product.stock_quantity <= 5)
	);
	const outOfStock = $derived(inventory.filter((product) => product.stock_quantity <= 0));
	const unsynced = $derived(
		catalog.filter(
			(product) =>
				!inventory.some(
					(item) =>
						item.catalog_product_id === product.id ||
						item.name.toLowerCase() === product.name.toLowerCase()
				)
		)
	);

	const recentOrders = $derived(
		[...orders]
			.sort((a, b) => new Date(b.created_at).getTime() - new Date(a.created_at).getTime())
			.slice(0, 6)
	);
	const recentNotifications = $derived(notifications.slice(0, 4));

	const alerts = $derived.by(() => {
		const list: Alert[] = [];

		if (outOfStock.length > 0) {
			list.push({
				tone: 'accent',
				label: `${outOfStock.length} ${outOfStock.length === 1 ? 'piece' : 'pieces'} out of stock`,
				detail: outOfStock.map((product) => product.name).join(', '),
				href: '/admin/manage?tab=inventory'
			});
		}

		if (lowStock.length > 0) {
			list.push({
				tone: 'warn',
				label: `${lowStock.length} low stock ${lowStock.length === 1 ? 'warning' : 'warnings'}`,
				detail: lowStock.map((product) => `${product.name} (${product.stock_quantity})`).join(', '),
				href: '/admin/manage?tab=inventory'
			});
		}

		if (unsynced.length > 0) {
			list.push({
				tone: 'outline',
				label: `${unsynced.length} catalog ${unsynced.length === 1 ? 'piece' : 'pieces'} not synced`,
				detail: unsynced.map((product) => product.name).join(', '),
				href: '/admin/manage?tab=catalog'
			});
		}

		if (failedOrders.length > 0) {
			list.push({
				tone: 'accent',
				label: `${failedOrders.length} failed ${failedOrders.length === 1 ? 'order' : 'orders'}`,
				detail: 'Inventory rejected the stock reservation. Review and retry.',
				href: '/orders'
			});
		}

		if (refundRequests.length > 0) {
			list.push({
				tone: 'warn',
				label: `${refundRequests.length} refund ${refundRequests.length === 1 ? 'request' : 'requests'}`,
				detail: 'Customer requested a refund. Review the order before refunding.',
				href: '/orders'
			});
		}

		if (activeOrders.length > 0) {
			list.push({
				tone: 'ok',
				label: `${activeOrders.length} ${activeOrders.length === 1 ? 'order' : 'orders'} in progress`,
				detail: 'Waiting for inventory or customer payment.',
				href: '/orders'
			});
		}

		return list;
	});

	function orderPiece(order: Order): string {
		const first = order.items[0];
		if (!first) return 'No items';
		return resolveProduct(productIndex, first.product_id)?.name ?? `Piece ${shortId(first.product_id, 6)}`;
	}

	onMount(async () => {
		await auth.init();
		if (!auth.user) {
			goto('/login?redirect=/admin');
			return;
		}
		if (!auth.isAdmin) {
			toasts.error('Admin access required.');
			goto('/');
			return;
		}

		try {
			const [catalogList, inventoryList, orderList, notificationList] = await Promise.all([
				fetchCatalogProducts(),
				fetchInventoryProducts(),
				fetchOrders(),
				fetchNotifications().catch(() => [] as Notification[])
			]);
			catalog = catalogList;
			inventory = inventoryList;
			orders = orderList;
			notifications = notificationList;
		} catch (err) {
			error = errorMessage(err);
		} finally {
			loading = false;
		}
	});
</script>

<svelte:head>
	<title>Dashboard â€” FORM</title>
</svelte:head>

<PageHero
	eyebrow="Admin / Dashboard"
	title="Command center"
	description={isSuper
		? 'Full oversight of catalog, inventory, orders, and events. Super admin access.'
		: 'Run the drop: catalog, inventory, orders, and events in one place.'}
	meta={roleLabel}
>
	<Button href="/admin/manage">Manage store</Button>
	<Button href="/orders" variant="outline">Review orders</Button>
	<Button href="/notifications" variant="ghost">Event feed</Button>
</PageHero>

<section class="page container">
	{#if loading}
		<Loader label="Loading dashboard" rows={6} />
	{:else if error}
		<div class="notice" data-tone="error">{error}</div>
	{:else}
		<div class="kpis">
			<article class="kpi">
				<span class="mono muted">Completed revenue</span>
				<strong>{formatPrice(revenue)}</strong>
				<span>{completedOrders.length} completed {completedOrders.length === 1 ? 'order' : 'orders'}</span>
			</article>
			<article class="kpi">
				<span class="mono muted">Orders</span>
				<strong>{orders.length}</strong>
				<span>{activeOrders.length} active Â· {failedOrders.length} failed</span>
			</article>
			<article class="kpi">
				<span class="mono muted">Catalog</span>
				<strong>{catalog.length}</strong>
				<span>{unsynced.length} not synced</span>
			</article>
			<article class="kpi">
				<span class="mono muted">Stock on hand</span>
				<strong>{totalStock}</strong>
				<span>{lowStock.length} low Â· {outOfStock.length} out</span>
			</article>
		</div>

		<div class="main-grid">
			<section class="panel">
				<div class="panel-head">
					<div>
						<p class="mono muted">Latest activity</p>
						<h2>Recent orders</h2>
					</div>
					<a class="text-link mono" href="/orders">All orders â†—</a>
				</div>

				{#if recentOrders.length === 0}
					<p class="empty-note">No orders yet. The first order will appear here.</p>
				{:else}
					<div class="table-wrap">
						<table class="table">
							<thead>
								<tr>
									<th>Order</th>
									<th>Piece</th>
									<th>Customer</th>
									<th>Status</th>
									<th class="right">Total</th>
									<th></th>
								</tr>
							</thead>
							<tbody>
								{#each recentOrders as order (order.id)}
									<tr>
										<td class="mono">#{shortId(order.id, 7)}</td>
										<td>
											<span class="piece">{orderPiece(order)}</span>
											<span class="mono muted">{order.items.length} lines</span>
										</td>
										<td class="mono muted">{shortId(order.customer_id, 7)}</td>
										<td><OrderStatus status={order.status} /></td>
										<td class="right mono">{formatPrice(order.total_amount)}</td>
										<td class="right">
											<a class="text-link mono" href={`/orders/${order.id}`}>View</a>
										</td>
									</tr>
								{/each}
							</tbody>
						</table>
					</div>
				{/if}
			</section>

			<aside class="side">
				<section class="panel">
					<div class="panel-head">
						<div>
							<p class="mono muted">Needs attention</p>
							<h2>Alerts</h2>
						</div>
						<span class="mono muted">{alerts.length}</span>
					</div>

					{#if alerts.length === 0}
						<div class="clear">
							<Badge tone="ok">All clear</Badge>
							<p>No stock, sync, or order issues right now.</p>
						</div>
					{:else}
						<ul class="alerts">
							{#each alerts as alert (alert.label)}
								<li>
									<a href={alert.href}>
										<Badge tone={alert.tone}>{alert.tone === 'ok' ? 'Live' : 'Action'}</Badge>
										<span class="alert-copy">
											<strong>{alert.label}</strong>
											<span class="mono muted">{alert.detail}</span>
										</span>
										<span class="arrow">â†—</span>
									</a>
								</li>
							{/each}
						</ul>
					{/if}
				</section>

				<section class="panel access">
					<div class="panel-head">
						<div>
							<p class="mono muted">Access</p>
							<h2>{roleLabel}</h2>
						</div>
						<Badge tone={isSuper ? 'dark' : 'outline'}>{auth.user?.role}</Badge>
					</div>
					<p class="mono muted email">{auth.user?.email}</p>
					<p class="access-copy">
						{isSuper
							? 'Super admin has full operational access. Role changes are applied at the user database layer.'
							: 'Admin can manage catalog, inventory, orders, payments, and notifications.'}
					</p>
					<Button href="/admin/manage" variant="outline" block>Open control room</Button>
				</section>
			</aside>
		</div>

		<div class="modules">
			<a class="module" href="/admin/manage?tab=catalog">
				<span class="mono muted">01 / Catalog</span>
				<strong>{catalog.length}</strong>
				<span>Create pieces, variants, and sync to inventory.</span>
			</a>
			<a class="module" href="/admin/manage?tab=inventory">
				<span class="mono muted">02 / Inventory</span>
				<strong>{totalStock}</strong>
				<span>Adjust stock, add variants, watch low counts.</span>
			</a>
			<a class="module" href="/orders">
				<span class="mono muted">03 / Orders</span>
				<strong>{orders.length}</strong>
				<span>Review every customer order and status.</span>
			</a>
			<a class="module" href="/notifications">
				<span class="mono muted">04 / Events</span>
				<strong>{notifications.length}</strong>
				<span>Order events written by the notification service.</span>
			</a>
		</div>

		<section class="panel activity">
			<div class="panel-head">
				<div>
					<p class="mono muted">System events</p>
					<h2>Recent notifications</h2>
				</div>
				<a class="text-link mono" href="/notifications">Open feed â†—</a>
			</div>

			{#if recentNotifications.length === 0}
				<p class="empty-note">No events yet. Process an order to generate notifications.</p>
			{:else}
				<div class="events">
					{#each recentNotifications as notification (notification.id)}
						<a class="event" href={`/orders/${notification.order_id}`}>
							<Badge tone="outline">{notification.event_type.replaceAll('_', ' ')}</Badge>
							<span class="event-message">{notification.message}</span>
							<span class="mono muted">{formatDateTime(notification.created_at)}</span>
						</a>
					{/each}
				</div>
			{/if}
		</section>

		<p class="stamp mono muted">Last loaded {formatDate(new Date())} Â· {roleLabel} session</p>
	{/if}
</section>

<style>
	.kpis {
		display: grid;
		grid-template-columns: repeat(4, 1fr);
		border-top: 1px solid var(--line);
		border-bottom: 1px solid var(--line);
	}

	.kpi {
		display: flex;
		flex-direction: column;
		gap: 4px;
		padding: 18px;
		border-right: 1px solid var(--line);
	}

	.kpi:last-child {
		border-right: 0;
	}

	.kpi strong {
		font-family: var(--font-display);
		font-size: clamp(26px, 3vw, 38px);
		line-height: 1;
		letter-spacing: -0.02em;
	}

	.kpi > span:last-child {
		font-size: 11px;
		color: var(--muted);
	}

	.main-grid {
		display: grid;
		grid-template-columns: 1.45fr 0.8fr;
		gap: clamp(18px, 3vw, 32px);
		align-items: start;
		margin-top: 24px;
	}

	.side {
		display: flex;
		flex-direction: column;
		gap: 14px;
	}

	.panel {
		border: 1px solid var(--line);
		background: var(--paper-2);
	}

	.panel-head {
		display: flex;
		align-items: flex-start;
		justify-content: space-between;
		gap: 14px;
		padding: 16px 18px;
		border-bottom: 1px solid var(--line);
	}

	.panel-head h2 {
		font-size: 20px;
		font-weight: 600;
		letter-spacing: -0.02em;
		margin-top: 2px;
	}

	.text-link {
		font-size: 9px;
		white-space: nowrap;
		text-decoration: underline;
		text-underline-offset: 3px;
	}

	.text-link:hover {
		color: var(--accent);
	}

	.table-wrap {
		overflow-x: auto;
	}

	.table {
		min-width: 680px;
	}

	.table th,
	.table td {
		padding-inline: 18px;
	}

	.table th {
		padding-top: 10px;
	}

	.piece {
		display: block;
		font-size: 13px;
		font-weight: 500;
		margin-bottom: 2px;
	}

	td .mono.muted {
		font-size: 9px;
	}

	.right {
		text-align: right;
	}

	.clear {
		display: flex;
		flex-direction: column;
		align-items: flex-start;
		gap: 8px;
		padding: 18px;
	}

	.clear p {
		font-size: 12px;
		color: var(--muted);
	}

	.alerts {
		display: flex;
		flex-direction: column;
		list-style: none;
	}

	.alerts li {
		border-bottom: 1px solid var(--line);
	}

	.alerts li:last-child {
		border-bottom: 0;
	}

	.alerts a {
		display: grid;
		grid-template-columns: auto 1fr auto;
		gap: 10px;
		align-items: start;
		padding: 13px 16px;
	}

	.alerts a:hover {
		background: var(--paper-3);
	}

	.alert-copy {
		display: flex;
		flex-direction: column;
		gap: 3px;
		min-width: 0;
	}

	.alert-copy strong {
		font-size: 12px;
		font-weight: 600;
	}

	.alert-copy .mono {
		font-size: 9px;
		line-height: 1.4;
	}

	.arrow {
		font-size: 12px;
		color: var(--muted);
	}

	.access {
		display: flex;
		flex-direction: column;
		gap: 12px;
		padding-bottom: 16px;
	}

	.access .panel-head {
		border-bottom: 0;
		padding-bottom: 0;
	}

	.email,
	.access-copy {
		padding-inline: 18px;
	}

	.email {
		font-size: 9px;
		word-break: break-all;
	}

	.access-copy {
		font-size: 12px;
		color: var(--muted);
		line-height: 1.5;
	}

	.access :global(.btn) {
		width: calc(100% - 36px);
		margin-inline: 18px;
	}

	.modules {
		display: grid;
		grid-template-columns: repeat(4, 1fr);
		gap: 0;
		margin-top: 24px;
		border: 1px solid var(--line);
	}

	.module {
		display: flex;
		flex-direction: column;
		gap: 6px;
		padding: 18px;
		border-right: 1px solid var(--line);
		background: var(--paper);
		transition: background 0.2s ease;
	}

	.module:last-child {
		border-right: 0;
	}

	.module:hover {
		background: var(--paper-3);
	}

	.module strong {
		font-family: var(--font-display);
		font-size: 34px;
		line-height: 1;
	}

	.module > span:last-child {
		font-size: 11px;
		color: var(--muted);
		line-height: 1.4;
	}

	.activity {
		margin-top: 24px;
	}

	.events {
		display: flex;
		flex-direction: column;
	}

	.event {
		display: grid;
		grid-template-columns: 150px 1fr auto;
		gap: 14px;
		align-items: center;
		padding: 12px 18px;
		border-bottom: 1px solid var(--line);
	}

	.event:last-child {
		border-bottom: 0;
	}

	.event:hover {
		background: var(--paper-3);
	}

	.event-message {
		font-size: 13px;
	}

	.event .mono.muted {
		font-size: 9px;
		white-space: nowrap;
	}

	.empty-note {
		padding: 20px 18px;
		font-size: 13px;
		color: var(--muted);
	}

	.stamp {
		margin-top: 18px;
		font-size: 9px;
		text-align: right;
	}

	@media (max-width: 1000px) {
		.main-grid {
			grid-template-columns: 1fr;
		}

		.modules {
			grid-template-columns: repeat(2, 1fr);
		}

		.module:nth-child(2) {
			border-right: 0;
		}

		.module:nth-child(-n + 2) {
			border-bottom: 1px solid var(--line);
		}
	}

	@media (max-width: 700px) {
		.kpis {
			grid-template-columns: repeat(2, 1fr);
		}

		.kpi:nth-child(2) {
			border-right: 0;
		}

		.kpi:nth-child(-n + 2) {
			border-bottom: 1px solid var(--line);
		}

		.event {
			grid-template-columns: 1fr;
			gap: 6px;
		}
	}

	@media (max-width: 520px) {
		.modules {
			grid-template-columns: 1fr;
		}

		.module {
			border-right: 0;
			border-bottom: 1px solid var(--line);
		}

		.module:last-child {
			border-bottom: 0;
		}
	}
</style>

