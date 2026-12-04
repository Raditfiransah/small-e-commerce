<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { onMount } from 'svelte';
	import Badge from '#lib/components/Badge.svelte';
	import Button from '#lib/components/Button.svelte';
	import Input from '#lib/components/Input.svelte';
	import Loader from '#lib/components/Loader.svelte';
	import PageHero from '#lib/components/PageHero.svelte';
	import { auth } from '#lib/stores/auth.svelte.ts';
	import { toasts } from '#lib/stores/toast.svelte.ts';
	import {
		addInventoryVariant,
		adjustProductStock,
		createCatalogProduct,
		createInventoryProduct,
		errorMessage,
		fetchCatalogProducts,
		fetchInventoryProducts,
		syncProductToInventory,
		updateCatalogProduct
	} from '#lib/services.ts';
	import { splitList, formatPrice, shortId } from '#lib/format.ts';
	import type { CatalogProduct, InventoryProduct } from '#lib/types.ts';

	const SIZES = ['XS', 'S', 'M', 'L', 'XL', 'XXL'];

	type Tab = 'catalog' | 'inventory';

	interface VariantRow {
		id?: string;
		sku: string;
		size: string;
		color: string;
		price: string;
	}

	let tab = $state<Tab>(page.url.searchParams.get('tab') === 'inventory' ? 'inventory' : 'catalog');
	let loading = $state(true);
	let catalog = $state<CatalogProduct[]>([]);
	let inventory = $state<InventoryProduct[]>([]);
	let deltas = $state<Record<string, string>>({});
	let syncingId = $state<string | null>(null);

	let catalogForm = $state(emptyCatalogForm());
	let variants = $state<VariantRow[]>([emptyVariant()]);
	let catalogError = $state('');
	let catalogSaving = $state(false);
	let editingId = $state<string | null>(null);

	let inventoryForm = $state({ name: '', price: '', stock_quantity: '0' });
	let inventoryError = $state('');
	let inventorySaving = $state(false);

	let variantForm = $state({
		productId: '',
		sku: '',
		size: 'M',
		color: '',
		stock_quantity: '0'
	});
	let variantError = $state('');
	let variantSaving = $state(false);

	function emptyCatalogForm() {
		return {
			name: '',
			description: '',
			material: '',
			brand: 'FORM',
			price: '',
			categories: '',
			collections: '',
			tags: '',
			images: ''
		};
	}

	function emptyVariant(): VariantRow {
		return { sku: '', size: 'M', color: '', price: '' };
	}

	function resetCatalogForm() {
		editingId = null;
		catalogForm = emptyCatalogForm();
		variants = [emptyVariant()];
	}

	function startEdit(product: CatalogProduct) {
		editingId = product.id;
		catalogForm = {
			name: product.name,
			description: product.description ?? '',
			material: product.material ?? '',
			brand: product.brand ?? '',
			price: String(product.price),
			categories: product.categories.join(', '),
			collections: product.collections.join(', '),
			tags: product.tags.join(', '),
			images: product.images.join(', ')
		};
		variants = product.variants.length
			? product.variants.map((variant) => ({
					id: variant.id,
					sku: variant.sku,
					size: variant.size,
					color: variant.color,
					price: String(variant.price)
				}))
			: [emptyVariant()];
	}

	const totalStock = $derived(
		inventory.reduce((total, product) => total + product.stock_quantity, 0)
	);
	const lowStock = $derived(inventory.filter((product) => product.stock_quantity <= 5).length);

	async function loadAll() {
		const [catalogList, inventoryList] = await Promise.all([
			fetchCatalogProducts(),
			fetchInventoryProducts()
		]);
		catalog = catalogList;
		inventory = inventoryList;
		deltas = Object.fromEntries(inventoryList.map((product) => [product.id, '1']));
	}

	async function submitCatalog(event: SubmitEvent) {
		event.preventDefault();
		catalogError = '';
		const price = Number(catalogForm.price);

		if (!catalogForm.name.trim()) {
			catalogError = 'Product name is required.';
			return;
		}
		if (!Number.isFinite(price) || price <= 0) {
			catalogError = 'Price must be greater than zero.';
			return;
		}

		const rows = variants.filter((variant) => variant.sku.trim() && variant.color.trim());
		if (rows.length === 0) {
			catalogError = 'At least one variant with a SKU and color is required.';
			return;
		}

		catalogSaving = true;
		try {
			const payload = {
				name: catalogForm.name.trim(),
				description: catalogForm.description.trim(),
				material: catalogForm.material.trim(),
				brand: catalogForm.brand.trim(),
				categories: splitList(catalogForm.categories),
				collections: splitList(catalogForm.collections),
				tags: splitList(catalogForm.tags),
				images: splitList(catalogForm.images),
				price,
				variants: rows.map((variant) => ({
					...(variant.id ? { id: variant.id } : {}),
					sku: variant.sku.trim(),
					size: variant.size,
					color: variant.color.trim(),
					price: Number(variant.price) || price,
					images: []
				}))
			};
			const saved = editingId
				? await updateCatalogProduct(editingId, payload)
				: await createCatalogProduct(payload);
			if (editingId) {
				toasts.success('Catalog product updated.');
				if (inventory.some((item) => item.catalog_product_id === saved.id)) {
					await syncProductToInventory(saved);
					toasts.info('Linked inventory updated.');
				}
			} else {
				toasts.success('Catalog product created.');
			}
			resetCatalogForm();
			await loadAll();
		} catch (err) {
			catalogError = errorMessage(err);
		} finally {
			catalogSaving = false;
		}
	}

	async function submitInventory(event: SubmitEvent) {
		event.preventDefault();
		inventoryError = '';
		const price = Number(inventoryForm.price);
		const stock = Number(inventoryForm.stock_quantity);

		if (!inventoryForm.name.trim()) {
			inventoryError = 'Product name is required.';
			return;
		}
		if (!Number.isFinite(price) || price < 0) {
			inventoryError = 'Price cannot be negative.';
			return;
		}
		if (!Number.isFinite(stock) || stock < 0) {
			inventoryError = 'Stock cannot be negative.';
			return;
		}

		inventorySaving = true;
		try {
			await createInventoryProduct({
				name: inventoryForm.name.trim(),
				price,
				stock_quantity: stock
			});
			toasts.success('Inventory product created.');
			inventoryForm = { name: '', price: '', stock_quantity: '0' };
			await loadAll();
		} catch (err) {
			inventoryError = errorMessage(err);
		} finally {
			inventorySaving = false;
		}
	}

	async function submitVariant(event: SubmitEvent) {
		event.preventDefault();
		variantError = '';
		const stock = Number(variantForm.stock_quantity);

		if (!variantForm.productId) {
			variantError = 'Choose an inventory product.';
			return;
		}
		if (!variantForm.sku.trim() || !variantForm.color.trim()) {
			variantError = 'SKU and color are required.';
			return;
		}
		if (!Number.isFinite(stock) || stock < 0) {
			variantError = 'Stock cannot be negative.';
			return;
		}

		variantSaving = true;
		try {
			await addInventoryVariant(variantForm.productId, {
				sku: variantForm.sku.trim(),
				size: variantForm.size,
				color: variantForm.color.trim(),
				stock_quantity: stock
			});
			toasts.success('Variant added.');
			variantForm = { productId: variantForm.productId, sku: '', size: 'M', color: '', stock_quantity: '0' };
		} catch (err) {
			variantError = errorMessage(err);
		} finally {
			variantSaving = false;
		}
	}

	async function sync(product: CatalogProduct) {
		syncingId = product.id;
		try {
			await syncProductToInventory(product);
			toasts.success(`${product.name} synced to inventory.`);
			await loadAll();
		} catch (err) {
			toasts.error(errorMessage(err));
		} finally {
			syncingId = null;
		}
	}

	async function applyDelta(product: InventoryProduct) {
		const delta = Number(deltas[product.id]);
		if (!Number.isFinite(delta) || delta === 0) {
			toasts.error('Enter a non-zero stock delta.');
			return;
		}
		try {
			await adjustProductStock(product.id, delta);
			toasts.success(`Stock updated for ${product.name}.`);
			await loadAll();
		} catch (err) {
			toasts.error(errorMessage(err));
		}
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
			await loadAll();
		} catch (err) {
			toasts.error(errorMessage(err));
		} finally {
			loading = false;
		}
	});
</script>

<svelte:head>
	<title>Operations — FORM</title>
</svelte:head>

<PageHero
	eyebrow="Admin / Operations"
	title="Control room"
	description="Create catalog pieces, sync them to inventory, and adjust live stock. Admin and super admin only."
	meta={auth.user?.role ?? ''}
>
	<Button href="/admin" variant="ghost">← Dashboard</Button>
</PageHero>

<section class="page container">
	{#if loading}
		<Loader label="Loading admin data" rows={5} />
	{:else}
		<div class="stats">
			<div><span class="mono muted">Catalog</span><strong>{catalog.length}</strong><span>pieces</span></div>
			<div><span class="mono muted">Inventory</span><strong>{inventory.length}</strong><span>records</span></div>
			<div><span class="mono muted">Total stock</span><strong>{totalStock}</strong><span>units</span></div>
			<div><span class="mono muted">Low stock</span><strong>{lowStock}</strong><span>≤ 5 units</span></div>
		</div>

		<div class="tabs">
			<button class:active={tab === 'catalog'} onclick={() => (tab = 'catalog')}>Catalog</button>
			<button class:active={tab === 'inventory'} onclick={() => (tab = 'inventory')}>Inventory</button>
		</div>

		{#if tab === 'catalog'}
			<div class="grid">
				<form class="panel form" onsubmit={submitCatalog}>
					<div class="panel-head">
						<h2>{editingId ? 'Edit catalog piece' : 'New catalog piece'}</h2>
						<span class="mono muted">{editingId ? `PUT /catalog/products/${shortId(editingId, 8)}` : 'POST /catalog/products'}</span>
					</div>

					{#if catalogError}<div class="notice" data-tone="error">{catalogError}</div>{/if}

					<Input label="Name" bind:value={catalogForm.name} name="product-name" required placeholder="Oversized Tee" />
					<label class="textarea-field">
						<span class="mono muted">Description</span>
						<textarea rows="3" bind:value={catalogForm.description} placeholder="Fit, fabric, story…"></textarea>
					</label>
					<div class="field-row">
						<Input label="Material" bind:value={catalogForm.material} name="material" placeholder="280 GSM cotton" />
						<Input label="Brand" bind:value={catalogForm.brand} name="brand" placeholder="FORM" />
					</div>
					<div class="field-row">
						<Input label="Price (IDR)" type="number" bind:value={catalogForm.price} name="price" required placeholder="250000" />
						<Input label="Images (comma separated URLs)" bind:value={catalogForm.images} name="images" placeholder="https://…" />
					</div>
					<div class="field-row">
						<Input label="Categories" bind:value={catalogForm.categories} name="categories" placeholder="Tees, New arrivals" />
						<Input label="Collections" bind:value={catalogForm.collections} name="collections" placeholder="SS26, Core" />
					</div>
					<Input label="Tags" bind:value={catalogForm.tags} name="tags" placeholder="heavyweight, boxy" />

					<div class="variants">
						<div class="variants-head">
							<span class="mono muted">Variants</span>
							<button type="button" class="mini" onclick={() => variants.push(emptyVariant())}>
								+ Add variant
							</button>
						</div>
						{#each variants as variant, index (index)}
							<div class="variant-row">
								<input placeholder="SKU" bind:value={variant.sku} aria-label="Variant SKU" />
								<select bind:value={variant.size} aria-label="Variant size">
									{#each SIZES as size (size)}<option value={size}>{size}</option>{/each}
								</select>
								<input placeholder="Color" bind:value={variant.color} aria-label="Variant color" />
								<input type="number" placeholder="Price" bind:value={variant.price} aria-label="Variant price" />
								{#if variants.length > 1}
									<button
										type="button"
										class="mini danger"
										onclick={() => variants.splice(index, 1)}
										aria-label="Remove variant"
									>
										✕
									</button>
								{/if}
							</div>
						{/each}
					</div>

					<div class="form-actions">
						<Button type="submit" size="lg" loading={catalogSaving} disabled={catalogSaving}>
							{editingId ? 'Save catalog changes' : 'Create catalog product'}
						</Button>
						{#if editingId}
							<Button type="button" variant="ghost" onclick={resetCatalogForm}>Cancel</Button>
						{/if}
					</div>
				</form>

				<div class="list">
					<div class="list-head">
						<h2>Catalog</h2>
						<span class="mono muted">{catalog.length} pieces</span>
					</div>
					{#if catalog.length === 0}
						<div class="empty-note">No catalog products yet. Use the form to add the first piece.</div>
					{:else}
						{#each catalog as product (product.id)}
							<article class="product-row">
								<div class="product-main">
									<div>
										<h3>{product.name}</h3>
										<p class="mono muted">
											{product.brand || 'FORM'} · {formatPrice(product.price)} · {product.variants.length} variants
										</p>
									</div>
									<div class="product-actions">
										<Button size="sm" variant="ghost" onclick={() => startEdit(product)}>
											Edit
										</Button>
										{#if inventory.some((item) => item.catalog_product_id === product.id || item.name.toLowerCase() === product.name.toLowerCase())}
											<Badge tone="ok">In inventory</Badge>
										{:else}
											<Badge tone="outline">Not synced</Badge>
											<Button
												size="sm"
												variant="outline"
												loading={syncingId === product.id}
												disabled={syncingId === product.id}
												onclick={() => sync(product)}
											>
												Sync to inventory
											</Button>
										{/if}
									</div>
								</div>
								<p class="id mono muted">{shortId(product.id, 12)}</p>
							</article>
						{/each}
					{/if}
				</div>
			</div>
		{:else}
			<div class="grid">
				<div class="stack-panels">
					<form class="panel form" onsubmit={submitInventory}>
						<div class="panel-head">
							<h2>New inventory product</h2>
							<span class="mono muted">POST /products</span>
						</div>
						{#if inventoryError}<div class="notice" data-tone="error">{inventoryError}</div>{/if}
						<Input label="Name" bind:value={inventoryForm.name} name="inventory-name" required placeholder="Oversized Tee" />
						<div class="field-row">
							<Input label="Price (IDR)" type="number" bind:value={inventoryForm.price} name="inventory-price" required placeholder="250000" />
							<Input label="Initial stock" type="number" bind:value={inventoryForm.stock_quantity} name="inventory-stock" required placeholder="0" />
						</div>
						<Button type="submit" loading={inventorySaving} disabled={inventorySaving}>
							Create inventory product
						</Button>
					</form>

					<form class="panel form" onsubmit={submitVariant}>
						<div class="panel-head">
							<h2>Add variant</h2>
							<span class="mono muted">POST /products/:id/variants</span>
						</div>
						{#if variantError}<div class="notice" data-tone="error">{variantError}</div>{/if}
						<label class="select-field">
							<span class="mono muted">Inventory product</span>
							<select bind:value={variantForm.productId}>
								<option value="">Choose product…</option>
								{#each inventory as product (product.id)}
									<option value={product.id}>{product.name} ({shortId(product.id, 6)})</option>
								{/each}
							</select>
						</label>
						<div class="field-row">
							<Input label="SKU" bind:value={variantForm.sku} name="variant-sku" required placeholder="TEE-BLK-M" />
							<label class="select-field">
								<span class="mono muted">Size</span>
								<select bind:value={variantForm.size}>
									{#each SIZES as size (size)}<option value={size}>{size}</option>{/each}
								</select>
							</label>
						</div>
						<div class="field-row">
							<Input label="Color" bind:value={variantForm.color} name="variant-color" required placeholder="Black" />
							<Input label="Stock" type="number" bind:value={variantForm.stock_quantity} name="variant-stock" required placeholder="0" />
						</div>
						<Button type="submit" variant="outline" loading={variantSaving} disabled={variantSaving}>
							Add variant
						</Button>
					</form>
				</div>

				<div class="list">
					<div class="list-head">
						<h2>Inventory</h2>
						<span class="mono muted">{inventory.length} records</span>
					</div>
					{#if inventory.length === 0}
						<div class="empty-note">No inventory products yet. Create one or sync a catalog piece.</div>
					{:else}
						{#each inventory as product (product.id)}
							<article class="product-row">
								<div class="product-main">
									<div>
										<h3>{product.name}</h3>
										<p class="mono muted">
											{formatPrice(product.price)} · {product.stock_quantity} in stock
										</p>
									</div>
									<Badge tone={product.stock_quantity <= 0 ? 'dark' : product.stock_quantity <= 5 ? 'accent' : 'ok'}>
										{product.stock_quantity <= 0 ? 'Out' : product.stock_quantity <= 5 ? 'Low' : 'OK'}
									</Badge>
								</div>
								<div class="stock-row">
									<input
										type="number"
										bind:value={deltas[product.id]}
										aria-label={`Stock delta for ${product.name}`}
									/>
									<Button size="sm" variant="outline" onclick={() => applyDelta(product)}>
										Apply delta
									</Button>
									<span class="mono muted">PATCH /products/{shortId(product.id, 6)}/stock</span>
								</div>
							</article>
						{/each}
					{/if}
				</div>
			</div>
		{/if}
	{/if}
</section>

<style>
	.stats {
		display: grid;
		grid-template-columns: repeat(4, 1fr);
		border-top: 1px solid var(--line);
		border-bottom: 1px solid var(--line);
		margin-bottom: 24px;
	}

	.stats > div {
		display: flex;
		flex-direction: column;
		gap: 2px;
		padding: 18px;
		border-right: 1px solid var(--line);
	}

	.stats > div:last-child {
		border-right: 0;
	}

	.stats strong {
		font-family: var(--font-display);
		font-size: 30px;
		line-height: 1;
	}

	.stats span:last-child {
		font-size: 11px;
		color: var(--muted);
	}

	.tabs {
		display: flex;
		gap: 8px;
		margin-bottom: 22px;
	}

	.tabs button {
		height: 38px;
		padding: 0 18px;
		border: 1px solid var(--line);
		background: transparent;
		font-family: var(--font-mono);
		font-size: 10px;
		letter-spacing: 0.14em;
		text-transform: uppercase;
		cursor: pointer;
	}

	.tabs button.active {
		background: var(--ink);
		color: var(--paper);
		border-color: var(--ink);
	}

	.grid {
		display: grid;
		grid-template-columns: 0.95fr 1.05fr;
		gap: clamp(20px, 3vw, 40px);
		align-items: start;
	}

	.stack-panels {
		display: flex;
		flex-direction: column;
		gap: 16px;
	}

	.form {
		display: flex;
		flex-direction: column;
		gap: 14px;
		background: var(--paper-2);
	}

	.panel-head {
		display: flex;
		align-items: baseline;
		justify-content: space-between;
		gap: 12px;
		margin-bottom: 4px;
	}

	.panel-head h2,
	.list-head h2 {
		font-size: 20px;
		font-weight: 600;
		letter-spacing: -0.02em;
	}

	.textarea-field,
	.select-field {
		display: flex;
		flex-direction: column;
		gap: 7px;
	}

	textarea,
	.select-field select {
		border: 1px solid var(--line);
		background: transparent;
		padding: 12px 14px;
		border-radius: var(--radius);
		outline: none;
	}

	textarea:focus,
	.select-field select:focus {
		border-color: var(--ink);
	}

	.variants {
		display: flex;
		flex-direction: column;
		gap: 8px;
		padding-top: 4px;
	}

	.variants-head {
		display: flex;
		align-items: center;
		justify-content: space-between;
	}

	.variant-row {
		display: grid;
		grid-template-columns: 1.2fr 0.6fr 1fr 0.8fr auto;
		gap: 6px;
		align-items: center;
	}

	.variant-row input,
	.variant-row select {
		height: 38px;
		border: 1px solid var(--line);
		background: transparent;
		padding: 0 8px;
		outline: none;
		border-radius: var(--radius);
		min-width: 0;
	}

	.mini {
		border: 0;
		background: transparent;
		font-family: var(--font-mono);
		font-size: 10px;
		letter-spacing: 0.1em;
		text-transform: uppercase;
		cursor: pointer;
		color: var(--muted);
		padding: 4px;
	}

	.mini:hover {
		color: var(--ink);
	}

	.mini.danger:hover {
		color: var(--accent);
	}

	.list {
		display: flex;
		flex-direction: column;
		border: 1px solid var(--line);
	}

	.list-head {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 12px;
		padding: 16px 18px;
		border-bottom: 1px solid var(--line);
		background: var(--paper-2);
	}

	.product-row {
		display: flex;
		flex-direction: column;
		gap: 10px;
		padding: 16px 18px;
		border-bottom: 1px solid var(--line);
	}

	.product-row:last-child {
		border-bottom: 0;
	}

	.product-main {
		display: flex;
		align-items: flex-start;
		justify-content: space-between;
		gap: 12px;
	}

	.product-main h3 {
		font-size: 14px;
		font-weight: 600;
	}

	.product-main p {
		margin-top: 3px;
		font-size: 9px;
	}

	.product-actions {
		display: flex;
		align-items: center;
		gap: 8px;
		flex-wrap: wrap;
		justify-content: flex-end;
	}

	.id {
		font-size: 9px;
	}

	.stock-row {
		display: flex;
		align-items: center;
		gap: 8px;
		flex-wrap: wrap;
	}

	.stock-row input {
		width: 70px;
		height: 34px;
		border: 1px solid var(--line);
		background: transparent;
		padding: 0 8px;
		outline: none;
	}

	.stock-row .mono {
		font-size: 8px;
	}

	.empty-note {
		padding: 22px 18px;
		color: var(--muted);
		font-size: 13px;
	}

	.form-actions {
		display: flex;
		align-items: center;
		gap: 10px;
	}

	@media (max-width: 1000px) {
		.grid {
			grid-template-columns: 1fr;
		}

		.stats {
			grid-template-columns: repeat(2, 1fr);
		}

		.stats > div:nth-child(2) {
			border-right: 0;
		}
	}

	@media (max-width: 560px) {
		.variant-row {
			grid-template-columns: 1fr 1fr;
		}
	}
</style>
