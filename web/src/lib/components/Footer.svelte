<script lang="ts">
	import { catalog } from '$lib/state.svelte';
</script>

<footer>
	<div class="container">
		<div class="grid glass">
			<div class="brand">
				<p class="name">بوتیک ترانه</p>
				<p class="muted">انواع پوشاک بچگانه، زنانه و مردانه با تنوع بالا.<br />ارسال از اراک به سراسر ایران.</p>
			</div>
			<div>
				<p class="label">فروشگاه</p>
				<ul>
					<li><a href="/shop">همه محصولات</a></li>
					{#each catalog.categories as c (c.id)}
						<li><a href="/shop/{c.slug}">{c.name}</a></li>
					{/each}
				</ul>
			</div>
			<div>
				<p class="label">همراه ما باشید</p>
				<ul>
					<li><a href="https://www.instagram.com/boutique_taranehh/" target="_blank" rel="noopener">اینستاگرام</a></li>
					<li><a href="https://www.threads.com/@boutique_taranehh" target="_blank" rel="noopener">تردز</a></li>
					<li><a href="https://epasazh.com/seller/boutiquetaranehh" target="_blank" rel="noopener">فروشگاه پاساژ</a></li>
				</ul>
			</div>
			<div>
				<p class="label">حساب کاربری</p>
				<ul>
					<li><a href="/account">ورود / ثبت‌نام</a></li>
					<li><a href="/account">سفارش‌های من</a></li>
				</ul>
			</div>
		</div>
		<p class="bottom muted">© بوتیک ترانه</p>
	</div>
</footer>

<style>
	footer {
		margin-top: 120px;
		padding: 0 0 28px;
		font-size: 14px;
	}
	.grid {
		display: grid;
		grid-template-columns: 2fr 1fr 1fr 1fr;
		gap: 32px;
		padding: clamp(28px, 4vw, 48px);
		border-radius: var(--r-lg);
	}
	.name {
		font-size: 22px;
		font-weight: 500;
		margin: 0 0 8px;
	}
	ul {
		list-style: none;
		padding: 0;
		margin: 10px 0 0;
		display: grid;
		gap: 6px;
	}
	a:hover {
		text-decoration: underline;
		text-underline-offset: 4px;
	}
	.label {
		margin: 0;
		color: #8c4f2e;
	}
	.bottom {
		margin: 20px 8px 0;
		font-size: 12px;
	}
	@media (max-width: 800px) {
		.grid {
			grid-template-columns: 1fr 1fr;
		}
		.brand {
			grid-column: 1 / -1;
		}
	}
</style>
