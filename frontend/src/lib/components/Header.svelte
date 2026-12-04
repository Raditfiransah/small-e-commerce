<script lang="ts">
	import { browser } from '$app/env';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { onMount } from 'svelte';
	import { auth } from '#lib/stores/auth.svelte.ts';
	import { cart } from '#lib/stores/cart.svelte.ts';

	let open = $state(false);
	let scrolled = $state(false);

	const nav = $derived([
		{ href: '/shop', label: 'Shop' },
		{ href: '/#collections', label: 'Collections' },
		...(auth.isAuthenticated ? [{ href: '/orders', label: 'Orders' }] : []),
		...(auth.isAdmin ? [{ href: '/admin', label: 'Admin' }] : [])
	]);

	const initials = $derived(
		(auth.user?.name || auth.user?.email || '')
			.split(/[\s@.]+/)
			.filter(Boolean)
			.slice(0, 2)
			.map((part) => part[0])
			.join('')
			.toUpperCase()
	);

	const isActive = (href: string) =>
		href === '/' ? page.url.pathname === '/' : page.url.pathname.startsWith(href);

	function logout() {
		auth.logout();
		cart.reset();
		open = false;
		goto('/');
	}

	$effect(() => {
		void page.url.pathname;
		open = false;
	});

	$effect(() => {
		if (!browser) return;
		document.body.classList.toggle('no-scroll', open);
		return () => document.body.classList.remove('no-scroll');
	});

	onMount(() => {
		const onScroll = () => (scrolled = window.scrollY > 8);
		onScroll();
		window.addEventListener('scroll', onScroll, { passive: true });
		return () => window.removeEventListener('scroll', onScroll);
	});
</script>

<div class="announce">
	<div class="announce-inner">
		<span>Free shipping over IDR 1.000.000</span>
		<span class="sep" aria-hidden="true">/</span>
		<span>SS26 drop live now</span>
		<span class="sep hide-sm" aria-hidden="true">/</span>
		<span class="hide-sm">Members get early access</span>
	</div>
</div>

<header class="header" data-scrolled={scrolled}>
	<div class="bar container">
		<button class="menu-btn" aria-label="Open menu" aria-expanded={open} onclick={() => (open = true)}>
			<span></span><span></span>
		</button>

		<nav class="nav" aria-label="Main">
			{#each nav as item (item.href)}
				<a href={item.href} class:active={isActive(item.href)}>{item.label}</a>
			{/each}
		</nav>

		<a class="wordmark" href="/" aria-label="FORM home">FORM<span>®</span></a>

		<div class="tools">
			<a class="tool" href={auth.isAuthenticated ? '/account' : '/login'}>
				{#if auth.isAuthenticated}
					<span class="avatar">{initials || 'U'}</span>
				{:else}
					<span class="tool-label">Account</span>
				{/if}
			</a>
			<a class="tool cart-link" href="/cart">
				<span class="tool-label">Cart</span>
				<span class="count" data-empty={cart.count === 0}>{cart.count}</span>
			</a>
		</div>
	</div>
</header>

{#if open}
	<div class="drawer" role="dialog" aria-modal="true" aria-label="Menu">
		<div class="drawer-head container">
			<span class="mono">Menu</span>
			<button class="close" aria-label="Close menu" onclick={() => (open = false)}>✕</button>
		</div>
		<nav class="drawer-nav container" aria-label="Mobile">
			{#each nav as item (item.href)}
				<a href={item.href} onclick={() => (open = false)}>{item.label}</a>
			{/each}
			<a href="/cart" onclick={() => (open = false)}>Cart ({cart.count})</a>
			{#if auth.isAuthenticated}
				<a href="/account" onclick={() => (open = false)}>Account</a>
				<button onclick={logout}>Log out</button>
			{:else}
				<a href="/login" onclick={() => (open = false)}>Log in</a>
				<a href="/register" onclick={() => (open = false)}>Create account</a>
			{/if}
		</nav>
		<div class="drawer-foot container">
			<span class="mono muted">FORM / SS26</span>
			<span class="mono muted">Jakarta — Worldwide</span>
		</div>
	</div>
{/if}

<style>
	.announce {
		background: var(--ink);
		color: var(--paper);
	}

	.announce-inner {
		display: flex;
		align-items: center;
		justify-content: center;
		gap: 14px;
		padding: 8px var(--gutter);
		font-family: var(--font-mono);
		font-size: 9px;
		letter-spacing: 0.16em;
		text-transform: uppercase;
		white-space: nowrap;
		overflow: hidden;
	}

	.sep {
		opacity: 0.4;
	}

	.header {
		position: sticky;
		top: 0;
		z-index: 100;
		background: rgba(243, 240, 232, 0.92);
		backdrop-filter: blur(10px);
		border-bottom: 1px solid var(--line);
		transition: box-shadow 0.25s ease;
	}

	.header[data-scrolled='true'] {
		box-shadow: 0 8px 30px rgba(0, 0, 0, 0.06);
	}

	.bar {
		display: grid;
		grid-template-columns: 1fr auto 1fr;
		align-items: center;
		height: 66px;
		gap: 16px;
	}

	.nav {
		display: flex;
		align-items: center;
		gap: 22px;
	}

	.nav a {
		font-family: var(--font-mono);
		font-size: 10px;
		letter-spacing: 0.14em;
		text-transform: uppercase;
		position: relative;
		padding-block: 4px;
	}

	.nav a::after {
		content: '';
		position: absolute;
		left: 0;
		bottom: 0;
		width: 100%;
		height: 1px;
		background: currentColor;
		transform: scaleX(0);
		transform-origin: right;
		transition: transform 0.25s ease;
	}

	.nav a:hover::after,
	.nav a.active::after {
		transform: scaleX(1);
		transform-origin: left;
	}

	.wordmark {
		font-family: var(--font-display);
		font-size: 26px;
		letter-spacing: -0.03em;
		line-height: 1;
		justify-self: center;
		display: inline-flex;
		align-items: flex-start;
		gap: 2px;
	}

	.wordmark span {
		font-family: var(--font-mono);
		font-size: 8px;
		letter-spacing: 0;
		margin-top: 3px;
	}

	.tools {
		display: flex;
		align-items: center;
		justify-content: flex-end;
		gap: 18px;
	}

	.tool {
		display: inline-flex;
		align-items: center;
		gap: 7px;
		font-family: var(--font-mono);
		font-size: 10px;
		letter-spacing: 0.14em;
		text-transform: uppercase;
	}

	.avatar {
		width: 26px;
		height: 26px;
		display: inline-flex;
		align-items: center;
		justify-content: center;
		background: var(--ink);
		color: var(--paper);
		font-size: 9px;
		border-radius: 50%;
	}

	.count {
		min-width: 20px;
		height: 20px;
		padding-inline: 5px;
		display: inline-flex;
		align-items: center;
		justify-content: center;
		background: var(--ink);
		color: var(--paper);
		font-size: 9px;
		border-radius: 999px;
	}

	.count[data-empty='true'] {
		background: var(--paper-3);
		color: var(--muted);
	}

	.menu-btn {
		display: none;
		flex-direction: column;
		justify-content: center;
		gap: 5px;
		width: 36px;
		height: 36px;
		padding: 0;
		border: 0;
		background: transparent;
		cursor: pointer;
	}

	.menu-btn span {
		display: block;
		height: 1px;
		width: 22px;
		background: var(--ink);
	}

	.drawer {
		position: fixed;
		inset: 0;
		z-index: 300;
		background: var(--ink);
		color: var(--paper);
		display: flex;
		flex-direction: column;
		animation: drawer-in 0.3s cubic-bezier(0.2, 0.7, 0.2, 1) both;
	}

	.drawer-head {
		display: flex;
		align-items: center;
		justify-content: space-between;
		height: 66px;
		border-bottom: 1px solid var(--line-dark);
	}

	.close {
		width: 40px;
		height: 40px;
		border: 1px solid var(--line-dark);
		background: transparent;
		color: var(--paper);
		cursor: pointer;
		font-size: 14px;
	}

	.drawer-nav {
		flex: 1;
		display: flex;
		flex-direction: column;
		justify-content: center;
		gap: 4px;
		padding-block: 24px;
	}

	.drawer-nav a,
	.drawer-nav button {
		font-family: var(--font-display);
		font-size: clamp(32px, 9vw, 64px);
		line-height: 1.04;
		text-transform: uppercase;
		letter-spacing: -0.02em;
		text-align: left;
		background: transparent;
		border: 0;
		color: var(--paper);
		padding: 0;
		cursor: pointer;
	}

	.drawer-nav a:hover,
	.drawer-nav button:hover {
		color: var(--acid);
	}

	.drawer-foot {
		display: flex;
		justify-content: space-between;
		padding-block: 18px;
		border-top: 1px solid var(--line-dark);
	}

	@keyframes drawer-in {
		from {
			transform: translateY(-100%);
		}
		to {
			transform: translateY(0);
		}
	}

	@media (max-width: 900px) {
		.bar {
			grid-template-columns: 1fr auto 1fr;
		}

		.nav {
			display: none;
		}

		.menu-btn {
			display: flex;
		}

		.tool-label {
			display: none;
		}

		.hide-sm {
			display: none;
		}
	}
</style>
