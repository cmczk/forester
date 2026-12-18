export function nextSidebarRow(event: KeyboardEvent & { currentTarget: HTMLButtonElement }) {
  if (!['ArrowDown', 'ArrowUp', 'Home', 'End'].includes(event.key)) return;
  const rows = Array.from(event.currentTarget.closest('nav')?.querySelectorAll<HTMLButtonElement>('button.item-button') ?? []);
  const index = rows.indexOf(event.currentTarget);
  if (index < 0) return;

  event.preventDefault();
  switch (event.key) {
    case 'ArrowDown': return rows[(index + 1) % rows.length];
    case 'ArrowUp': return rows[(index + rows.length - 1) % rows.length];
    case 'Home': return rows[0];
    default: return rows[rows.length - 1];
  }
}
