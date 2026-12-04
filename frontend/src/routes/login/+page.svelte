<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { onMount } from 'svelte';
	import Button from '#lib/components/Button.svelte';
	import Input from '#lib/components/Input.svelte';
	import { auth } from '#lib/stores/auth.svelte.ts';
	import { toasts } from '#lib/stores/toast.svelte.ts';
	import { errorMessage } from '#lib/services.ts';

	let email = $state('');
	let password = $state('');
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
		loading = true;
		try {
			await auth.login(email.trim(), password);
			toasts.success('Welcome back.');
			goto(redirect);
		} catch (err) {
			error = errorMessage(err, 'Unable to log in.');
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
	<title>Log in — FORM</title>
</svelte:head>

<section class="auth">
	<div class="panel">
		<div class="panel-inner">
			<p class="eyebrow light">Members</p>
			<h1 class="display">Welcome<br />back.</h1>
			<p>
				Your cart, orders, and drop access live behind this door. No passwords stored in the
				browser — just a token.
			</p>
			<div class="panel-foot">
				<span class="mono">FORM / SS26</span>
				<span class="mono">Jakarta — Worldwide</span>
			</div>
		</div>
	</div>

	<div class="form-side">
		<div class="form-inner">
			<p class="eyebrow">Log in</p>
			<h2 class="display">Your account</h2>

			{#if error}
				<div class="notice" data-tone="error">{error}</div>
			{/if}

			<form onsubmit={submit}>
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
					placeholder="••••••••"
					required
					autocomplete="current-password"
				/>
				<Button type="submit" size="lg" block loading={loading} disabled={loading}>
					Log in
				</Button>
			</form>

			<p class="switch">
				No account yet?
				<a href={`/register?redirect=${encodeURIComponent(redirect)}`}>Create one</a>
			</p>
			<p class="hint">
				The storefront uses the backend at <code>localhost:8080</code>. Start the stack before
				logging in.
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
		align-items: stretch;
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

	.hint {
		font-size: 11px;
		color: var(--muted);
	}

	code {
		font-family: var(--font-mono);
		font-size: 10px;
		background: var(--paper-2);
		padding: 2px 5px;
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
