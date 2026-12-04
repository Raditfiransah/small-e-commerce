import { api, ApiError } from '#lib/api.ts';
import { mergeProducts, type ShopProduct } from '#lib/products.ts';
import type {
	Cart,
	CatalogProduct,
	CreateCatalogProduct,
	CreateInventoryProduct,
	CreateInventoryVariant,
	CreateOrderItem,
	InventoryProduct,
	InventoryVariant,
	Notification,
	Order,
	OrderStatus,
	Payment,
	SyncInventoryProduct,
	User
} from '#lib/types.ts';

export function errorMessage(error: unknown, fallback = 'Something went wrong.'): string {
	if (error instanceof ApiError) return error.message;
	if (error instanceof Error && error.message) return error.message;
	return fallback;
}

export async function fetchCatalogProducts(limit = 200): Promise<CatalogProduct[]> {
	const products = await api.get<CatalogProduct[] | null>(
		`/catalog/products?limit=${limit}&offset=0`
	);
	return products ?? [];
}

export async function fetchInventoryProducts(limit = 200): Promise<InventoryProduct[]> {
	const products = await api.get<InventoryProduct[] | null>(`/products?limit=${limit}&offset=0`);
	return products ?? [];
}

export async function fetchShopProducts(): Promise<ShopProduct[]> {
	const [catalog, inventory] = await Promise.all([
		fetchCatalogProducts(),
		fetchInventoryProducts().catch(() => [] as InventoryProduct[])
	]);
	return mergeProducts(catalog, inventory);
}

export async function fetchShopProduct(id: string): Promise<ShopProduct | undefined> {
	const products = await fetchShopProducts();
	return products.find((product) => product.id === id || product.inventoryId === id);
}

export async function createCatalogProduct(
	payload: CreateCatalogProduct
): Promise<CatalogProduct> {
	return api.post<CatalogProduct>('/catalog/products', payload);
}

export async function updateCatalogProduct(
	id: string,
	payload: CreateCatalogProduct
): Promise<CatalogProduct> {
	return api.put<CatalogProduct>(`/catalog/products/${id}`, payload);
}

export async function createInventoryProduct(
	payload: CreateInventoryProduct
): Promise<InventoryProduct> {
	return api.post<InventoryProduct>('/products', payload);
}

export async function addInventoryVariant(
	productId: string,
	payload: CreateInventoryVariant
): Promise<InventoryVariant> {
	return api.post<InventoryVariant>(`/products/${productId}/variants`, payload);
}

export async function adjustProductStock(
	productId: string,
	delta: number
): Promise<InventoryProduct> {
	return api.patch<InventoryProduct>(`/products/${productId}/stock`, { quantity_delta: delta });
}

export async function adjustVariantStock(
	variantId: string,
	delta: number
): Promise<InventoryVariant> {
	return api.patch<InventoryVariant>(`/variants/${variantId}/stock`, {
		quantity_delta: delta
	});
}

export async function syncProductToInventory(product: CatalogProduct): Promise<InventoryProduct> {
	const payload: SyncInventoryProduct = {
		catalog_product_id: product.id,
		name: product.name,
		price: Number(product.price),
		variants: (product.variants ?? []).map((variant) => ({
			catalog_variant_id: variant.id,
			sku: variant.sku,
			size: variant.size,
			color: variant.color,
			price: variant.price == null ? null : Number(variant.price)
		}))
	};
	return api.post<InventoryProduct>('/products/sync', payload);
}

export async function fetchCart(customerId: string): Promise<Cart> {
	return api.get<Cart>(`/carts/${customerId}`);
}

export async function setCartItem(
	customerId: string,
	productId: string,
	variantId: string | undefined,
	quantity: number
): Promise<Cart> {
	return api.put<Cart>(`/carts/${customerId}/items/${productId}`, {
		product_id: productId,
		variant_id: variantId,
		quantity
	});
}

export async function clearCart(customerId: string): Promise<void> {
	await api.del<void>(`/carts/${customerId}`);
}

export async function createOrder(
	items: CreateOrderItem[],
	customerId?: string
): Promise<Order> {
	return api.post<Order>('/orders', {
		...(customerId ? { customer_id: customerId } : {}),
		items
	});
}

export async function fetchOrders(limit = 200): Promise<Order[]> {
	const orders = await api.get<Order[] | null>(`/orders?limit=${limit}&offset=0`);
	return orders ?? [];
}

export async function fetchOrder(id: string): Promise<Order> {
	return api.get<Order>(`/orders/${id}`);
}

export async function fetchOrderStatus(id: string): Promise<OrderStatus> {
	const response = await api.get<{ order_id: string; status: OrderStatus }>(`/orders/${id}/status`);
	return response.status;
}

export async function createPayment(
	orderId: string,
	amount?: number,
	currency = 'IDR'
): Promise<Payment> {
	return api.post<Payment>('/payments', {
		order_id: orderId,
		amount,
		currency,
		idempotency_key: `order-${orderId}`
	});
}

export async function fetchPaymentByOrder(orderId: string): Promise<Payment> {
	return api.get<Payment>(`/payments?order_id=${encodeURIComponent(orderId)}`);
}

export async function refundPayment(paymentId: string, restockItems = false): Promise<Payment> {
	return api.post<Payment>(`/payments/${paymentId}/refund`, { restock_items: restockItems });
}

export async function requestRefund(orderId: string, reason: string): Promise<Order> {
	return api.post<Order>(`/orders/${orderId}/refund-request`, { reason });
}

export async function cancelOrder(orderId: string): Promise<Order> {
	return api.post<Order>(`/orders/${orderId}/cancel`, {});
}

export async function markReturnReceived(orderId: string): Promise<Order> {
	return api.post<Order>(`/orders/${orderId}/return-received`, {});
}

export async function fetchNotifications(limit = 200): Promise<Notification[]> {
	const notifications = await api.get<Notification[] | null>(
		`/notifications?limit=${limit}&offset=0`
	);
	return notifications ?? [];
}

export async function fetchUser(id: string): Promise<User> {
	return api.get<User>(`/users/${id}`);
}
