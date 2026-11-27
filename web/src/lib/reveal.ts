// use:reveal={'r'} — the element slides in from the right (r), left (l), top (t),
// bottom (b) or comes into focus (blur) the first time it scrolls into view.
// Styles live in app.css ([data-reveal]).
export type From = 'r' | 'l' | 't' | 'b' | 'blur';

let io: IntersectionObserver | undefined;

function observer() {
	io ??= new IntersectionObserver(
		(entries) => {
			for (const e of entries) {
				if (!e.isIntersecting) continue;
				e.target.classList.add('in');
				io!.unobserve(e.target);
			}
		},
		{ rootMargin: '0px 0px -8% 0px' }
	);
	return io;
}

export function reveal(node: HTMLElement, opts: From | { from: From; delay?: number } = 'b') {
	const { from, delay = 0 } = typeof opts === 'string' ? { from: opts } : opts;
	node.dataset.reveal = from;
	if (delay) node.style.setProperty('--delay', `${delay}s`);
	observer().observe(node);
	return { destroy: () => io?.unobserve(node) };
}

/** Alternates up/down for items in a grid row. */
export const cardFrom = (i: number): From => (i % 2 ? 't' : 'b');
