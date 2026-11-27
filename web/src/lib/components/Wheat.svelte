<script lang="ts">
	// A single wheat stalk, the shop's recurring prop, as a line ornament.
	// sway: seconds per swing (0 = still); stalks with different values drift out of phase.
	let { height = 80, tilt = 0, sway = 0 }: { height?: number; tilt?: number; sway?: number } = $props();
	const grains = [16, 26, 36, 46, 56];
</script>

<svg
	viewBox="0 0 24 100"
	{height}
	width={height * 0.24}
	class:sway={sway > 0}
	style="rotate: {tilt}deg; animation-duration: {sway || 5}s"
	aria-hidden="true"
>
	<g fill="none" stroke="var(--wheat)" stroke-width="1.1" stroke-linecap="round">
		<path d="M12 99 C12 70 12 40 12 8" />
		<ellipse cx="12" cy="7" rx="2.6" ry="5.2" />
		{#each grains as y}
			<ellipse cx="7.4" cy={y} rx="2.4" ry="5" transform="rotate(-28 7.4 {y})" />
			<ellipse cx="16.6" cy={y} rx="2.4" ry="5" transform="rotate(28 16.6 {y})" />
			<path d="M5.5 {y - 4} L2 {y - 13}" />
			<path d="M18.5 {y - 4} L22 {y - 13}" />
		{/each}
	</g>
</svg>
