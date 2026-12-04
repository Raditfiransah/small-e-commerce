import type {
	CatalogProduct,
	CatalogVariant,
	InventoryProduct,
	InventoryVariant
} from '#lib/types.ts';

export interface ShopVariant extends CatalogVariant {
	inventoryId: string | null;
	stock: number;
}

export interface ShopProduct extends Omit<CatalogProduct, 'variants'> {
	stock: number;
	inventoryId: string | null;
	variants: ShopVariant[];
}

export interface ProductIndex {
	byId: Map<string, ShopProduct>;
	byInventoryId: Map<string, ShopProduct>;
}

function normalize(value: string): string {
	return value.toLowerCase().replace(/\s+/g, ' ').trim();
}

function cleanList(value: string[] | null | undefined): string[] {
	return Array.isArray(value) ? value.filter(Boolean) : [];
}

function matchVariant(
	catalogVariant: CatalogVariant,
	inventoryVariants: InventoryVariant[]
): InventoryVariant | undefined {
	return (
		inventoryVariants.find(
			(item) => item.catalog_variant_id && item.catalog_variant_id === catalogVariant.id
		) ??
		inventoryVariants.find((item) => item.sku === catalogVariant.sku) ??
		inventoryVariants.find(
			(item) => item.size === catalogVariant.size && item.color === catalogVariant.color
		)
	);
}

export function mergeProducts(
	catalog: CatalogProduct[],
	inventory: InventoryProduct[]
): ShopProduct[] {
	const inventoryById = new Map(inventory.map((item) => [item.id, item]));
	const inventoryByName = new Map(inventory.map((item) => [normalize(item.name), item]));
	const inventoryByCatalogId = new Map(
		inventory
			.filter((item) => item.catalog_product_id)
			.map((item) => [item.catalog_product_id as string, item])
	);

	return catalog.map((product) => {
		const match =
			inventoryByCatalogId.get(product.id) ??
			inventoryById.get(product.id) ??
			inventoryByName.get(normalize(product.name)) ??
			null;
		const inventoryVariants = match?.variants ?? [];

		const variants = Array.isArray(product.variants)
			? product.variants.map((variant) => {
					const inventoryVariant = matchVariant(variant, inventoryVariants);
					return {
						...variant,
						images: cleanList(variant.images),
						price:
							Number(variant.price) ||
							Number(inventoryVariant?.price) ||
							Number(product.price) ||
							0,
						inventoryId: inventoryVariant?.id ?? null,
						stock: inventoryVariant?.stock_quantity ?? 0
					};
				})
			: [];

		const stock = variants.length
			? variants.reduce((total, variant) => total + variant.stock, 0)
			: (match?.stock_quantity ?? 0);

		return {
			...product,
			description: product.description ?? '',
			material: product.material ?? '',
			brand: product.brand ?? '',
			categories: cleanList(product.categories),
			collections: cleanList(product.collections),
			tags: cleanList(product.tags),
			images: cleanList(product.images),
			price: Number(product.price) || 0,
			variants,
			stock,
			inventoryId: match?.id ?? null
		};
	});
}

export function indexProducts(products: ShopProduct[]): ProductIndex {
	const byId = new Map<string, ShopProduct>();
	const byInventoryId = new Map<string, ShopProduct>();

	for (const product of products) {
		byId.set(product.id, product);
		if (product.inventoryId) byInventoryId.set(product.inventoryId, product);
	}

	return { byId, byInventoryId };
}

export function resolveProduct(index: ProductIndex, id: string): ShopProduct | undefined {
	return index.byId.get(id) ?? index.byInventoryId.get(id);
}

export function orderProductId(product: ShopProduct): string {
	return product.inventoryId ?? product.id;
}

export function orderVariantId(variant: ShopVariant | undefined | null): string | undefined {
	return variant?.inventoryId ?? undefined;
}

export function productCategories(products: ShopProduct[]): string[] {
	const seen = new Set<string>();
	for (const product of products) {
		for (const category of product.categories) seen.add(category);
	}
	return [...seen].sort((a, b) => a.localeCompare(b));
}

export function isLowStock(product: ShopProduct): boolean {
	return product.stock > 0 && product.stock <= 5;
}

export function isSoldOut(product: ShopProduct): boolean {
	return product.stock <= 0;
}
