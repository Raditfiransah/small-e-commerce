# FORM — SvelteKit storefront

Storefront for the OrderFlow backend. SvelteKit 3, Svelte 5 runes, TypeScript, no CSS framework.

## Setup

```sh
npm install
cp .env.example .env
npm run dev
```

`VITE_API_URL` defaults to `http://localhost:8080/api/v1` (the API gateway). The backend must be running with CORS allowing `http://localhost:5173`.

## Scripts

```sh
npm run dev       # dev server
npm run check     # svelte-check + TypeScript
npm run build     # production build
npm run preview   # preview the build
```

## Structure

- `src/lib/api.ts` — fetch wrapper, token storage, automatic refresh on 401.
- `src/lib/services.ts` — one function per backend endpoint.
- `src/lib/products.ts` — merges catalog products with inventory stock by id then name.
- `src/lib/stores/` — runes-based auth, cart, and toast stores.
- `src/lib/components/` — reusable UI primitives and layout pieces.
- `src/routes/` — home, shop, product detail, cart, checkout, login, register, account, orders, order detail, notifications, admin dashboard, admin operations.

Imports use the `#lib/*` alias declared in `package.json`. SvelteKit 3 replaced the old `$lib` alias with Node subpath imports.

## Backend notes

- Catalog endpoints require a JWT. Guests see a sign-in gate on shop pages.
- Catalog and inventory are separate services with separate UUIDs. The frontend matches them by product id, then by normalized name. Orders use the inventory id when a match exists.
- Inventory has no list-variants endpoint, so stock is shown at product level and carts send only `product_id`.
- Order creation is asynchronous: `PENDING → PROCESSING → COMPLETED/FAILED`. The order detail page polls `/orders/:id/status` every 3 seconds until the status is final.
- Payments are recorded as `PAID` with currency `IDR` and idempotency key `order-<orderId>`. The payment record is cached in `localStorage` under `form.payments` because the backend has no payment lookup by order.
- There is no admin seed. Promote an account manually:

```sql
UPDATE user_db.users SET role = 'ADMIN' WHERE email = 'you@example.com';
```

Then sign out and back in so `/auth/validate` returns the new role.

## Admin flow

1. Open `/admin` for the dashboard. `ADMIN` and `SUPER_ADMIN` both see metrics, alerts, recent orders, and events.
2. Open `/admin/manage` for the control room.
3. Create a catalog piece with at least one variant (SKU + color).
4. Press **Sync to inventory** to create the matching inventory product and variants with zero stock.
5. Adjust stock with the delta field, or add variants directly in the inventory tab.
