export type ToastTone = 'success' | 'error' | 'info';

export interface ToastItem {
	id: number;
	message: string;
	tone: ToastTone;
}

class ToastStore {
	items = $state<ToastItem[]>([]);
	private nextId = 1;

	push(message: string, tone: ToastTone = 'info', duration = 3600): void {
		const id = this.nextId++;
		this.items.push({ id, message, tone });
		setTimeout(() => this.dismiss(id), duration);
	}

	success(message: string): void {
		this.push(message, 'success');
	}

	error(message: string): void {
		this.push(message, 'error', 5200);
	}

	info(message: string): void {
		this.push(message, 'info');
	}

	dismiss(id: number): void {
		this.items = this.items.filter((item) => item.id !== id);
	}
}

export const toasts = new ToastStore();
