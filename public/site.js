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

  const viewer = document.querySelector('.photo-lightbox');
  const photo = viewer.querySelector('img');
  const caption = viewer.querySelector('figcaption');
  const post = caption.querySelector('a');
  const nav = viewer.querySelector('.photo-lightbox-navigation');
  const gallery = [...document.querySelectorAll('.gallery-photo-link')];
  let index;

  function show(item) {
    index = gallery.indexOf(item);
    photo.src = item.href || item.src;
    photo.alt = item.dataset.title || item.alt;
    post.textContent = item.dataset.title || '';
    if (item.dataset.postUrl) post.href = item.dataset.postUrl;
    caption.hidden = !item.dataset.postUrl;
    nav.hidden = index < 0 || gallery.length < 2;
    nav.querySelector('span').textContent = `${index + 1} / ${gallery.length}`;
    if (!viewer.open) viewer.showModal();
  }

  document.querySelector('main').addEventListener('click', event => {
    if (event.ctrlKey || event.metaKey || event.shiftKey || event.altKey) return;
    const item = event.target.closest('.gallery-photo-link, .prose img');
    if (!item) return;
    event.preventDefault();
    show(item);
  });
  function move(step) {
    show(gallery[(index + step + gallery.length) % gallery.length]);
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
  viewer.addEventListener('close', () => photo.removeAttribute('src'));
});
