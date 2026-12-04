<script lang="ts">
	import { toasts } from '#lib/stores/toast.svelte.ts';
</script>

<div class="toasts" aria-live="polite">
	{#each toasts.items as toast (toast.id)}
		<button class="toast" data-tone={toast.tone} onclick={() => toasts.dismiss(toast.id)}>
			<span class="mark" aria-hidden="true">
				{toast.tone === 'success' ? '✓' : toast.tone === 'error' ? '!' : 'i'}
			</span>
			<span>{toast.message}</span>
		</button>
	{/each}
</div>

<style>
	.toasts {
		position: fixed;
		right: 16px;
		bottom: 16px;
		z-index: 200;
		display: flex;
		flex-direction: column;
		gap: 8px;
		width: min(380px, calc(100vw - 32px));
	}

	.toast {
		display: flex;
		align-items: flex-start;
		gap: 10px;
		width: 100%;
		text-align: left;
		padding: 13px 14px;
		border: 1px solid var(--line);
		background: var(--paper);
		color: var(--ink);
		box-shadow: 0 12px 30px rgba(0, 0, 0, 0.12);
		cursor: pointer;
		font-size: 13px;
		animation: slide-in 0.25s ease both;
	}

	.toast[data-tone='success'] {
		border-left: 3px solid var(--ok);
	}

	.toast[data-tone='error'] {
		border-left: 3px solid var(--accent);
	}

	.toast[data-tone='info'] {
		border-left: 3px solid var(--ink);
	}

	.mark {
		width: 18px;
		height: 18px;
		display: inline-flex;
		align-items: center;
		justify-content: center;
		border-radius: 50%;
		background: var(--paper-2);
		font-family: var(--font-mono);
		font-size: 10px;
		flex-shrink: 0;
	}

	@keyframes slide-in {
		from {
			opacity: 0;
			transform: translateY(8px);
		}
		to {
			opacity: 1;
			transform: translateY(0);
		}
	}
</style>
