export type Role = 'CUSTOMER' | 'ADMIN' | 'SUPER_ADMIN';

export interface TokenResponse {
	access_token: string;
	refresh_token: string;
	token_type: string;
	expires_in: number;
}

export interface User {
	id: string;
	email: string;
	name: string;
	role: Role;
	created_at: string;
}

export interface CatalogVariant {
	id: string;
	sku: string;
	size: string;
	color: string;
	price: number;
	images: string[];
	created_at: string;
}

export interface CatalogProduct {
	id: string;
	name: string;
	description: string;
	material: string;
	brand: string;
	categories: string[];
	collections: string[];
	tags: string[];
	images: string[];
	price: number;
	variants: CatalogVariant[];
	created_at: string;
}

export interface InventoryProduct {
	id: string;
	name: string;
	price: number;
	stock_quantity: number;
	unallocated_stock: number;
	catalog_product_id?: string;
	variants?: InventoryVariant[];
	created_at: string;
}

export interface InventoryVariant {
	id: string;
	product_id: string;
	sku: string;
	size: string;
	color: string;
	price: number | null;
	stock_quantity: number;
	catalog_variant_id?: string;
	archived_at?: string;
	created_at: string;
}

export interface CartItem {
	product_id: string;
	variant_id?: string;
	quantity: number;
}

export interface Cart {
	customer_id: string;
	items: CartItem[];
	updated_at: string;
}

export type OrderStatus =
	| 'PENDING'
	| 'STOCK_RESERVED'
	| 'COMPLETED'
	| 'FAILED'
	| 'REFUND_REQUESTED'
	| 'REFUNDED'
	| 'CANCELLED'
	| 'EXPIRED';

export interface OrderItem {
	product_id: string;
	variant_id?: string;
	quantity: number;
	unit_price: number;
}

export interface Order {
	id: string;
	customer_id: string;
	status: OrderStatus;
	subtotal_amount: number;
	shipping_amount: number;
	total_amount: number;
	currency: string;
	refund_reason?: string;
	refund_requested_at?: string;
	restock_on_refund: boolean;
	return_received_at?: string;
	cancel_reason?: string;
	cancelled_at?: string;
	expires_at: string;
	items: OrderItem[];
	created_at: string;
	updated_at: string;
}

export interface Payment {
	id: string;
	order_id: string;
	customer_id: string;
	amount: number;
	currency: string;
	status: 'PAID' | 'REFUNDED';
	restock_items: boolean;
	idempotency_key: string;
	created_at: string;
	updated_at: string;
}

export interface Notification {
	id: string;
	order_id: string;
	event_type: string;
	message: string;
	created_at: string;
}

export interface CreateOrderItem {
	product_id: string;
	variant_id?: string;
	quantity: number;
}

export interface CreateCatalogProduct {
	name: string;
	description: string;
	material: string;
	brand: string;
	categories: string[];
	collections: string[];
	tags: string[];
	images: string[];
	price: number;
	variants: {
		id?: string;
		sku: string;
		size: string;
		color: string;
		price: number;
		images: string[];
	}[];
}

export interface CreateInventoryProduct {
	name: string;
	price: number;
	stock_quantity: number;
	catalog_product_id?: string;
}

export interface CreateInventoryVariant {
	sku: string;
	size: string;
	color: string;
	price?: number;
	stock_quantity: number;
	catalog_variant_id?: string;
}

export interface SyncInventoryProduct {
	catalog_product_id: string;
	name: string;
	price: number;
	variants: {
		catalog_variant_id: string;
		sku: string;
		size: string;
		color: string;
		price: number | null;
	}[];
}
