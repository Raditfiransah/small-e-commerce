<script lang="ts">
	import { goto } from '$app/navigation';
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import Badge from '#lib/components/Badge.svelte';
	import Button from '#lib/components/Button.svelte';
	import Loader from '#lib/components/Loader.svelte';
	import PageHero from '#lib/components/PageHero.svelte';
	import { auth } from '#lib/stores/auth.svelte.ts';
	import { cart } from '#lib/stores/cart.svelte.ts';
	import { toasts } from '#lib/stores/toast.svelte.ts';
	import { errorMessage, fetchUser } from '#lib/services.ts';
	import { formatDate, shortId } from '#lib/format.ts';
	import type { User } from '#lib/types.ts';

	let profile = $state<User | null>(null);
	let loading = $state(true);
	let error = $state('');

	const initials = $derived(
		(profile?.name || profile?.email || '')
			.split(/[\s@.]+/)
			.filter(Boolean)
			.slice(0, 2)
			.map((part) => part[0])
			.join('')
			.toUpperCase()
	);

	function logout() {
		auth.logout();
		cart.reset();
		toasts.info('Logged out.');
		goto('/');
	}

	onMount(async () => {
		await auth.init();
		if (!auth.user) {
			goto(`/login?redirect=${encodeURIComponent(page.url.pathname)}`);
			return;
		}
		try {
			profile = await fetchUser(auth.user.id);
		} catch (err) {
			error = errorMessage(err);
			profile = auth.user;
		} finally {
			loading = false;
		}
	});
</script>

<svelte:head>
	<title>Account — FORM</title>
</svelte:head>

<PageHero
	eyebrow="Member area"
	title="Account"
	description="Your profile, orders, and access level."
	meta={profile?.role ?? ''}
/>

<section class="page container">
	{#if loading}
		<Loader label="Loading profile" rows={4} />
	{:else if error && !profile}
		<div class="notice" data-tone="error">{error}</div>
	{:else if profile}
		<div class="layout">
			<div class="card">
				<div class="identity">
					<div class="avatar">{initials || 'U'}</div>
					<div>
						<h2>{profile.name || 'Member'}</h2>
						<p class="mono muted">{profile.email}</p>
					</div>
					<Badge tone={profile.role === 'CUSTOMER' ? 'outline' : 'accent'}>
						{profile.role.replace('_', ' ')}
					</Badge>
				</div>

				<div class="rows">
					<div><span class="mono muted">Member ID</span><span class="mono">{shortId(profile.id, 12)}</span></div>
					<div><span class="mono muted">Email</span><span>{profile.email}</span></div>
					<div><span class="mono muted">Role</span><span>{profile.role}</span></div>
					<div><span class="mono muted">Joined</span><span>{formatDate(profile.created_at)}</span></div>
				</div>

				<Button variant="outline" onclick={logout}>Log out</Button>
			</div>

			<div class="side">
				<a class="link-card" href="/orders">
					<span class="mono muted">01</span>
					<strong>Orders</strong>
					<p>Track processing, completed, and failed orders.</p>
					<span class="arrow" aria-hidden="true">↗</span>
				</a>
				<a class="link-card" href="/cart">
					<span class="mono muted">02</span>
					<strong>Cart</strong>
					<p>{cart.count} {cart.count === 1 ? 'piece' : 'pieces'} waiting.</p>
					<span class="arrow" aria-hidden="true">↗</span>
				</a>
				{#if auth.isAdmin}
					<a class="link-card" href="/admin">
						<span class="mono muted">03</span>
						<strong>Admin</strong>
						<p>Catalog, inventory, and stock controls.</p>
						<span class="arrow" aria-hidden="true">↗</span>
					</a>
					<a class="link-card" href="/notifications">
						<span class="mono muted">04</span>
						<strong>Notifications</strong>
						<p>Order status events from the bus.</p>
						<span class="arrow" aria-hidden="true">↗</span>
					</a>
				{/if}
			</div>
		</div>
	{/if}
</section>

<style>
	.layout {
		display: grid;
		grid-template-columns: 1.2fr 0.8fr;
		gap: clamp(24px, 4vw, 56px);
		align-items: start;
	}

	.card {
		display: flex;
		flex-direction: column;
		gap: 24px;
		padding: clamp(22px, 3vw, 36px);
		border: 1px solid var(--line);
		background: var(--paper-2);
	}

	.identity {
		display: flex;
		align-items: center;
		gap: 16px;
		flex-wrap: wrap;
	}

	.identity h2 {
		font-size: clamp(22px, 3vw, 32px);
		font-weight: 600;
		letter-spacing: -0.02em;
	}

	.identity .mono {
		margin-top: 4px;
	}

	.identity :global(.badge) {
		margin-left: auto;
	}

	.avatar {
		width: 64px;
		height: 64px;
		display: inline-flex;
		align-items: center;
		justify-content: center;
		border-radius: 50%;
		background: var(--ink);
		color: var(--paper);
		font-family: var(--font-display);
		font-size: 22px;
	}

	.rows {
		display: flex;
		flex-direction: column;
		border-top: 1px solid var(--line);
	}

	.rows > div {
		display: flex;
		justify-content: space-between;
		gap: 16px;
		padding-block: 12px;
		border-bottom: 1px solid var(--line);
		font-size: 13px;
	}

	.side {
		display: flex;
		flex-direction: column;
		gap: 10px;
	}

	.link-card {
		position: relative;
		display: flex;
		flex-direction: column;
		gap: 5px;
		padding: 18px;
		border: 1px solid var(--line);
		transition:
			background 0.2s ease,
			border-color 0.2s ease;
	}

	.link-card:hover {
		background: var(--paper-2);
		border-color: var(--ink);
	}

	.link-card strong {
		font-size: 17px;
		font-weight: 600;
	}

	.link-card p {
		font-size: 12px;
		color: var(--muted);
		max-width: 34ch;
	}

	.arrow {
		position: absolute;
		top: 16px;
		right: 16px;
		font-size: 16px;
	}

	@media (max-width: 900px) {
		.layout {
			grid-template-columns: 1fr;
		}
	}
</style>
