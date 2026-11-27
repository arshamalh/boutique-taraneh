<script lang="ts">
	import { page } from '$app/state';
</script>

<section class="container">
	<h1>{page.status === 404 ? 'این صفحه پیدا نشد' : 'مشکلی پیش آمد'}</h1>
	<p class="muted">{page.error?.message}</p>
	<a class="btn ghost" href="/">بازگشت به صفحه اصلی</a>
</section>

<style>
	section {
		padding: 120px var(--gutter);
		display: grid;
		gap: 16px;
		justify-items: start;
	}
	h1 {
		font-size: 32px;
	}
</style>
