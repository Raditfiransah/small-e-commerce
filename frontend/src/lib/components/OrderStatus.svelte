<script lang="ts">
	import Badge from './Badge.svelte';
	import type { OrderStatus } from '#lib/types.ts';

	let { status }: { status: OrderStatus } = $props();

	const tones = {
		PENDING: 'warn',
		STOCK_RESERVED: 'outline',
		COMPLETED: 'ok',
		FAILED: 'accent',
		REFUND_REQUESTED: 'warn',
		REFUNDED: 'muted',
		CANCELLED: 'muted',
		EXPIRED: 'accent'
	} as const;

	const labels = {
		PENDING: 'Pending',
		STOCK_RESERVED: 'Stock reserved',
		COMPLETED: 'Completed',
		FAILED: 'Failed',
		REFUND_REQUESTED: 'Refund requested',
		REFUNDED: 'Refunded',
		CANCELLED: 'Cancelled',
		EXPIRED: 'Expired'
	} as const;
</script>

<Badge tone={tones[status] ?? 'default'}>{labels[status] ?? status}</Badge>
