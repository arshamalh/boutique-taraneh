<script lang="ts">
	import { goto } from '$app/navigation';
	import { cart } from '$lib/state.svelte';
	import { faNum, toman, variantLabel } from '$lib/format';

	function onKey(e: KeyboardEvent) {
		if (e.key === 'Escape') cart.open = false;
	}

	function checkout() {
		cart.open = false;
		goto('/checkout');
	}
</script>

<svelte:window onkeydown={onKey} />

{#if cart.open}
	<button class="scrim" aria-label="بستن سبد خرید" onclick={() => (cart.open = false)}></button>
	<aside class="drawer" aria-label="سبد خرید">
		<div class="head">
			<h2>سبد خرید {#if cart.count}<span class="muted">({faNum(cart.count)})</span>{/if}</h2>
			<button class="close" aria-label="بستن" onclick={() => (cart.open = false)}>✕</button>
		</div>

		{#if cart.lines.length === 0}
			<div class="empty">
				<p class="muted">سبد خرید شما خالی است.</p>
				<a href="/shop" class="btn ghost" onclick={() => (cart.open = false)}>دیدن محصولات</a>
			</div>
		{:else}
			<ul class="lines">
				{#each cart.lines as l (l.variant_id)}
					<li>
						<a href="/product/{l.slug}" class="thumb" onclick={() => (cart.open = false)}>
							{#if l.image}<img src={l.image} alt={l.name} />{/if}
						</a>
						<div class="info">
							<a href="/product/{l.slug}" onclick={() => (cart.open = false)}>{l.name}</a>
							{#if variantLabel(l)}<span class="muted small">{variantLabel(l)}</span>{/if}
							<div class="qty">
								<button aria-label="کم کردن" onclick={() => cart.setQuantity(l.variant_id, l.quantity - 1)}>−</button>
								<span>{faNum(l.quantity)}</span>
								<button aria-label="زیاد کردن" onclick={() => cart.setQuantity(l.variant_id, l.quantity + 1)}>+</button>
							</div>
						</div>
						<div class="end">
							<span class="small">{toman(l.price * l.quantity)}</span>
							<button class="remove link small" onclick={() => cart.remove(l.variant_id)}>حذف</button>
						</div>
					</li>
				{/each}
			</ul>
			<div class="foot">
				<div class="total"><span>جمع کل</span><strong>{toman(cart.total)}</strong></div>
				<p class="muted small">هزینه ارسال هنگام ثبت سفارش محاسبه می‌شود.</p>
				<button class="btn block" onclick={checkout}>ادامه و ثبت سفارش</button>
			</div>
		{/if}
	</aside>
{/if}

<style>
	.scrim {
		position: fixed;
		inset: 0;
		background: rgba(22, 20, 18, 0.35);
		border: 0;
		z-index: 60;
		animation: fade 0.25s;
	}
	.drawer {
		position: fixed;
		top: 0;
		bottom: 0;
		left: 0; /* RTL: opens from the left, away from the reading start */
		width: min(420px, 100vw);
		background: var(--paper);
		z-index: 61;
		display: flex;
		flex-direction: column;
		animation: slide 0.3s ease;
	}
	.head {
		display: flex;
		justify-content: space-between;
		align-items: center;
		padding: 20px 24px;
		border-bottom: 1px solid var(--line);
	}
	h2 {
		font-size: 20px;
	}
	.close {
		background: none;
		border: 0;
		font-size: 16px;
		cursor: pointer;
	}
	.empty {
		padding: 48px 24px;
		display: grid;
		gap: 16px;
		justify-items: start;
	}
	.lines {
		list-style: none;
		margin: 0;
		padding: 8px 24px;
		overflow-y: auto;
		flex: 1;
	}
	li {
		display: grid;
		grid-template-columns: 76px 1fr auto;
		gap: 14px;
		padding: 16px 0;
		border-bottom: 1px solid var(--line);
	}
	.thumb {
		aspect-ratio: 4 / 5;
		background: var(--paper-2);
		overflow: hidden;
	}
	.thumb img {
		width: 100%;
		height: 100%;
		object-fit: cover;
	}
	.info {
		display: grid;
		align-content: start;
		gap: 2px;
		font-size: 14px;
	}
	.qty {
		display: inline-flex;
		align-items: center;
		gap: 12px;
		margin-top: 8px;
		border: 1px solid var(--line);
		width: max-content;
	}
	.qty button {
		width: 30px;
		height: 30px;
		background: none;
		border: 0;
		cursor: pointer;
	}
	.end {
		display: grid;
		justify-items: end;
		align-content: space-between;
	}
	.remove {
		background: none;
		border: 0;
		border-bottom: 1px solid;
		cursor: pointer;
		color: var(--ink-2);
	}
	.small {
		font-size: 12px;
	}
	.foot {
		padding: 20px 24px 28px;
		border-top: 1px solid var(--line);
		display: grid;
		gap: 10px;
	}
	.total {
		display: flex;
		justify-content: space-between;
	}
	.total strong {
		font-weight: 500;
	}
	.foot p {
		margin: 0;
	}
	@keyframes slide {
		from {
			transform: translateX(-100%);
		}
	}
	@keyframes fade {
		from {
			opacity: 0;
		}
	}
</style>
