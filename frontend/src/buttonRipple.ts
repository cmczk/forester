function startRipple(trigger: HTMLElement, point?: PointerEvent) {
  const innerSurface = trigger.querySelector<HTMLElement>(':scope > [data-ripple-surface]');
  const surface = innerSurface ?? (trigger.hasAttribute('data-ripple-parent') ? trigger.parentElement ?? trigger : trigger);
  const { clientWidth: width, clientHeight: height } = surface;
  const bounds = surface.getBoundingClientRect();
  const originBounds = innerSurface ? bounds : trigger.getBoundingClientRect();
  const clientX = point?.clientX ?? originBounds.left + originBounds.width / 2;
  const clientY = point?.clientY ?? originBounds.top + originBounds.height / 2;
  const x = Math.max(0, Math.min(width, clientX - bounds.left - surface.clientLeft));
  const y = Math.max(0, Math.min(height, clientY - bounds.top - surface.clientTop));
  const radius = Math.hypot(Math.max(x, width - x), Math.max(y, height - y));

  const layer = document.createElement('span');
  layer.className = 'button-ripple';
  layer.setAttribute('aria-hidden', 'true');
  surface.append(layer);

  const center = `at ${x}px ${y}px`;
  const expansion = layer.animate([
    { clipPath: `circle(0px ${center})` },
    { clipPath: `circle(${radius}px ${center})` },
  ], { duration: 420, easing: 'cubic-bezier(.2, 0, 0, 1)', fill: 'both' });

  return (cancelled = false) => {
    const remove = () => {
      layer.remove();
      expansion.cancel();
    };
    if (cancelled) {
      remove();
      return;
    }
    const fade = layer.animate([{ opacity: 0 }], {
      delay: 70, duration: 230, easing: 'ease-out', fill: 'forwards',
    });
    void fade.finished.then(() => {
      remove();
      fade.cancel();
    });
  };
}

export function installButtonRipple(root: HTMLElement) {
  const motion = window.matchMedia('(prefers-reduced-motion: reduce)');
  const listeners = new AbortController();
  const capture = { capture: true, signal: listeners.signal };
  const pressed = new Map<number, ReturnType<typeof startRipple>>();

  function getTrigger(event: Event) {
    if (motion.matches || !(event.target instanceof Element)) return;
    const trigger = event.target.closest<HTMLElement>('button, summary[data-ripple]');
    if (trigger && !trigger.closest(':disabled, [aria-disabled="true"], [inert]')) return trigger;
  }

  function release(event: PointerEvent) {
    pressed.get(event.pointerId)?.(event.type === 'pointercancel');
    pressed.delete(event.pointerId);
  }

  function cancelPresses() {
    for (const finish of pressed.values()) finish(true);
    pressed.clear();
  }

  root.addEventListener('pointerdown', (event) => {
    if (event.button !== 0 || !event.isPrimary) return;
    const trigger = getTrigger(event);
    if (!trigger) return;
    pressed.get(event.pointerId)?.(true);
    pressed.set(event.pointerId, startRipple(trigger, event));
  }, capture);

  root.addEventListener('click', (event) => {
    if (event.detail !== 0) return;
    const trigger = getTrigger(event);
    if (trigger) startRipple(trigger)();
  }, capture);

  window.addEventListener('pointerup', release, capture);
  window.addEventListener('pointercancel', release, capture);
  window.addEventListener('blur', cancelPresses, { signal: listeners.signal });
  root.addEventListener('dragstart', cancelPresses, capture);
  motion.addEventListener('change', cancelPresses, capture);

  return () => {
    listeners.abort();
    cancelPresses();
  };
}
