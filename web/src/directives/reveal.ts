import type { Directive } from "vue";

type RevealElement = HTMLElement & {
  __revealObserver?: IntersectionObserver;
};

/**
 * SSG-safe scroll reveal directive.
 * Server-rendered HTML stays visible; on the client, below-the-fold elements
 * smoothly fade and lift into view once as they enter the viewport.
 */
export const vReveal: Directive<RevealElement, number | undefined> = {
  getSSRProps() {
    return {};
  },
  mounted(el, binding) {
    if (typeof window === "undefined") return;
    if (window.matchMedia("(prefers-reduced-motion: reduce)").matches) return;

    const delay = typeof binding.value === "number" ? binding.value : 0;
    if (delay > 0) {
      el.style.setProperty("--reveal-delay", `${delay}ms`);
    }

    // Keep elements already visible on initial load from flashing.
    const rect = el.getBoundingClientRect();
    if (rect.top < window.innerHeight * 0.96) {
      return;
    }

    el.classList.add("reveal-pending");

    const observer = new IntersectionObserver(
      (entries) => {
        for (const entry of entries) {
          if (entry.isIntersecting) {
            el.classList.add("reveal-visible");
            el.classList.remove("reveal-pending");
            observer.disconnect();
            delete el.__revealObserver;
          }
        }
      },
      {
        threshold: 0.08,
        rootMargin: "0px 0px -24px 0px",
      },
    );

    el.__revealObserver = observer;
    observer.observe(el);
  },
  unmounted(el) {
    el.__revealObserver?.disconnect();
    delete el.__revealObserver;
  },
};
