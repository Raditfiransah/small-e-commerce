<script lang="ts">
	import type { FullAutoFill } from 'svelte/elements';

	let {
		label,
		value = $bindable(''),
		type = 'text',
		placeholder = '',
		hint = '',
		error = '',
		required = false,
		disabled = false,
		name = '',
		autocomplete = 'off',
		min,
		max,
		step
	}: {
		label: string;
		value?: string | number;
		type?: string;
		placeholder?: string;
		hint?: string;
		error?: string;
		required?: boolean;
		disabled?: boolean;
		name?: string;
		autocomplete?: FullAutoFill;
		min?: string | number;
		max?: string | number;
		step?: string | number;
	} = $props();

	const id = $derived(`field-${name || label.toLowerCase().replace(/[^a-z0-9]+/g, '-')}`);
</script>

<div class="field" data-error={error ? 'true' : 'false'}>
	<label for={id}>{label}{#if required}<span class="req">*</span>{/if}</label>
	<input
		{id}
		{name}
		{type}
		{placeholder}
		{required}
		{disabled}
		{autocomplete}
		{min}
		{max}
		{step}
		bind:value
	/>
	{#if error}
		<p class="msg error">{error}</p>
	{:else if hint}
		<p class="msg">{hint}</p>
	{/if}
</div>

<style>
	.field {
		display: flex;
		flex-direction: column;
		gap: 7px;
	}

	label {
		font-family: var(--font-mono);
		font-size: 10px;
		letter-spacing: 0.14em;
		text-transform: uppercase;
		color: var(--muted);
	}

	.req {
		color: var(--accent);
		margin-left: 3px;
	}

	input {
		width: 100%;
		height: 48px;
		padding: 0 14px;
		border: 1px solid var(--line);
		border-radius: var(--radius);
		background: transparent;
		outline: none;
		transition:
			border-color 0.2s ease,
			background 0.2s ease;
	}

	input:focus {
		border-color: var(--ink);
		background: rgba(255, 255, 255, 0.35);
	}

	input:disabled {
		opacity: 0.55;
	}

	.field[data-error='true'] input {
		border-color: var(--accent);
	}

	.msg {
		font-size: 12px;
		color: var(--muted);
	}

	.msg.error {
		color: var(--accent);
	}
</style>
