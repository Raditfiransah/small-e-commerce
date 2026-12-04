<script lang="ts">
	import { goto } from '$app/navigation';
	import { onMount } from 'svelte';
	import Badge from '#lib/components/Badge.svelte';
	import EmptyState from '#lib/components/EmptyState.svelte';
	import Loader from '#lib/components/Loader.svelte';
	import PageHero from '#lib/components/PageHero.svelte';
	import { auth } from '#lib/stores/auth.svelte.ts';
	import { toasts } from '#lib/stores/toast.svelte.ts';
	import { errorMessage, fetchNotifications } from '#lib/services.ts';
	import { formatDateTime, shortId } from '#lib/format.ts';
	import type { Notification } from '#lib/types.ts';

	let notifications = $state<Notification[]>([]);
	let loading = $state(true);
	let error = $state('');

	onMount(async () => {
		await auth.init();
		if (!auth.user) {
			goto('/login?redirect=/notifications');
			return;
		}
		if (!auth.isAdmin) {
			toasts.error('Notifications are restricted to admins.');
			goto('/');
			return;
		}
		try {
			notifications = await fetchNotifications();
		} catch (err) {
			error = errorMessage(err);
		} finally {
			loading = false;
		}
	});
</script>

<svelte:head>
	<title>Notifications — FORM</title>
</svelte:head>

<PageHero
	eyebrow="Admin / Event feed"
	title="Notifications"
	description="Order status events written by the notification service from the RabbitMQ bus."
	meta={`${notifications.length} events`}
/>

<section class="page container">
	{#if loading}
		<Loader label="Loading notifications" rows={5} />
	{:else if error}
		<div class="notice" data-tone="error">{error}</div>
	{:else if notifications.length === 0}
		<EmptyState
			eyebrow="Quiet"
			title="No notifications yet"
			message="Create and process an order. When the status changes, the notification service writes an event here."
			actionLabel="View orders"
			href="/orders"
		/>
	{:else}
		<div class="feed">
			{#each notifications as notification, index (notification.id)}
				<article class="event">
					<div class="index mono">{String(index + 1).padStart(2, '0')}</div>
					<div class="body">
						<div class="top">
							<Badge tone="outline">{notification.event_type.replaceAll('_', ' ')}</Badge>
							<span class="mono muted">{formatDateTime(notification.created_at)}</span>
						</div>
						<p class="message">{notification.message}</p>
						<a class="order mono" href={`/orders/${notification.order_id}`}>
							Order #{shortId(notification.order_id, 10)} ↗
						</a>
					</div>
				</article>
			{/each}
		</div>
	{/if}
</section>

<style>
	.feed {
		display: flex;
		flex-direction: column;
		border-top: 1px solid var(--line);
	}

	.event {
		display: grid;
		grid-template-columns: 56px 1fr;
		gap: 16px;
		padding-block: 20px;
		border-bottom: 1px solid var(--line);
	}

	.index {
		color: var(--muted);
	}

	.top {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 16px;
	}

	.message {
		margin-block: 10px;
		font-size: 16px;
		max-width: 70ch;
	}

	.order {
		font-size: 10px;
		color: var(--muted);
		text-decoration: underline;
		text-underline-offset: 3px;
	}

	.order:hover {
		color: var(--ink);
	}
</style>
