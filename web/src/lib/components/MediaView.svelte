<script lang="ts">
	import type { Media } from '$lib/api';

	let {
		media,
		alt = '',
		autoplay = false,
		eager = false,
		poster = '',
		controls = false
	}: { media?: Media; alt?: string; autoplay?: boolean; eager?: boolean; poster?: string; controls?: boolean } = $props();
</script>

{#if !media}
	<div class="placeholder" aria-hidden="true"><span>ت</span></div>
{:else if media.kind === 'video'}
	<!-- svelte-ignore a11y_media_has_caption -->
	<video
		src={media.url}
		muted
		loop
		playsinline
		autoplay={autoplay}
		{controls}
		poster={media.poster_url || poster || undefined}
		preload={autoplay ? 'auto' : 'metadata'}
		aria-label={media.alt || alt}
	></video>
{:else}
	<img src={media.url} alt={media.alt || alt} loading={eager ? 'eager' : 'lazy'} decoding="async" />
{/if}

<style>
	img,
	video,
	.placeholder {
		width: 100%;
		height: 100%;
		object-fit: cover;
	}
	.placeholder {
		display: grid;
		place-items: center;
		background: linear-gradient(160deg, var(--paper-2), #e3dbcd);
	}
	.placeholder span {
		font-family: var(--font-display);
		font-size: 56px;
		color: rgba(22, 20, 18, 0.14);
	}
</style>
