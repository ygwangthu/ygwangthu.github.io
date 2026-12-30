(() => {
  const main = document.querySelector('#main');
  const links = [...document.querySelectorAll('#nav a')];
  const pending = new Map();
  const target = () => links.find(a => a.hash === location.hash)?.hash.slice(1) || 'me';
  // Keep rapid panel switches below the origin's per-IP request budget.
  const waiting = new Set();
  let nextSlot = 0, timer;
  function drain() {
    clearTimeout(timer);
    while (waiting.size) {
      const now = performance.now();
      if (nextSlot > now) {
        timer = setTimeout(drain, nextSlot - now);
        return;
      }
      const img = waiting.values().next().value;
      waiting.delete(img);
      if (!img.getClientRects().length) continue;
      images.unobserve(img);
      img.src = img.dataset.src;
      img.removeAttribute('data-src');
      nextSlot = Math.max(nextSlot, now - 550) + 110;
    }
  }
  const images = new IntersectionObserver(entries => {
    for (const {target: img, isIntersecting} of entries) {
      if (isIntersecting) waiting.add(img);
      else waiting.delete(img);
    }
    drain();
  }, {rootMargin: '240px'});
  async function load(id) {
    const res = await fetch('modules/' + id + '.html', {
      cache: id === 'news' ? 'no-store' : 'default'
    });
    if (!res.ok) throw Error('Module unavailable');
    const template = document.createElement('template');
    template.innerHTML = await res.text();
    const panel = template.content.querySelector('article#' + id);
    if (!panel) throw Error('Invalid module');
    panel.style.display = 'none';
    const previous = document.getElementById(id);
    if (previous) previous.replaceWith(panel);
    else main.append(panel);
    return panel;
  }
  async function show() {
    const id = target();
    let panel = document.getElementById(id);
    if (!panel || id === 'news') {
      if (!pending.has(id)) pending.set(id, load(id).finally(() => pending.delete(id)));
      try {
        panel = await pending.get(id);
      } catch (error) {
        console.warn(error);
        if (target() !== id) return;
        if (id !== 'news') { location.hash = 'me'; return; }
        if (!panel) {
          panel = document.createElement('article');
          panel.id = id;
          panel.className = 'panel';
          main.append(panel);
        }
        if (!panel.querySelector('[role="alert"]')) {
          const notice = document.createElement('p');
          notice.setAttribute('role', 'alert');
          notice.innerHTML = 'Could not refresh News. <button type="button">Retry</button>';
          notice.querySelector('button').onclick = show;
          panel.prepend(notice);
        }
      }
      if (target() !== id) return;
    }
    for (const item of main.children) {
      item.classList.toggle('inactive', item !== panel);
      item.style.display = item === panel ? 'block' : 'none';
    }
    for (const a of links) a.classList.toggle('active', a.hash === '#' + id);
    panel.querySelectorAll('img[data-src]').forEach(img => images.observe(img));
    window.scrollTo(0, 0);
  }
  document.getElementById('curdate').textContent = new Date().getFullYear();
  // Only send the navigation label. No cookies, page URL or persistent ID.
  function record(section) {
    fetch('/navigation/' + section, {
      method: 'POST', credentials: 'omit', referrerPolicy: 'origin', keepalive: true
    }).catch(() => {});
  }
  record('open');
  links.forEach(a => a.addEventListener('click', e => {
    if (e.isTrusted) record(a.hash.slice(1));
    if (a.hash === location.hash) {e.preventDefault(); show();}
  }));
  addEventListener('hashchange', show);
  addEventListener('pageshow', e => {
    if (e.persisted && target() === 'news') show();
  });
  show();
})();
