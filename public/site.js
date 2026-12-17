// Apply the reader's preference before the first paint, even if storage is disabled.
const systemTheme = matchMedia('(prefers-color-scheme: dark)');
let preference;
try { preference = localStorage.getItem('theme'); } catch {}

function applyTheme() {
  const dark = preference ? preference === 'dark' : systemTheme.matches;
  document.documentElement.dataset.theme = dark ? 'dark' : 'light';
  const toggle = document.querySelector('.theme-controller');
  if (toggle) toggle.checked = dark;
}

applyTheme();
systemTheme.addEventListener('change', applyTheme);
document.addEventListener('DOMContentLoaded', () => {
  applyTheme();
  document.querySelector('.theme-controller').addEventListener('change', event => {
    preference = event.target.checked ? 'dark' : 'light';
    applyTheme();
    try { localStorage.setItem('theme', preference); } catch {}
  });

  const bar = document.querySelector('.reading-progress');
  function updateProgress() {
    const range = document.documentElement.scrollHeight - innerHeight;
    bar.style.transform = `scaleX(${range > 0 ? Math.max(0, Math.min(scrollY / range, 1)) : 0})`;
  }
  addEventListener('scroll', updateProgress, { passive: true });
  addEventListener('resize', updateProgress);
  updateProgress();

  // Preserve authored floats and widths when making inline images keyboard links.
  for (const img of document.querySelectorAll('.prose img')) {
    if (img.closest('a, button') || !img.alt) continue;
    const link = document.createElement('a');
    link.href = img.src;
    link.className = 'article-photo-link';
    link.style.cssText = img.style.cssText;
    img.removeAttribute('style');
    img.replaceWith(link);
    link.append(img);
  }
  const photos = [...document.querySelectorAll('.gallery-photo-link, .article-photo-link')];
  if (!photos.length) return;
  for (const link of photos) link.setAttribute('aria-haspopup', 'dialog');
  const viewer = document.querySelector('.photo-lightbox');
  const photo = viewer.querySelector('img');
  const caption = viewer.querySelector('figcaption span');
  const post = viewer.querySelector('figcaption a');
  const nav = viewer.querySelector('.photo-lightbox-navigation');
  nav.hidden = photos.length < 2;
  let index = -1;
  const fragment = link => `#photo=${link.pathname}`;

  function show(i) {
    index = i;
    const item = photos[i];
    photo.src = item.href;
    photo.alt = item.querySelector('img').alt;
    caption.textContent = photo.alt;
    post.textContent = item.dataset.title || '';
    if (item.dataset.postUrl) post.href = item.dataset.postUrl;
    post.hidden = !item.dataset.postUrl;
    nav.querySelector('span').textContent = `${i + 1} / ${photos.length}`;
    if (!viewer.open) viewer.showModal();
  }

  document.querySelector('main').addEventListener('click', event => {
    if (event.ctrlKey || event.metaKey || event.shiftKey || event.altKey) return;
    const item = event.target.closest('.gallery-photo-link, .article-photo-link');
    if (!item) return;
    event.preventDefault();
    item.focus({ preventScroll: true });
    history.pushState({ photo: true }, '', fragment(item));
    show(photos.indexOf(item));
  });
  function move(step) {
    show((index + step + photos.length) % photos.length);
    history.replaceState(history.state, '', fragment(photos[index]));
  }
  nav.querySelector('button:first-child').onclick = () => move(-1);
  nav.querySelector('button:last-child').onclick = () => move(1);
  viewer.addEventListener('keydown', event => {
    if (nav.hidden || !['ArrowLeft', 'ArrowRight'].includes(event.key)) return;
    event.preventDefault();
    move(event.key === 'ArrowLeft' ? -1 : 1);
  });
  viewer.querySelector('.photo-lightbox-close').onclick = () => viewer.close();
  viewer.addEventListener('click', event => {
    if (event.target === viewer) viewer.close();
  });
  viewer.addEventListener('close', () => {
    photo.removeAttribute('src');
    if (!location.hash.startsWith('#photo=')) return;
    if (history.state?.photo) history.back();
    else history.replaceState(null, '', location.pathname + location.search);
  });

  // Resolve shared links only against images already on this page.
  function followFragment() {
    const i = photos.findIndex(item => fragment(item) === location.hash);
    if (i >= 0) show(i);
    else if (viewer.open) viewer.close();
  }
  addEventListener('hashchange', followFragment);
  followFragment();
});
