// Draws the night sky behind the page: stars over a blocky skyline.
// The stars move like nodes in a force graph. A spring pulls each one home, the
// cursor pushes it away, and stars that get too close push each other apart.
(() => {
  const PIXEL = 6, BLOCK = 24;          // CSS pixels
  const REACH = 150, PUSH = 1.7;        // cursor repulsion
  const GAP = 44, SHOVE = 0.12;         // star to star repulsion
  const SPRING = 0.012, DAMPING = 0.88; // per 1/60 s step
  const COLUMN = 1040;                  // .wrap width; stars behind text are fewer and dimmer
  const SKY = ['#0b101d', '#0d1322', '#101828', '#131d2e'];
  const LAYERS = [
    { base: 0.17, swing: 3, freq: 0.21, grass: '#17293a', earth: ['#132231', '#142433'] },
    { base: 0.07, swing: 2, freq: 0.33, grass: '#22402f', earth: ['#1b1d22', '#1e2025', '#191b20'] },
  ];

  const canvas = document.createElement('canvas');
  canvas.setAttribute('aria-hidden', 'true');
  canvas.style.cssText = 'position:fixed;inset:0;width:100%;height:100%;z-index:-1;pointer-events:none';
  document.body.prepend(canvas);
  const ctx = canvas.getContext('2d');
  const still = matchMedia('(prefers-reduced-motion: reduce)');

  let w = 0, h = 0, stars = [], sky, land, cursor = null, frame = 0, last = 0;

  // A fixed seed gives the same sky on every visit.
  const random = seed => () => (seed = seed * 16807 % 2147483647) / 2147483647;

  // Draws on a small canvas, one unit per PIXEL, to be scaled up without smoothing.
  function layer(draw) {
    const c = document.createElement('canvas');
    c.width = Math.ceil(w / PIXEL);
    c.height = Math.ceil(h / PIXEL);
    draw(c.getContext('2d'), c.width, c.height);
    return c;
  }

  function build() {
    const rnd = random(11);

    sky = layer((g, cols, rows) => SKY.forEach((colour, i) => {
      g.fillStyle = colour;
      g.fillRect(0, Math.floor(rows * i / SKY.length), cols, rows);
    }));

    land = layer((g, cols, rows) => {
      const step = BLOCK / PIXEL;
      LAYERS.forEach((l, n) => {
        for (let x = 0; x < cols; x++) {
          const b = Math.floor(x / step);
          const wave = Math.sin(b * l.freq + n * 2) + 0.6 * Math.sin(b * l.freq * 2.3 + 1);
          const top = rows - (Math.round(rows * l.base / step) + Math.round(l.swing * wave)) * step;
          const grass = 1 + Math.floor(rnd() * 2);
          for (let y = top; y < rows; y++) {
            g.fillStyle = y < top + grass ? l.grass : l.earth[Math.floor(rnd() * l.earth.length)];
            g.fillRect(x, y, 1, 1);
          }
        }
      });
    });

    // Homes are at least GAP apart, so the stars are at rest until the cursor comes.
    stars = [];
    const want = Math.min(170, Math.round(w * h / 9000));
    for (let tries = 0; stars.length < want && tries < want * 20; tries++) {
      const x = rnd() * w, y = rnd() * h * 0.92;
      const behindText = Math.abs(x - w / 2) < COLUMN / 2;
      if (behindText && rnd() < 0.6) continue;
      if (stars.some(s => Math.hypot(s.hx - x, s.hy - y) < GAP)) continue;
      stars.push({
        hx: x, hy: y, x, y, vx: 0, vy: 0,
        size: rnd() < 0.25 ? 4 : 3,
        colour: rnd() < 0.15 ? '#f2d27a' : '#c9d6ea',
        alpha: (0.45 + rnd() * 0.5) * (behindText ? 0.4 : 1),
      });
    }
  }

  function push(s, dx, dy, reach, force) {
    const d = Math.hypot(dx, dy);
    if (d >= reach || d === 0) return;
    const f = force * (1 - d / reach) ** 2 / d;
    s.vx += dx * f;
    s.vy += dy * f;
  }

  // Advances one step and returns the speed of the fastest star.
  function step() {
    let fastest = 0;
    for (const s of stars) {
      s.vx += (s.hx - s.x) * SPRING;
      s.vy += (s.hy - s.y) * SPRING;
      if (cursor) push(s, s.x - cursor.x, s.y - cursor.y, REACH, PUSH);
      for (const o of stars) if (o !== s) push(s, s.x - o.x, s.y - o.y, GAP, SHOVE);
    }
    for (const s of stars) {
      s.x += s.vx *= DAMPING;
      s.y += s.vy *= DAMPING;
      fastest = Math.max(fastest, Math.abs(s.vx), Math.abs(s.vy));
    }
    return fastest;
  }

  function paint() {
    ctx.imageSmoothingEnabled = false;
    ctx.drawImage(sky, 0, 0, sky.width * PIXEL, sky.height * PIXEL);
    for (const s of stars) {
      ctx.globalAlpha = s.alpha;
      ctx.fillStyle = s.colour;
      ctx.fillRect(s.x, s.y, s.size, s.size);
    }
    ctx.globalAlpha = 1;
    ctx.drawImage(land, 0, h - land.height * PIXEL, land.width * PIXEL, land.height * PIXEL);
  }

  // Runs only while something moves.
  function tick(now) {
    const steps = Math.min(4, Math.max(1, Math.round((now - last) / (1000 / 60))));
    last = now;
    let speed = 0;
    for (let i = 0; i < steps; i++) speed = step();
    paint();
    frame = speed > 0.002 ? requestAnimationFrame(tick) : 0;
  }

  function wake() {
    if (frame || still.matches) return;
    last = performance.now();
    frame = requestAnimationFrame(tick);
  }

  function resize() {
    // A phone's address bar changes the height while scrolling. Keep the sky then.
    const rebuild = canvas.clientWidth !== w || Math.abs(canvas.clientHeight - h) > 120;
    const ratio = window.devicePixelRatio || 1;
    if (rebuild) {
      w = canvas.clientWidth;
      h = canvas.clientHeight;
      canvas.width = w * ratio;
      canvas.height = h * ratio;
      ctx.setTransform(ratio, 0, 0, ratio, 0, 0);
      build();
    }
    paint();
  }

  addEventListener('resize', resize);
  addEventListener('pointermove', e => {
    if (e.pointerType === 'touch') return;
    cursor = { x: e.clientX, y: e.clientY };
    wake();
  });
  document.documentElement.addEventListener('pointerleave', () => { cursor = null; wake(); });
  resize();
})();
