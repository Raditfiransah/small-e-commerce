<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { onMount } from 'svelte';
	import PageHero from '#lib/components/PageHero.svelte';
	import ProductGrid from '#lib/components/ProductGrid.svelte';
	import EmptyState from '#lib/components/EmptyState.svelte';
	import Button from '#lib/components/Button.svelte';
	import { auth } from '#lib/stores/auth.svelte.ts';
	import { fetchShopProducts, errorMessage } from '#lib/services.ts';
	import { productCategories, type ShopProduct } from '#lib/products.ts';

	let products = $state<ShopProduct[]>([]);
	let loading = $state(true);
	let error = $state('');
	let query = $state('');
	let sort = $state('featured');
	let inStockOnly = $state(false);

	const category = $derived(page.url.searchParams.get('category') ?? '');
	const categories = $derived(productCategories(products));

	const filtered = $derived.by(() => {
		let list = [...products];
		const needle = query.trim().toLowerCase();

		if (needle) {
			list = list.filter((product) =>
				[product.name, product.description, product.brand, ...product.categories, ...product.tags]
					.join(' ')
					.toLowerCase()
					.includes(needle)
			);
		}

		if (category) {
			list = list.filter(
				(product) =>
					product.categories.includes(category) || product.collections.includes(category)
			);
		}

		if (inStockOnly) list = list.filter((product) => product.stock > 0);

		switch (sort) {
			case 'price-asc':
				list.sort((a, b) => a.price - b.price);
				break;
			case 'price-desc':
				list.sort((a, b) => b.price - a.price);
				break;
			case 'name':
				list.sort((a, b) => a.name.localeCompare(b.name));
				break;
		}

		return list;
	});

	function setCategory(next: string) {
		goto(next ? `/shop?category=${encodeURIComponent(next)}` : '/shop', {
			reset: false
		});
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
	<title>Shop all — FORM</title>
</svelte:head>

<PageHero
	eyebrow="SS26 / Collection"
	title="Shop all"
	description="Every piece currently in the archive. Small runs, live stock, no restocks."
	meta={`${filtered.length} ${filtered.length === 1 ? 'piece' : 'pieces'}`}
/>

<section class="page container">
	{#if !auth.isAuthenticated && !auth.loading}
		<EmptyState
			eyebrow="Members only"
			title="Sign in to browse"
			message="The catalog requires an account. Log in or create one to see every piece and check live stock."
			actionLabel="Log in"
			href="/login?redirect=/shop"
		>
			<Button href="/register">Create account</Button>
		</EmptyState>
	{:else}
		<div class="toolbar">
			<div class="search">
				<span class="mono">Search</span>
				<input type="search" placeholder="Name, category, material…" bind:value={query} />
			</div>

			<div class="controls">
				<label class="toggle">
					<input type="checkbox" bind:checked={inStockOnly} />
					<span>In stock only</span>
				</label>

				<label class="sort">
					<span class="mono">Sort</span>
					<select bind:value={sort}>
						<option value="featured">Featured</option>
						<option value="price-asc">Price: low to high</option>
						<option value="price-desc">Price: high to low</option>
						<option value="name">Name: A–Z</option>
					</select>
				</label>
			</div>
		</div>

		<div class="pills">
			<button class="pill" class:active={!category} onclick={() => setCategory('')}>All</button>
			{#each categories as item (item)}
				<button
					class="pill"
					class:active={category === item}
					onclick={() => setCategory(category === item ? '' : item)}
				>
					{item}
				</button>
			{/each}
		</div>

		{#if error}
			<div class="notice" data-tone="error">{error}</div>
		{/if}

		<div class="results">
			<ProductGrid
				products={filtered}
				{loading}
				emptyEyebrow={products.length === 0 ? 'Empty catalog' : 'No match'}
				emptyTitle={products.length === 0 ? 'No pieces yet' : 'Nothing matches'}
				emptyMessage={products.length === 0
					? auth.isAdmin
						? 'Add the first product from the admin panel.'
						: 'The catalog is empty right now. Check back soon.'
					: 'Try a different category, search term, or clear the stock filter.'}
				emptyActionLabel={products.length === 0 && auth.isAdmin ? 'Open admin' : 'Clear filters'}
				emptyHref={products.length === 0 && auth.isAdmin ? '/admin' : '/shop'}
			/>
		</div>
	{/if}
</section>

<style>
	.toolbar {
		display: flex;
		align-items: flex-end;
		justify-content: space-between;
		gap: 20px;
		padding-bottom: 18px;
		border-bottom: 1px solid var(--line);
	}

	.search {
		display: flex;
		flex-direction: column;
		gap: 6px;
		flex: 1;
		max-width: 460px;
	}

	.search span {
		color: var(--muted);
	}

	.search input {
		height: 44px;
		border: 1px solid var(--line);
		background: transparent;
		padding: 0 14px;
		outline: none;
		border-radius: var(--radius);
	}

	.search input:focus {
		border-color: var(--ink);
	}

	.controls {
		display: flex;
		align-items: center;
		gap: 20px;
	}

	.toggle {
		display: inline-flex;
		align-items: center;
		gap: 8px;
		font-family: var(--font-mono);
		font-size: 10px;
		letter-spacing: 0.12em;
		text-transform: uppercase;
		cursor: pointer;
	}

	.toggle input {
		accent-color: var(--ink);
		width: 15px;
		height: 15px;
	}

	.sort {
		display: inline-flex;
		align-items: center;
		gap: 8px;
	}

	.sort span {
		color: var(--muted);
	}

	.sort select {
		height: 40px;
		border: 1px solid var(--line);
		background: transparent;
		padding: 0 10px;
		border-radius: var(--radius);
		outline: none;
		cursor: pointer;
	}

	.pills {
		display: flex;
		flex-wrap: wrap;
		gap: 8px;
		padding-block: 18px;
	}

	.pill {
		height: 34px;
		padding: 0 14px;
		border: 1px solid var(--line);
		background: transparent;
		border-radius: 999px;
		font-family: var(--font-mono);
		font-size: 10px;
		letter-spacing: 0.1em;
		text-transform: uppercase;
		cursor: pointer;
		transition:
			background 0.2s ease,
			color 0.2s ease,
			border-color 0.2s ease;
	}

	.pill:hover {
		border-color: var(--ink);
	}

	.pill.active {
		background: var(--ink);
		color: var(--paper);
		border-color: var(--ink);
	}

	.results {
		padding-top: 10px;
	}

	.notice {
		margin-top: 12px;
	}

	@media (max-width: 760px) {
		.toolbar {
			flex-direction: column;
			align-items: stretch;
		}

		.search {
			max-width: none;
		}

		.controls {
			justify-content: space-between;
		}
	}
</style>
