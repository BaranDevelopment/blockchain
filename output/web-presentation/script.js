(() => {
  const slides = Array.from(document.querySelectorAll('.slide'));
  const dotsWrap = document.getElementById('dots');
  const prevBtn = document.getElementById('prevBtn');
  const nextBtn = document.getElementById('nextBtn');
  const progressBar = document.getElementById('progressBar');
  const curNum = document.getElementById('curNum');
  const totalNum = document.getElementById('totalNum');
  const screenToggle = document.getElementById('screenToggle');
  const zoom = document.getElementById('zoom');
  let screen;
  let enteredFullscreen = false;

  document.querySelectorAll('.screen img').forEach(img => {
    const button = document.createElement('button');
    img.replaceWith(button);
    button.append(img, '⛶  На весь экран');
    button.onclick = () => {
      const enlarged = zoom.querySelector('img');
      enlarged.src = img.src;
      enlarged.alt = img.alt;
      zoom.showModal();
      if (!document.fullscreenElement && document.fullscreenEnabled) {
        document.documentElement.requestFullscreen().then(() => {
          enteredFullscreen = true;
        }).catch(() => {}); // Встроенный просмотрщик может запретить полноэкранный режим.
      }
    };
  });
  zoom.onclick = () => zoom.close();
  zoom.onclose = () => {
    if (enteredFullscreen && document.fullscreenElement) document.exitFullscreen();
    enteredFullscreen = false;
  };
  document.addEventListener('fullscreenchange', () => {
    if (enteredFullscreen && !document.fullscreenElement) zoom.close();
  });
  function showScreen(visible) {
    if (!screen) return;
    screen.hidden = !visible;
    screenToggle.textContent = visible ? 'Вернуться к слайду' : 'Скриншот';
    screenToggle.setAttribute('aria-pressed', visible);
  }
  screenToggle.onclick = () => showScreen(screen.hidden);

  // Иллюстрация на реальном заголовке из панели. Показываем только последние попытки.
  const mining = document.querySelector('.mining');
  const miners = [...mining.querySelectorAll('.miners .card')].map(card => ({
    nonce: card.querySelector('span'), hash: card.querySelector('code'),
    end: Number(card.querySelector('span').textContent)
  }));
  const result = mining.querySelector('.mining-result');
  const found = result.textContent;
  const encoder = new TextEncoder();
  let miningTimer;
  async function mine(step = 0) {
    const attempts = await Promise.all(miners.map(async ({end}) => {
      const header = {
        PrevHash: '00004863397e885c0583cf702007baa65c9b8da32d115daf8a1d3dc9b27d26b9',
        MerkleRoot: 'fc71beaf4c590bd22a36d0deb05075cad48fab661d3431dc02cce8bf6bf5591e',
        Timestamp: 1797260464, Nonce: end - 30 + step, Difficulty: 4, Height: 5
      };
      const bytes = await crypto.subtle.digest('SHA-256', encoder.encode(JSON.stringify(header)));
      const hash = Array.from(new Uint8Array(bytes, 0, 7), b => b.toString(16).padStart(2, '0')).join('');
      return { nonce: header.Nonce, hash };
    }));
    if (!slides[current].contains(mining)) return;
    const success = attempts.some(a => a.hash.startsWith('0000'));
    mining.classList.toggle('searching', !success);
    result.textContent = success ? found : 'Каждая нода перебирает Nonce своего блока';
    miners.forEach(({nonce, hash}, i) => {
      nonce.textContent = attempts[i].nonce;
      const prefix = document.createElement('b');
      prefix.textContent = attempts[i].hash.slice(0, 4);
      hash.replaceChildren(prefix, attempts[i].hash.slice(4) + '…');
    });
    miningTimer = setTimeout(() => mine(success ? 0 : step + 1), success ? 4000 : 160);
  }

  // При новом построении меняем местами противоположный узел и случайного соседа ноды 1.
  const mesh = document.querySelector('.mesh-round');
  mesh.addEventListener('animationiteration', (event) => {
    if (event.target !== mesh) return;
    const nodes = mesh.querySelectorAll('.box-label');
    const neighbor = nodes[Math.random() < 0.5 ? 1 : 2];
    [neighbor.textContent, nodes[3].textContent] = [nodes[3].textContent, neighbor.textContent];
  });

  let current = 0;
  const total = slides.length;
  totalNum.textContent = total;

  slides.forEach((_, i) => {
    const dot = document.createElement('button');
    dot.setAttribute('aria-label', `Слайд ${i + 1}`);
    dot.addEventListener('click', () => goTo(i));
    dotsWrap.appendChild(dot);
  });
  const dots = Array.from(dotsWrap.children);

  function render() {
    showScreen(false);
    screen = slides[current].querySelector('.screen');
    screenToggle.hidden = !screen;
    clearTimeout(miningTimer);
    if (slides[current].contains(mining) && crypto.subtle && !matchMedia('(prefers-reduced-motion: reduce)').matches) mine();
    slides.forEach((s, i) => {
      s.classList.toggle('is-active', i === current);
      s.classList.toggle('is-prev', i < current);
    });
    dots.forEach((d, i) => d.classList.toggle('is-active', i === current));
    progressBar.style.width = `${((current + 1) / total) * 100}%`;
    curNum.textContent = current + 1;
    prevBtn.disabled = current === 0;
    nextBtn.disabled = current === total - 1;
    history.replaceState(null, '', `#${current + 1}`);
  }

  function goTo(index) {
    current = Math.max(0, Math.min(total - 1, index));
    render();
  }

  function next() { goTo(current + 1); }
  function prev() { goTo(current - 1); }

  prevBtn.addEventListener('click', prev);
  nextBtn.addEventListener('click', next);

  window.addEventListener('keydown', (e) => {
    if (zoom.open || (e.key === ' ' && e.target.matches('button'))) return;
    if (e.key === 'Escape') showScreen(false);
    if (['ArrowRight', 'PageDown', ' '].includes(e.key)) { e.preventDefault(); next(); }
    if (['ArrowLeft', 'PageUp'].includes(e.key)) { e.preventDefault(); prev(); }
    if (e.key === 'Home') goTo(0);
    if (e.key === 'End') goTo(total - 1);
  });

  // свайп на touch-устройствах
  let touchStartX = null;
  window.addEventListener('touchstart', (e) => { touchStartX = e.changedTouches[0].clientX; }, { passive: true });
  window.addEventListener('touchend', (e) => {
    if (zoom.open || touchStartX === null) return;
    const dx = e.changedTouches[0].clientX - touchStartX;
    if (Math.abs(dx) > 50) dx < 0 ? next() : prev();
    touchStartX = null;
  }, { passive: true });

  // колесо мыши (с троттлингом)
  let wheelLock = false;
  window.addEventListener('wheel', (e) => {
    if (zoom.open || wheelLock) return;
    if (Math.abs(e.deltaY) < 30) return;
    wheelLock = true;
    e.deltaY > 0 ? next() : prev();
    setTimeout(() => (wheelLock = false), 650);
  }, { passive: true });

  const initial = parseInt(location.hash.replace('#', ''), 10);
  if (!Number.isNaN(initial) && initial >= 1 && initial <= total) current = initial - 1;

  render();
})();
