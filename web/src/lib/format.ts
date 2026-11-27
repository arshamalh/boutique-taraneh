const nf = new Intl.NumberFormat('fa-IR');

export const toman = (n: number) => `${nf.format(n)} تومان`;
export const faNum = (n: number) => nf.format(n);

export const faDate = (iso: string) =>
	new Intl.DateTimeFormat('fa-IR-u-ca-persian', { year: 'numeric', month: 'long', day: 'numeric' }).format(new Date(iso));

export const orderStatusLabel: Record<string, string> = {
	pending_payment: 'در انتظار پرداخت',
	paid: 'پرداخت‌شده',
	shipped: 'ارسال‌شده',
	delivered: 'تحویل‌شده',
	cancelled: 'لغوشده'
};

/** Turns Persian/Arabic digits typed on a phone keyboard into ASCII. */
export const toAsciiDigits = (s: string) =>
	s.replace(/[۰-۹]/g, (d) => String(d.charCodeAt(0) - 0x06f0)).replace(/[٠-٩]/g, (d) => String(d.charCodeAt(0) - 0x0660));

export const variantLabel = (v: { size: string; color: string }) => [v.size, v.color].filter(Boolean).join(' / ');

// Swatch colours for the Persian colour names the shop uses; unknown names show as text.
const COLORS: Record<string, string> = {
	مشکی: '#1a1612',
	سفید: '#faf7f0',
	کرم: '#eadbc0',
	بژ: '#d8c3a0',
	قهوه‌ای: '#6b4630',
	موکا: '#7b5a45',
	طوسی: '#9a9690',
	خاکستری: '#8d8a86',
	سرمه‌ای: '#26304a',
	آبی: '#3f6db3',
	'آبی آسمانی': '#9ec3e0',
	فیروزه‌ای: '#3fa6a0',
	سبز: '#3d6b45',
	زیتونی: '#6b6b3a',
	قرمز: '#b3262a',
	زرشکی: '#6e1e2b',
	صورتی: '#e7b3c0',
	سرخابی: '#c2306b',
	بنفش: '#6a3d8a',
	یاسی: '#c7b2dc',
	بادمجانی: '#4b2140',
	زرد: '#e8c53a',
	نارنجی: '#e07b2f',
	خردلی: '#c9a227'
};
export const colorHex = (name: string): string | undefined => COLORS[name.trim()];
