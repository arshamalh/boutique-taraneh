<script lang="ts">
	import { api, type Order, type Shipping } from '$lib/api';
	import { cart, session } from '$lib/state.svelte';
	import { faNum, toAsciiDigits, toman, variantLabel } from '$lib/format';
	import { provinces } from '$lib/provinces';
	import AuthForm from '$lib/components/AuthForm.svelte';

	let ship = $state<Shipping>({ recipient: '', phone: '', province: '', city: '', address: '', postal_code: '' });
	let note = $state('');
	let error = $state('');
	let busy = $state(false);
	let placed = $state<Order | null>(null);

	// prefill from the account
	$effect(() => {
		if (session.user) {
			if (!ship.recipient) ship.recipient = session.user.name;
			if (!ship.phone) ship.phone = session.user.phone;
		}
	});

	async function submit(e: SubmitEvent) {
		e.preventDefault();
		error = '';
		busy = true;
		try {
			placed = await api.createOrder(
				cart.lines.map((l) => ({ variant_id: l.variant_id, quantity: l.quantity })),
				{ ...ship, phone: toAsciiDigits(ship.phone), postal_code: toAsciiDigits(ship.postal_code) },
				note
			);
			cart.clear();
		} catch (err) {
			error = (err as Error).message;
		} finally {
			busy = false;
		}
	}
</script>

<svelte:head><title>ثبت سفارش — بوتیک ترانه</title></svelte:head>

<div class="container wrap">
	{#if placed}
		<div class="done">
			<h1>سفارش شما ثبت شد</h1>
			<p>شماره سفارش: <strong>#{faNum(placed.id)}</strong> · مبلغ: <strong>{toman(placed.total)}</strong></p>
			<p class="muted">
				پرداخت آنلاین به‌زودی فعال می‌شود. تا آن زمان برای نهایی کردن سفارش و پرداخت، شماره سفارش را در اینستاگرام برای
				<a class="link" href="https://www.instagram.com/boutique_taranehh/" target="_blank" rel="noopener">‎@boutique_taranehh</a> بفرستید.
			</p>
			<div class="actions">
				<a class="btn" href="/account">سفارش‌های من</a>
				<a class="btn ghost" href="/shop">ادامه خرید</a>
			</div>
		</div>
	{:else if cart.lines.length === 0}
		<div class="done">
			<h1>سبد خرید خالی است</h1>
			<a class="btn ghost" href="/shop">دیدن محصولات</a>
		</div>
	{:else}
		<h1>ثبت سفارش</h1>
		<div class="grid">
			<section>
				{#if !session.ready}
					<p class="muted">…</p>
				{:else if !session.user}
					<p class="muted">برای ثبت سفارش وارد شوید یا حساب بسازید؛ سبد خرید شما حفظ می‌شود.</p>
					<AuthForm />
				{:else}
					<form onsubmit={submit}>
						<h2>نشانی ارسال</h2>
						<div class="two">
							<label class="field"><span>نام گیرنده</span><input bind:value={ship.recipient} required autocomplete="name" /></label>
							<label class="field"><span>موبایل گیرنده</span><input bind:value={ship.phone} required inputmode="tel" class="ltr" /></label>
						</div>
						<div class="two">
							<label class="field">
								<span>استان</span>
								<select bind:value={ship.province} required>
									<option value="" disabled>انتخاب کنید</option>
									{#each provinces as p}<option>{p}</option>{/each}
								</select>
							</label>
							<label class="field"><span>شهر</span><input bind:value={ship.city} required /></label>
						</div>
						<label class="field"><span>نشانی کامل</span><textarea bind:value={ship.address} required rows="3"></textarea></label>
						<label class="field"><span>کد پستی (اختیاری)</span><input bind:value={ship.postal_code} inputmode="numeric" class="ltr" /></label>
						<label class="field"><span>توضیحات سفارش (اختیاری)</span><input bind:value={note} /></label>
						{#if error}<p class="error" role="alert">{error}</p>{/if}
						<button class="btn block" disabled={busy}>{busy ? 'در حال ثبت…' : 'ثبت سفارش'}</button>
						<p class="muted small">پرداخت آنلاین به‌زودی فعال می‌شود؛ پس از ثبت، برای پرداخت با شما هماهنگ می‌کنیم.</p>
					</form>
				{/if}
			</section>

			<aside class="summary">
				<h2>خلاصه سفارش</h2>
				<ul>
					{#each cart.lines as l (l.variant_id)}
						<li>
							<div class="thumb">{#if l.image}<img src={l.image} alt="" />{/if}</div>
							<div>
								<p>{l.name}</p>
								<p class="muted small">{variantLabel(l)}{variantLabel(l) ? ' · ' : ''}{faNum(l.quantity)} عدد</p>
							</div>
							<span class="small">{toman(l.price * l.quantity)}</span>
						</li>
					{/each}
				</ul>
				<div class="total"><span>جمع کل</span><strong>{toman(cart.total)}</strong></div>
			</aside>
		</div>
	{/if}
</div>

<style>
	.wrap {
		padding-top: 56px;
	}
	h1 {
		font-size: 34px;
		margin-bottom: 32px;
	}
	h2 {
		font-size: 20px;
		margin-bottom: 6px;
	}
	.grid {
		display: grid;
		grid-template-columns: 1.3fr 1fr;
		gap: clamp(24px, 5vw, 80px);
		align-items: start;
	}
	form {
		display: grid;
		gap: 16px;
	}
	.two {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: 16px;
	}
	input.ltr {
		text-align: right;
	}
	.summary {
		background: var(--paper-2);
		padding: 24px;
		position: sticky;
		top: calc(var(--header-h) + 24px);
	}
	.summary ul {
		list-style: none;
		padding: 0;
		margin: 12px 0;
	}
	.summary li {
		display: grid;
		grid-template-columns: 56px 1fr auto;
		gap: 12px;
		padding: 10px 0;
		border-bottom: 1px solid var(--line);
		align-items: center;
	}
	.summary p {
		margin: 0;
		font-size: 14px;
	}
	.thumb {
		aspect-ratio: 4 / 5;
		background: var(--paper);
		overflow: hidden;
	}
	.thumb img {
		width: 100%;
		height: 100%;
		object-fit: cover;
	}
	.small {
		font-size: 12px;
	}
	.total {
		display: flex;
		justify-content: space-between;
		padding-top: 8px;
	}
	.total strong {
		font-weight: 500;
	}
	.done {
		max-width: 560px;
		display: grid;
		gap: 12px;
		justify-items: start;
		padding: 40px 0;
	}
	.done h1 {
		margin: 0;
	}
	.done p {
		margin: 0;
	}
	.actions {
		display: flex;
		gap: 12px;
		margin-top: 12px;
	}
	@media (max-width: 860px) {
		.grid {
			grid-template-columns: 1fr;
		}
		.summary {
			position: static;
			order: -1;
		}
	}
	@media (max-width: 520px) {
		.two {
			grid-template-columns: 1fr;
		}
	}
</style>
