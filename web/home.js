(() => {
  const reducedMotion = window.matchMedia && window.matchMedia("(prefers-reduced-motion: reduce)").matches;
  if (reducedMotion) {
    document.body.classList.add("motion-reduce");
  }

  const revealItems = Array.from(document.querySelectorAll("[data-reveal]"));
  if (revealItems.length > 0) {
    if (reducedMotion || !("IntersectionObserver" in window)) {
      revealItems.forEach((item) => item.classList.add("in"));
    } else {
      const revealObserver = new IntersectionObserver(
        (entries, observer) => {
          entries.forEach((entry) => {
            if (!entry.isIntersecting) {
              return;
            }
            entry.target.classList.add("in");
            observer.unobserve(entry.target);
          });
        },
        {
          threshold: 0.16,
          rootMargin: "0px 0px -8% 0px",
        }
      );

      revealItems.forEach((item) => revealObserver.observe(item));
    }
  }

  const terminalCard = document.querySelector("[data-terminal-card]");
  const terminalOutput = document.querySelector("[data-terminal-output]");
  const defaultTerminalLines = [
    "$ curl -X POST /v1/instance/create",
    "{",
    '  "instanceName": "comercial-01"',
    "}",
    "",
    "$ curl -X POST /api/instance/pairPhone/comercial-01",
    "{",
    '  "phoneNumber": "5588999999999"',
    "}",
    "",
    "$ curl -X GET /v1/instance/fetchInstances",
    "status: migration-layer-online",
  ];
  const terminalLines = terminalCard?.dataset.terminalLines
    ? terminalCard.dataset.terminalLines.split("||")
    : defaultTerminalLines;

  const renderTerminalInstant = () => {
    if (!terminalOutput) {
      return;
    }
    terminalOutput.textContent = terminalLines.join("\n");
  };

  if (terminalOutput) {
    if (reducedMotion || !terminalCard || !("IntersectionObserver" in window)) {
      renderTerminalInstant();
    } else {
      let typed = false;
      let timeoutId = 0;
      let charIndex = 0;
      const fullText = terminalLines.join("\n");

      const typeNext = () => {
        terminalOutput.textContent = fullText.slice(0, charIndex);
        charIndex += 1;
        if (charIndex <= fullText.length) {
          const current = fullText.charAt(charIndex - 1);
          const delay = current === "\n" ? 140 : current === " " ? 20 : 32;
          timeoutId = window.setTimeout(typeNext, delay);
        }
      };

      const terminalObserver = new IntersectionObserver(
        (entries, observer) => {
          entries.forEach((entry) => {
            if (!entry.isIntersecting || typed) {
              return;
            }
            typed = true;
            typeNext();
            observer.unobserve(entry.target);
          });
        },
        { threshold: 0.35 }
      );

      terminalObserver.observe(terminalCard);

      window.addEventListener("beforeunload", () => {
        window.clearTimeout(timeoutId);
      });
    }
  }

  const previewPanels = Array.from(document.querySelectorAll("[data-preview-panel]"));
  if (previewPanels.length > 0) {
    const activatePanel = (panel) => {
      previewPanels.forEach((item) => {
        item.classList.toggle("is-active", item === panel);
        const video = item.querySelector("video");
        if (!video) {
          return;
        }
        if (item === panel) {
          const playAttempt = video.play();
          if (playAttempt && typeof playAttempt.catch === "function") {
            playAttempt.catch(() => {});
          }
        } else {
          video.pause();
        }
      });
    };

    previewPanels.forEach((panel, index) => {
      if (index === 0) {
        activatePanel(panel);
      }
      panel.addEventListener("mouseenter", () => activatePanel(panel));
      panel.addEventListener("focus", () => activatePanel(panel));
      panel.addEventListener("touchstart", () => activatePanel(panel), { passive: true });
    });
  }

  const canvas = document.getElementById("hero-flow");
  if (!canvas || reducedMotion) {
    return;
  }

  const hero = canvas.closest(".hero");
  const ctx = canvas.getContext("2d");
  if (!hero || !ctx) {
    return;
  }

  let rafId = 0;
  let width = 0;
  let height = 0;
  let tick = 0;
  const dpr = Math.min(window.devicePixelRatio || 1, 2);
  const particleCount = 260;
  const colors = ["#9cdef2", "#e06c75", "#5fb6cc", "#b0efdf", "#d8ff8a"];
  const fadeColor = "rgba(4, 17, 13, 0.06)";
  const particles = [];

  const fract = (value) => value - Math.floor(value);
  const n2 = (x, y) => fract(Math.sin(x * 12.9898 + y * 78.233) * 43758.5453);
  const lerp = (a, b, t) => a + (b - a) * t;
  const smooth = (t) => t * t * (3 - 2 * t);

  const noise = (x, y) => {
    const ix = Math.floor(x);
    const iy = Math.floor(y);
    const fx = x - ix;
    const fy = y - iy;
    const sx = smooth(fx);
    const sy = smooth(fy);
    const a = n2(ix, iy);
    const b = n2(ix + 1, iy);
    const c = n2(ix, iy + 1);
    const d = n2(ix + 1, iy + 1);
    return lerp(lerp(a, b, sx), lerp(c, d, sx), sy);
  };

  const seedParticle = (particle, randomY = false) => {
    particle.x = Math.random() * width;
    particle.y = randomY ? Math.random() * height : height * (0.15 + Math.random() * 0.7);
    particle.px = particle.x;
    particle.py = particle.y;
    particle.speed = 0.35 + Math.random() * 1.1;
    particle.size = 0.8 + Math.random() * 1.8;
    particle.life = 80 + Math.random() * 220;
    particle.maxLife = particle.life;
    particle.color = colors[Math.floor(Math.random() * colors.length)];
  };

  const resize = () => {
    const rect = hero.getBoundingClientRect();
    width = Math.max(320, Math.floor(rect.width));
    height = Math.max(320, Math.floor(rect.height));
    canvas.width = Math.floor(width * dpr);
    canvas.height = Math.floor(height * dpr);
    canvas.style.width = `${width}px`;
    canvas.style.height = `${height}px`;
    ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
    ctx.fillStyle = fadeColor;
    ctx.fillRect(0, 0, width, height);
    particles.length = 0;
    for (let i = 0; i < particleCount; i += 1) {
      const particle = {};
      seedParticle(particle, true);
      particles.push(particle);
    }
  };

  const step = () => {
    tick += 0.0035;
    ctx.fillStyle = fadeColor;
    ctx.fillRect(0, 0, width, height);

    for (let i = 0; i < particles.length; i += 1) {
      const particle = particles[i];
      const nx = particle.x * 0.0038;
      const ny = particle.y * 0.0048;
      const angle = noise(nx + tick * 0.8, ny + tick * 0.45) * Math.PI * 6;
      const vx = Math.cos(angle) * particle.speed;
      const vy = Math.sin(angle) * particle.speed * 0.8;

      particle.px = particle.x;
      particle.py = particle.y;
      particle.x += vx;
      particle.y += vy;
      particle.life -= 1;

      ctx.beginPath();
      ctx.moveTo(particle.px, particle.py);
      ctx.lineTo(particle.x, particle.y);
      ctx.strokeStyle = particle.color;
      ctx.lineWidth = particle.size;
      ctx.globalAlpha = Math.max(0.08, particle.life / particle.maxLife);
      ctx.stroke();
      ctx.globalAlpha = 1;

      if (
        particle.x < -20 ||
        particle.x > width + 20 ||
        particle.y < -20 ||
        particle.y > height + 20 ||
        particle.life <= 0
      ) {
        seedParticle(particle);
      }
    }

    rafId = window.requestAnimationFrame(step);
  };

  resize();
  step();

  let resizeTimer = 0;
  window.addEventListener("resize", () => {
    window.clearTimeout(resizeTimer);
    resizeTimer = window.setTimeout(resize, 120);
  });

  document.addEventListener("visibilitychange", () => {
    if (document.hidden) {
      window.cancelAnimationFrame(rafId);
      return;
    }
    window.cancelAnimationFrame(rafId);
    step();
  });
})();
