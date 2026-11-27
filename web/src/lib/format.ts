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
