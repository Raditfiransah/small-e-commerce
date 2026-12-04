<script lang="ts">
	let {
		src,
		alt,
		seed = 0,
		ratio = '4 / 5',
		eager = false,
		class: className = ''
	}: {
		src?: string | null;
		alt: string;
		seed?: number;
		ratio?: string;
		eager?: boolean;
		class?: string;
	} = $props();

	const tones = ['#191919', '#2a2925', '#3a352c', '#4a4436', '#22261f', '#302c28'];
	let failed = $state(false);

	const tone = $derived(tones[Math.abs(seed) % tones.length]);
	const initials = $derived(
		alt
			.split(' ')
			.filter(Boolean)
			.slice(0, 2)
			.map((word) => word[0])
			.join('')
			.toUpperCase()
	);
	const showImage = $derived(Boolean(src) && !failed);

	$effect(() => {
		void src;
		failed = false;
	});
</script>

<div class="media {className}" style:aspect-ratio={ratio} style:--tone={tone}>
	{#if showImage}
		<img
			src={src ?? ''}
			{alt}
			loading={eager ? 'eager' : 'lazy'}
			onerror={() => (failed = true)}
		/>
	{:else}
		<div class="fallback" aria-label={alt}>
			<span class="initials">{initials || '—'}</span>
			<span class="tag">FORM / OBJECT</span>
		</div>
	{/if}
</div>

<style>
	.media {
		position: relative;
		width: 100%;
		overflow: hidden;
		background: var(--tone);
	}

	img {
		width: 100%;
		height: 100%;
		object-fit: cover;
		transition: transform 0.7s cubic-bezier(0.2, 0.7, 0.2, 1);
	}

	.media:hover img {
		transform: scale(1.035);
	}

	.fallback {
		position: absolute;
		inset: 0;
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
		gap: 14px;
		background:
			repeating-linear-gradient(
				135deg,
				rgba(255, 255, 255, 0.04) 0 1px,
				transparent 1px 9px
			),
			radial-gradient(circle at 30% 20%, rgba(255, 255, 255, 0.1), transparent 60%),
			var(--tone);
		color: rgba(243, 240, 232, 0.72);
	}

	.initials {
		font-family: var(--font-display);
		font-size: clamp(34px, 6vw, 74px);
		letter-spacing: -0.04em;
		line-height: 1;
	}

	.tag {
		font-family: var(--font-mono);
		font-size: 9px;
		letter-spacing: 0.2em;
		opacity: 0.6;
	}
</style>
