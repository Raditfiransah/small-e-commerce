<script lang="ts">
	let {
		value = $bindable(1),
		min = 1,
		max = 99,
		disabled = false,
		onchange
	}: {
		value?: number;
		min?: number;
		max?: number;
		disabled?: boolean;
		onchange?: (value: number) => void;
	} = $props();

	function commit(next: number) {
		const clamped = Math.min(max, Math.max(min, Number.isFinite(next) ? next : min));
		value = clamped;
		onchange?.(clamped);
	}
</script>

<div class="stepper" class:disabled>
	<button type="button" aria-label="Decrease quantity" {disabled} onclick={() => commit(value - 1)}>
		−
	</button>
	<input
		type="number"
		{min}
		{max}
		{disabled}
		bind:value
		onchange={() => commit(value)}
		aria-label="Quantity"
	/>
	<button type="button" aria-label="Increase quantity" {disabled} onclick={() => commit(value + 1)}>
		+
	</button>
</div>

<style>
	.stepper {
		display: inline-flex;
		align-items: center;
		border: 1px solid var(--line);
		border-radius: var(--radius);
		height: 46px;
		background: transparent;
	}

	button {
		width: 42px;
		height: 100%;
		border: 0;
		background: transparent;
		cursor: pointer;
		font-size: 17px;
		line-height: 1;
	}

	button:hover:not(:disabled) {
		background: var(--paper-2);
	}

	button:disabled {
		opacity: 0.35;
		cursor: not-allowed;
	}

	input {
		width: 46px;
		height: 100%;
		border: 0;
		border-left: 1px solid var(--line);
		border-right: 1px solid var(--line);
		background: transparent;
		text-align: center;
		font-family: var(--font-mono);
		font-size: 12px;
		-moz-appearance: textfield;
		appearance: textfield;
	}

	input::-webkit-outer-spin-button,
	input::-webkit-inner-spin-button {
		-webkit-appearance: none;
		margin: 0;
	}

	input:focus {
		outline: none;
		background: var(--paper-2);
	}

	.stepper.disabled {
		opacity: 0.5;
	}
</style>
