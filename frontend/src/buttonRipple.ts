function startRipple(button: HTMLButtonElement, point?: PointerEvent) {
  const { clientWidth: width, clientHeight: height } = button;
  const bounds = point && button.getBoundingClientRect();
  const x = point && bounds ? Math.max(0, Math.min(width, point.clientX - bounds.left - button.clientLeft)) : width / 2;
  const y = point && bounds ? Math.max(0, Math.min(height, point.clientY - bounds.top - button.clientTop)) : height / 2;
  const radius = Math.hypot(Math.max(x, width - x), Math.max(y, height - y));

  const layer = document.createElement('span');
  layer.className = 'button-ripple';
  layer.setAttribute('aria-hidden', 'true');
  button.append(layer);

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

  function getButton(event: Event) {
    if (motion.matches || !(event.target instanceof Element)) return;
    const button = event.target.closest('button');
    if (button && !button.closest(':disabled, [aria-disabled="true"], [inert]')) return button;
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
    const button = getButton(event);
    if (!button) return;
    pressed.get(event.pointerId)?.(true);
    pressed.set(event.pointerId, startRipple(button, event));
  }, capture);

  root.addEventListener('click', (event) => {
    if (event.detail !== 0) return;
    const button = getButton(event);
    if (button) startRipple(button)();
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
