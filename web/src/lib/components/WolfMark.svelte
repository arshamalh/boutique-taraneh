<script lang="ts">
	// A geometric (low-poly) wolf head, after the shop's logo. Drop the
	// original artwork in static/ and swap it in here if you prefer.
	let { size = 40, badge = false }: { size?: number; badge?: boolean } = $props();
</script>

<svg width={size} height={size} viewBox="0 0 100 100" aria-hidden="true" class:badge>
	{#if badge}<circle cx="50" cy="50" r="49" fill="var(--accent)" stroke="var(--ink)" stroke-width="2" />{/if}
	<g transform={badge ? 'translate(18 14) scale(0.64)' : ''}>
		<polygon
			fill="var(--ink)"
			points="24,6 38,30 50,27 62,30 76,6 81,36 87,53 72,70 60,86 50,95 40,86 28,70 13,53 19,36"
		/>
		<g fill="none" stroke="#6b6358" stroke-width="0.9" stroke-linejoin="round">
			<polyline points="24,6 31,33 38,30" />
			<polyline points="76,6 69,33 62,30" />
			<polyline points="19,36 31,33 50,27 69,33 81,36" />
			<polyline points="13,53 31,33 41,50 50,27 59,50 69,33 87,53" />
			<polyline points="13,53 41,50 28,70 41,50 50,62 59,50 72,70 59,50 87,53" />
			<polyline points="28,70 50,62 72,70" />
			<polyline points="40,86 50,62 60,86" />
			<polyline points="40,86 50,80 60,86" />
		</g>
		<polygon fill="var(--paper)" points="36,48 44,50 39,53" />
		<polygon fill="var(--paper)" points="64,48 56,50 61,53" />
		<polygon fill="#6b6358" points="45,78 55,78 50,84" />
	</g>
</svg>

<style>
	svg {
		display: block;
		flex: none;
	}
</style>
