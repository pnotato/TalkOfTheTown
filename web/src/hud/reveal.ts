// The app's one big transition: what changed spreads out in a circle from the control that changed
// it, where the browser can.

/** The radius of a circle centred on (x, y) that just covers a width × height window. */
export function revealRadius(x: number, y: number, width: number, height: number): number {
  return Math.hypot(Math.max(x, width - x), Math.max(y, height - y));
}

/**
 * Makes `change` (which must have updated the page by the time it returns, or its promise settles)
 * and spreads the result out from the middle of `origin`, or of the window without one.
 */
export function revealFrom(origin: Element | null, change: () => void | Promise<void>) {
  if (!document.startViewTransition || matchMedia("(prefers-reduced-motion: reduce)").matches) {
    void change();
    return;
  }
  const box = origin?.getBoundingClientRect() ?? new DOMRect(0, 0, innerWidth, innerHeight);
  const x = box.left + box.width / 2;
  const y = box.top + box.height / 2;
  const radius = revealRadius(x, y, innerWidth, innerHeight);
  document
    .startViewTransition(change)
    .ready.then(() => {
      document.documentElement.animate(
        { clipPath: [`circle(0px at ${x}px ${y}px)`, `circle(${radius}px at ${x}px ${y}px)`] },
        {
          duration: 600,
          easing: "cubic-bezier(0.2, 0.8, 0.3, 1)",
          pseudoElement: "::view-transition-new(root)",
        },
      );
    })
    // A skipped transition (another one started, or the tab is hidden) has already made the change.
    .catch(() => {});
}
