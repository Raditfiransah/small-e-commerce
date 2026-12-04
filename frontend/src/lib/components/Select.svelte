<script lang="ts">
	let {
		label,
		value = $bindable(''),
		options,
		placeholder = '',
		hint = '',
		error = '',
		required = false,
		disabled = false,
		name = ''
	}: {
		label: string;
		value?: string;
		options: { value: string; label: string }[];
		placeholder?: string;
		hint?: string;
		error?: string;
		required?: boolean;
		disabled?: boolean;
		name?: string;
	} = $props();

	const id = $derived(`field-${name || label.toLowerCase().replace(/[^a-z0-9]+/g, '-')}`);
</script>

<div class="field" data-error={error ? 'true' : 'false'}>
	<label for={id}>{label}{#if required}<span class="req">*</span>{/if}</label>
	<div class="select-wrap">
		<select {id} {name} {required} {disabled} bind:value>
			{#if placeholder}<option value="" disabled>{placeholder}</option>{/if}
			{#each options as option (option.value)}
				<option value={option.value}>{option.label}</option>
			{/each}
		</select>
		<span class="chev" aria-hidden="true">↓</span>
	</div>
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

	.select-wrap {
		position: relative;
	}

	select {
		width: 100%;
		height: 48px;
		padding: 0 40px 0 14px;
		border: 1px solid var(--line);
		border-radius: var(--radius);
		background: transparent;
		outline: none;
		appearance: none;
		cursor: pointer;
	}

	select:focus {
		border-color: var(--ink);
	}

	.chev {
		position: absolute;
		right: 14px;
		top: 50%;
		transform: translateY(-50%);
		font-size: 13px;
		pointer-events: none;
		color: var(--muted);
	}

	.field[data-error='true'] select {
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
