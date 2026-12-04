<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { onMount } from 'svelte';
	import Button from '#lib/components/Button.svelte';
	import Input from '#lib/components/Input.svelte';
	import { auth } from '#lib/stores/auth.svelte.ts';
	import { toasts } from '#lib/stores/toast.svelte.ts';
	import { errorMessage } from '#lib/services.ts';

	let name = $state('');
	let email = $state('');
	let password = $state('');
	let confirm = $state('');
	let loading = $state(false);
	let error = $state('');

	const redirect = $derived.by(() => {
		const target = page.url.searchParams.get('redirect') ?? '/shop';
		return target.startsWith('/') ? target : '/shop';
	});

	async function submit(event: SubmitEvent) {
		event.preventDefault();
		if (loading) return;

		error = '';

		if (password.length < 8) {
			error = 'Password must be at least 8 characters.';
			return;
		}

		if (password !== confirm) {
			error = 'Passwords do not match.';
			return;
		}

		loading = true;
		try {
			await auth.register(name.trim(), email.trim(), password);
			toasts.success('Account created. You are in.');
			goto(redirect);
		} catch (err) {
			error = errorMessage(err, 'Unable to create account.');
		} finally {
			loading = false;
		}
	}

	onMount(async () => {
		await auth.init();
		if (auth.user) goto(redirect, { replaceState: true });
	});
</script>

<svelte:head>
	<title>Create account — FORM</title>
</svelte:head>

<section class="auth">
	<div class="panel">
		<div class="panel-inner">
			<p class="eyebrow light">Join the list</p>
			<h1 class="display">Get<br />inside.</h1>
			<p>
				Members see drops first, get restock alerts, and keep their cart synced across devices.
				One account, no noise.
			</p>
			<div class="panel-foot">
				<span class="mono">FORM / SS26</span>
				<span class="mono">Independent label</span>
			</div>
		</div>
	</div>

	<div class="form-side">
		<div class="form-inner">
			<p class="eyebrow">Create account</p>
			<h2 class="display">New member</h2>

			{#if error}
				<div class="notice" data-tone="error">{error}</div>
			{/if}

			<form onsubmit={submit}>
				<Input
					label="Full name"
					bind:value={name}
					name="name"
					placeholder="Your name"
					required
					autocomplete="name"
				/>
				<Input
					label="Email"
					type="email"
					bind:value={email}
					name="email"
					placeholder="you@email.com"
					required
					autocomplete="email"
				/>
				<Input
					label="Password"
					type="password"
					bind:value={password}
					name="password"
					placeholder="At least 8 characters"
					required
					autocomplete="new-password"
					hint="Minimum 8 characters."
				/>
				<Input
					label="Confirm password"
					type="password"
					bind:value={confirm}
					name="confirm"
					placeholder="Repeat password"
					required
					autocomplete="new-password"
				/>
				<Button type="submit" size="lg" block loading={loading} disabled={loading}>
					Create account
				</Button>
			</form>

			<p class="switch">
				Already a member?
				<a href={`/login?redirect=${encodeURIComponent(redirect)}`}>Log in</a>
			</p>
		</div>
	</div>
</section>

<style>
	.auth {
		display: grid;
		grid-template-columns: 1fr 1fr;
		min-height: calc(100vh - 100px);
	}

	.panel {
		background: var(--ink);
		color: var(--paper);
		display: flex;
	}

	.panel-inner {
		display: flex;
		flex-direction: column;
		justify-content: space-between;
		gap: 32px;
		padding: clamp(28px, 5vw, 72px);
		width: 100%;
	}

	.panel .eyebrow.light {
		color: rgba(243, 240, 232, 0.6);
	}

	.panel h1 {
		font-size: clamp(54px, 8vw, 118px);
		margin-block: 18px 22px;
	}

	.panel p {
		max-width: 38ch;
		color: rgba(243, 240, 232, 0.62);
	}

	.panel-foot {
		display: flex;
		justify-content: space-between;
		gap: 16px;
		padding-top: 20px;
		border-top: 1px solid var(--line-dark);
		color: rgba(243, 240, 232, 0.45);
	}

	.form-side {
		display: flex;
		align-items: center;
		justify-content: center;
		padding: clamp(28px, 5vw, 72px);
	}

	.form-inner {
		width: min(420px, 100%);
		display: flex;
		flex-direction: column;
		gap: 18px;
	}

	.form-inner h2 {
		font-size: clamp(32px, 4vw, 48px);
		margin-bottom: 4px;
	}

	form {
		display: flex;
		flex-direction: column;
		gap: 16px;
	}

	.switch {
		font-size: 13px;
		color: var(--muted);
	}

	.switch a {
		color: var(--ink);
		text-decoration: underline;
		text-underline-offset: 3px;
	}

	@media (max-width: 900px) {
		.auth {
			grid-template-columns: 1fr;
		}

		.panel {
			min-height: 280px;
		}

		.panel h1 {
			font-size: clamp(44px, 12vw, 72px);
		}
	}
</style>
