import { clearCart, fetchCart, setCartItem } from '#lib/services.ts';
import type { Cart } from '#lib/types.ts';

class CartStore {
	cart = $state<Cart | null>(null);
	loading = $state(false);
	error = $state<string | null>(null);

	get count(): number {
		return this.cart?.items.reduce((total, item) => total + item.quantity, 0) ?? 0;
	}

	get items(): Cart['items'] {
		return this.cart?.items ?? [];
	}

	reset(): void {
		this.cart = null;
		this.error = null;
	}

	async load(customerId: string): Promise<void> {
		if (!customerId) return;
		this.loading = true;
		this.error = null;
		try {
			this.cart = await fetchCart(customerId);
		} catch (error) {
			this.error = error instanceof Error ? error.message : 'Unable to load cart.';
		} finally {
			this.loading = false;
		}
	}

	async setItem(
		customerId: string,
		productId: string,
		variantId: string | undefined,
		quantity: number
	): Promise<void> {
		this.cart = await setCartItem(customerId, productId, variantId, quantity);
	}

	async removeItem(customerId: string, productId: string, variantId?: string): Promise<void> {
		this.cart = await setCartItem(customerId, productId, variantId, 0);
	}

	async clear(customerId: string): Promise<void> {
		await clearCart(customerId);
		this.cart = { customer_id: customerId, items: [], updated_at: new Date().toISOString() };
	}
}

export const cart = new CartStore();
