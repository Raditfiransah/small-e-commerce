<script lang="ts">
	import { auth } from '#lib/stores/auth.svelte.ts';
	import { toasts } from '#lib/stores/toast.svelte.ts';
	import Button from './Button.svelte';

	let email = $state('');

	function subscribe(event: SubmitEvent) {
		event.preventDefault();
		if (!email.trim()) return;
		toasts.success('You are on the list. Watch your inbox.');
		email = '';
	}
</script>

<footer class="footer">
	<div class="container">
		<div class="top">
			<div class="brand">
				<p class="eyebrow">Independent label — est. 2026</p>
				<p class="statement">
					Heavy fabrics. Sharp cuts. Small runs. Built to be worn hard, not saved for later.
				</p>
			</div>
			<form class="newsletter" onsubmit={subscribe}>
				<label for="newsletter-email" class="mono">Join the list</label>
				<div class="input-row">
					<input
						id="newsletter-email"
						type="email"
						placeholder="Email address"
						bind:value={email}
						required
					/>
					<Button type="submit" variant="invert" size="sm">Sign up</Button>
				</div>
				<p class="fine">Drop alerts, restocks, and nothing else.</p>
			</form>
		</div>

		<div class="columns">
			<div>
				<p class="col-title mono">Shop</p>
				<a href="/shop">All pieces</a>
				<a href="/shop?category=Outerwear">Outerwear</a>
				<a href="/shop?category=Tees">Tees</a>
				<a href="/shop?category=Pants">Pants</a>
			</div>
			<div>
				<p class="col-title mono">Account</p>
				{#if auth.isAuthenticated}
					<a href="/account">Profile</a>
					<a href="/orders">Orders</a>
					{#if auth.isAdmin}<a href="/admin">Admin</a>{/if}
					{#if auth.isAdmin}<a href="/notifications">Notifications</a>{/if}
				{:else}
					<a href="/login">Log in</a>
					<a href="/register">Create account</a>
				{/if}
			</div>
			<div>
				<p class="col-title mono">Info</p>
				<a href="/#collections">Collections</a>
				<a href="/cart">Cart</a>
				<a href="/#service">Shipping & returns</a>
			</div>
			<div>
				<p class="col-title mono">Contact</p>
				<a href="mailto:hello@form.store">hello@form.store</a>
				<span>Jakarta — Worldwide</span>
				<span>Mon–Fri, 09.00–17.00</span>
			</div>
		</div>

		<div class="wordmark" aria-hidden="true">FORM</div>

		<div class="bottom">
			<span class="mono">© 2026 FORM. All rights reserved.</span>
			<span class="mono">Terms / Privacy / Cookies</span>
		</div>
	</div>
</footer>

<style>
	.footer {
		background: var(--ink);
		color: var(--paper);
		padding-top: clamp(44px, 6vw, 80px);
		margin-top: clamp(56px, 8vw, 110px);
		overflow: hidden;
	}

	.top {
		display: grid;
		grid-template-columns: 1.4fr 1fr;
		gap: clamp(28px, 5vw, 80px);
		padding-bottom: clamp(32px, 5vw, 56px);
		border-bottom: 1px solid var(--line-dark);
	}

	.statement {
		margin-top: 18px;
		max-width: 34ch;
		font-size: clamp(18px, 2.2vw, 28px);
		line-height: 1.3;
		letter-spacing: -0.01em;
	}

	.newsletter {
		display: flex;
		flex-direction: column;
		gap: 10px;
		align-self: end;
	}

	.input-row {
		display: flex;
		gap: 8px;
		border-bottom: 1px solid var(--line-dark);
		padding-bottom: 10px;
	}

	input {
		flex: 1;
		min-width: 0;
		background: transparent;
		border: 0;
		color: var(--paper);
		outline: none;
		font-size: 14px;
	}

	input::placeholder {
		color: rgba(243, 240, 232, 0.45);
	}

	.fine {
		font-size: 11px;
		color: rgba(243, 240, 232, 0.45);
	}

	.columns {
		display: grid;
		grid-template-columns: repeat(4, 1fr);
		gap: 24px;
		padding-block: clamp(28px, 4vw, 48px);
		border-bottom: 1px solid var(--line-dark);
	}

	.columns > div {
		display: flex;
		flex-direction: column;
		gap: 8px;
	}

	.col-title {
		color: rgba(243, 240, 232, 0.5);
		margin-bottom: 4px;
	}

	.columns a,
	.columns span {
		font-size: 13px;
		color: rgba(243, 240, 232, 0.82);
	}

	.columns a:hover {
		color: var(--acid);
	}

	.wordmark {
		font-family: var(--font-display);
		font-size: clamp(90px, 27vw, 380px);
		line-height: 0.78;
		letter-spacing: -0.04em;
		text-align: center;
		margin-block: clamp(24px, 4vw, 48px) 0;
		color: var(--paper);
		user-select: none;
	}

	.bottom {
		display: flex;
		justify-content: space-between;
		gap: 16px;
		padding-block: 18px;
		border-top: 1px solid var(--line-dark);
		color: rgba(243, 240, 232, 0.5);
	}

	@media (max-width: 900px) {
		.top {
			grid-template-columns: 1fr;
		}

		.columns {
			grid-template-columns: repeat(2, 1fr);
		}

		.bottom {
			flex-direction: column;
		}
	}
</style>
