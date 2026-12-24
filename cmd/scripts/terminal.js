// Listeners sit on the document because htmx swaps the body between pages, and this file runs once.
const links = () => {
  const found = new Map();
  for (const a of document.querySelectorAll('#header nav a, #projects + ul a:first-of-type')) {
    found.set(a.textContent.trim(), a);
  }
  return found;
};

document.addEventListener('submit', (event) => {
  if (event.target.id !== 'prompt') return;
  event.preventDefault();

  const input = event.target.elements.command;
  const answer = document.getElementById('answer');
  const names = links();
  const typed = input.value.trim();
  const name = typed.toLowerCase().replace(/^(cd|cat|open)\s+/, '');
  input.value = '';

  if (!typed) answer.textContent = '';
  else if (names.has(name)) {
    answer.textContent = `opening ${name}`;
    names.get(name).click();
  } else if (name === 'ls') answer.textContent = [...names.keys()].join('  ');
  else if (name === 'help') answer.textContent = 'ls lists the pages. A name opens its page. Tab completes a name.';
  else answer.textContent = `${typed}: not found. Try ls.`;
});

document.addEventListener('keydown', (event) => {
  if (event.metaKey || event.ctrlKey || event.altKey || event.shiftKey) return;

  if (event.target.id === 'command' && event.key === 'Tab') {
    const typed = event.target.value.toLowerCase();
    const matches = [...links().keys()].filter((name) => name.startsWith(typed));
    // Tab keeps its normal job unless it has one name to complete: the keyboard must be able to leave the field.
    if (typed && matches.length === 1 && matches[0] !== typed) {
      event.preventDefault();
      event.target.value = matches[0];
    }
    return;
  }

  const direction = { h: [-1, 0], l: [1, 0], k: [0, -1], j: [0, 1] }[event.key];
  const panes = [...document.querySelectorAll('.panes > section')];
  if (!direction || !panes.length) return;

  const current = document.activeElement.closest('.panes > section');
  if (!current) {
    panes[0].focus();
    return;
  }

  const [x, y] = direction;
  const from = current.getBoundingClientRect();
  // The nearest pane past this edge that shares a part of the row or the column.
  const next = panes
    .filter((pane) => pane !== current)
    .map((pane) => {
      const to = pane.getBoundingClientRect();
      const gap = x ? (x > 0 ? to.left - from.right : from.left - to.right) : y > 0 ? to.top - from.bottom : from.top - to.bottom;
      const shared = x
        ? Math.min(from.bottom, to.bottom) - Math.max(from.top, to.top)
        : Math.min(from.right, to.right) - Math.max(from.left, to.left);
      return { pane, gap, shared };
    })
    .filter(({ gap, shared }) => gap >= 0 && shared > 2)
    .sort((a, b) => a.gap - b.gap || b.shared - a.shared)[0];
  if (next) next.pane.focus();
});
