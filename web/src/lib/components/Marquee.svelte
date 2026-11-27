<script lang="ts">
	import type { Snippet } from 'svelte';

	// The track holds the content 4 times and slides by exactly half, so it
	// loops without a seam. It is laid out LTR on purpose: in an RTL parent an
	// overflowing track is pinned to the right edge and the loop leaves a gap.
	let {
		children,
		reverse = false,
		duration = 40,
		gap = 14,
		label
	}: { children: Snippet; reverse?: boolean; duration?: number; gap?: number; label?: string } = $props();
</script>

<div class="marquee" dir="ltr" role={label ? 'region' : undefined} aria-label={label} style="--gap: {gap}px; --dur: {duration}s">
	<div class="track" class:reverse>
		{#each [0, 1, 2, 3] as i (i)}
			<div class="group" aria-hidden={i > 0 || undefined} inert={i > 0}>{@render children()}</div>
		{/each}
	</div>
</div>

<style>
	.marquee {
		overflow: hidden;
	}
	.track {
		display: flex;
		width: max-content;
		animation: slide var(--dur) linear infinite;
	}
	.track.reverse {
		animation-name: slide-back;
	}
	.marquee:hover .track,
	.marquee:focus-within .track {
		animation-play-state: paused;
	}
	.group {
		display: flex;
		flex: none;
		align-items: center;
		gap: var(--gap);
		padding-right: var(--gap);
		white-space: nowrap;
	}
	.group > :global(*) {
		flex: none;
	}
	@keyframes slide {
		to {
			transform: translateX(-50%);
		}
	}
	@keyframes slide-back {
		from {
			transform: translateX(-50%);
		}
		to {
			transform: translateX(0);
		}
	}
</style>
