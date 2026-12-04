<script lang="ts">
	import { onMount } from 'svelte';
	import Marquee from '#lib/components/Marquee.svelte';
	import ProductGrid from '#lib/components/ProductGrid.svelte';
	import ProductImage from '#lib/components/ProductImage.svelte';
	import SectionHeader from '#lib/components/SectionHeader.svelte';
	import Button from '#lib/components/Button.svelte';
	import { auth } from '#lib/stores/auth.svelte.ts';
	import { fetchShopProducts, errorMessage } from '#lib/services.ts';
	import { productCategories, type ShopProduct } from '#lib/products.ts';

	let products = $state<ShopProduct[]>([]);
	let loading = $state(true);
	let error = $state('');

	const hero = $derived(products[0]);
	const editorials = $derived(products.slice(1, 3));

	const fallbackCategories = ['Outerwear', 'Tees', 'Shirts', 'Pants', 'Accessories'];
	const categories = $derived(
		productCategories(products).length ? productCategories(products) : fallbackCategories
	);

	function countFor(category: string): number {
		return products.filter((product) => product.categories.includes(category)).length;
	}

	onMount(async () => {
		await auth.init();
		if (!auth.user) {
			loading = false;
			return;
		}
		try {
			products = await fetchShopProducts();
		} catch (err) {
			error = errorMessage(err);
		} finally {
			loading = false;
		}
	});
</script>

<svelte:head>
	<title>FORM — Independent streetwear</title>
	<meta
		name="description"
		content="FORM is an independent label making heavy fabrics, sharp cuts, and limited runs."
	/>
</svelte:head>

<section class="hero">
	<div class="container hero-grid">
		<div class="copy">
			<p class="eyebrow light">SS26 / Drop 01</p>
			<h1 class="display">
				Loud<span class="outline">by</span>design
			</h1>
			<p class="lede">
				Heavyweight essentials with a bad attitude. Cut in small runs, finished by hand, and
				built to outlive the trend cycle.
			</p>
			<div class="actions">
				<Button href="/shop" variant="accent" size="lg">Shop the drop</Button>
				<Button href="#collections" variant="ghost" size="lg">Explore collections</Button>
			</div>
		</div>

		<div class="hero-media">
			<ProductImage
				src={hero?.images[0]}
				alt={hero?.name ?? 'FORM SS26 editorial'}
				seed={0}
				ratio="3 / 4"
				eager
			/>
			<div class="hero-tag">
				<span class="mono">Look 01</span>
				<span class="mono">{hero?.name ?? 'Unreleased / SS26'}</span>
			</div>
			<div class="hero-stamp" aria-hidden="true">F<br />O<br />R<br />M</div>
		</div>
	</div>

	<div class="container stats">
		<div><span class="mono muted">01</span><strong>Limited run</strong><span>No restocks</span></div>
		<div><span class="mono muted">02</span><strong>Heavyweight</strong><span>280–420 GSM</span></div>
		<div><span class="mono muted">03</span><strong>Worldwide</strong><span>Ships from Jakarta</span></div>
		<div><span class="mono muted">04</span><strong>Independent</strong><span>Since 2026</span></div>
	</div>
</section>

<Marquee
	items={['New season', 'Limited run', 'No restock', 'Built to last', 'SS26 drop 01']}
	tone="accent"
/>

<section class="section container">
	<SectionHeader eyebrow="The drop" title="New arrivals" href="/shop" linkLabel="Shop all" />
	{#if error}
		<div class="notice" data-tone="error">{error}</div>
	{/if}
	<ProductGrid
		{products}
		{loading}
		emptyEyebrow="Members only"
		emptyTitle={auth.isAuthenticated ? 'No pieces yet' : 'Sign in to shop the drop'}
		emptyMessage={auth.isAuthenticated
			? 'The catalog is empty. Add the first piece from the admin panel.'
			: 'Log in to browse every piece, check live stock, and build your cart.'}
		emptyActionLabel={auth.isAuthenticated ? (auth.isAdmin ? 'Open admin' : '') : 'Log in'}
		emptyHref={auth.isAuthenticated ? '/admin' : '/login?redirect=/shop'}
	/>
</section>

<section class="section collections" id="collections">
	<div class="container">
		<SectionHeader eyebrow="Index" title="Collections" href="/shop" linkLabel="Browse all" />
		<div class="rows">
			{#each categories as category, index (category)}
				<a class="row" href={`/shop?category=${encodeURIComponent(category)}`}>
					<span class="index mono">{String(index + 1).padStart(2, '0')}</span>
					<span class="name display">{category}</span>
					<span class="count mono">
						{countFor(category) || '—'} {countFor(category) === 1 ? 'piece' : 'pieces'}
					</span>
					<span class="arrow" aria-hidden="true">↗</span>
				</a>
			{/each}
		</div>
	</div>
</section>

<section class="editorial">
	<div class="container">
		<div class="editorial-grid">
			<div class="editorial-copy">
				<p class="eyebrow light">Manifesto</p>
				<h2 class="display">Not for<br />everyone.</h2>
				<p>
					We make clothes for people who already know what they want. No loud logos, no
					seasonal noise — just weight, proportion, and a silhouette that holds its shape.
				</p>
				<div class="editorial-actions">
					<Button href="/shop" variant="invert">See the pieces</Button>
					<Button href="/register" variant="ghost">Become a member</Button>
				</div>
			</div>
			<div class="editorial-media">
				{#each [0, 1] as slot (slot)}
					<div class="editorial-frame" data-slot={slot}>
						<ProductImage
							src={editorials[slot]?.images[0]}
							alt={editorials[slot]?.name ?? `FORM editorial ${slot + 1}`}
							seed={slot + 3}
							ratio={slot === 0 ? '3 / 4' : '4 / 5'}
						/>
						<span class="frame-label mono">
							{editorials[slot]?.name ?? `Look 0${slot + 2}`}
						</span>
					</div>
				{/each}
			</div>
		</div>
	</div>
</section>

<section class="section container service" id="service">
	<div class="service-grid">
		<div>
			<span class="mono muted">01 / Shipping</span>
			<h3>Fast, tracked, worldwide</h3>
			<p>Orders leave Jakarta within 48 hours. Free shipping on orders over IDR 1.000.000.</p>
		</div>
		<div>
			<span class="mono muted">02 / Returns</span>
			<h3>14 days, no drama</h3>
			<p>Unworn pieces can be returned within 14 days. Original packaging, no questions.</p>
		</div>
		<div>
			<span class="mono muted">03 / Support</span>
			<h3>Real people</h3>
			<p>Questions about fit or stock? Write to hello@form.store and we will answer.</p>
		</div>
	</div>
</section>

<section class="cta">
	<div class="container cta-inner">
		<div>
			<p class="eyebrow">Members get first access</p>
			<h2 class="display">Join<br />the list.</h2>
		</div>
		<div class="cta-side">
			<p>Early access to drops, restock alerts, and the occasional archive sale.</p>
			<Button href="/register" variant="accent" size="lg">Create account</Button>
		</div>
	</div>
</section>

<style>
	.hero {
		background: var(--ink);
		color: var(--paper);
		padding-top: clamp(32px, 5vw, 64px);
		overflow: hidden;
	}

	.hero-grid {
		display: grid;
		grid-template-columns: 1.15fr 0.85fr;
		gap: clamp(24px, 4vw, 64px);
		align-items: end;
		padding-bottom: clamp(32px, 5vw, 64px);
	}

	.eyebrow.light {
		color: rgba(243, 240, 232, 0.6);
	}

	h1 {
		font-size: clamp(68px, 13.5vw, 190px);
		line-height: 0.8;
		margin-block: 18px 22px;
		letter-spacing: -0.035em;
	}

	h1 .outline {
		display: block;
		color: transparent;
		-webkit-text-stroke: 1.5px rgba(243, 240, 232, 0.72);
	}

	.lede {
		max-width: 42ch;
		color: rgba(243, 240, 232, 0.68);
		font-size: clamp(14px, 1.3vw, 17px);
	}

	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: 10px;
		margin-top: 28px;
	}

	.hero-media {
		position: relative;
	}

	.hero-tag {
		position: absolute;
		left: 14px;
		right: 14px;
		bottom: 14px;
		display: flex;
		justify-content: space-between;
		gap: 12px;
		padding: 10px 12px;
		background: rgba(11, 11, 11, 0.72);
		color: var(--paper);
		backdrop-filter: blur(6px);
	}

	.hero-stamp {
		position: absolute;
		top: 14px;
		right: 14px;
		font-family: var(--font-display);
		font-size: 11px;
		line-height: 1.25;
		text-align: center;
		color: rgba(243, 240, 232, 0.55);
	}

	.stats {
		display: grid;
		grid-template-columns: repeat(4, 1fr);
		border-top: 1px solid var(--line-dark);
	}

	.stats > div {
		display: flex;
		flex-direction: column;
		gap: 4px;
		padding: 20px 0;
		border-right: 1px solid var(--line-dark);
		padding-inline: 18px;
	}

	.stats > div:first-child {
		padding-left: 0;
	}

	.stats > div:last-child {
		border-right: 0;
	}

	.stats strong {
		font-size: 14px;
		font-weight: 600;
	}

	.stats span:last-child {
		font-size: 12px;
		color: rgba(243, 240, 232, 0.5);
	}

	.collections {
		background: var(--paper-2);
	}

	.rows {
		border-top: 1px solid var(--line);
	}

	.row {
		display: grid;
		grid-template-columns: 60px 1fr auto 40px;
		align-items: center;
		gap: 16px;
		padding-block: clamp(16px, 2.4vw, 26px);
		border-bottom: 1px solid var(--line);
		transition:
			padding-left 0.3s ease,
			background 0.3s ease;
	}

	.row:hover {
		padding-left: 14px;
		background: var(--paper);
	}

	.index {
		color: var(--muted);
	}

	.name {
		font-size: clamp(30px, 5vw, 66px);
	}

	.count {
		color: var(--muted);
	}

	.arrow {
		font-size: 20px;
		text-align: right;
	}

	.editorial {
		background: var(--ink);
		color: var(--paper);
		padding-block: clamp(56px, 8vw, 120px);
	}

	.editorial-grid {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: clamp(28px, 5vw, 80px);
		align-items: center;
	}

	.editorial-copy h2 {
		font-size: clamp(48px, 9vw, 120px);
		margin-block: 16px 22px;
	}

	.editorial-copy p {
		max-width: 44ch;
		color: rgba(243, 240, 232, 0.66);
	}

	.editorial-actions {
		display: flex;
		flex-wrap: wrap;
		gap: 10px;
		margin-top: 26px;
	}

	.editorial-media {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: 14px;
		align-items: start;
	}

	.editorial-frame {
		position: relative;
	}

	.editorial-frame[data-slot='1'] {
		margin-top: clamp(24px, 5vw, 70px);
	}

	.frame-label {
		display: block;
		margin-top: 10px;
		color: rgba(243, 240, 232, 0.5);
	}

	.service-grid {
		display: grid;
		grid-template-columns: repeat(3, 1fr);
		gap: clamp(22px, 4vw, 54px);
		border-top: 1px solid var(--line);
		padding-top: clamp(24px, 4vw, 44px);
	}

	.service-grid h3 {
		font-size: clamp(20px, 2.2vw, 28px);
		font-weight: 600;
		letter-spacing: -0.01em;
		margin-block: 12px 8px;
	}

	.service-grid p {
		color: var(--muted);
		max-width: 34ch;
	}

	.cta {
		background: var(--acid);
		padding-block: clamp(44px, 6vw, 86px);
	}

	.cta-inner {
		display: grid;
		grid-template-columns: 1.2fr 0.8fr;
		gap: clamp(24px, 5vw, 70px);
		align-items: end;
	}

	.cta h2 {
		font-size: clamp(54px, 10vw, 140px);
		margin-top: 12px;
	}

	.cta-side {
		display: flex;
		flex-direction: column;
		align-items: flex-start;
		gap: 20px;
	}

	.cta-side p {
		max-width: 34ch;
	}

	@media (max-width: 900px) {
		.hero-grid,
		.editorial-grid,
		.cta-inner {
			grid-template-columns: 1fr;
		}

		.stats {
			grid-template-columns: repeat(2, 1fr);
		}

		.stats > div:nth-child(2) {
			border-right: 0;
		}

		.service-grid {
			grid-template-columns: 1fr;
		}

		.row {
			grid-template-columns: 34px 1fr 26px;
		}

		.row .count {
			display: none;
		}
	}
</style>
