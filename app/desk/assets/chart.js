(() => {
  const reduced = window.matchMedia("(prefers-reduced-motion: reduce)");
  const month = new Intl.DateTimeFormat("en-US", {
    month: "short",
    day: "numeric",
    timeZone: "UTC",
  });
  const shades = {
    up: "#62e6b4",
    down: "#ff838e",
    label: "#93a0aa",
    grid: "#262d32",
  };

  function price(value) {
    const amount = Math.abs(value);
    const digits = amount < 0.01 ? 6 : amount < 10 ? 4 : 2;
    return value.toLocaleString("en-US", {
      minimumFractionDigits: digits,
      maximumFractionDigits: digits,
    });
  }

  function date(text, range) {
    if (range === "1D") {
      return text.slice(11, 16);
    }
    return month.format(new Date(text.slice(0, 10) + "T00:00:00Z"));
  }

  function chart(element) {
    const canvas = element.querySelector("canvas");
    const context = canvas.getContext("2d");
    const tip = element.querySelector(".tooltip");
    const points = JSON.parse(element.dataset.points);
    const candles = element.dataset.candles === "true";
    const range = element.dataset.range;
    const last = points.length - 1;
    const color =
      points[last].close >= points[0].close ? shades.up : shades.down;
    const minimum = Math.min(...points.map((p) => (candles ? p.low : p.close)));
    const maximum = Math.max(
      ...points.map((p) => (candles ? p.high : p.close)),
    );
    const padding =
      (maximum - minimum) * 0.09 || Math.max(0.0001, maximum * 0.002);
    const top = maximum + padding;
    const bottom = minimum - padding;
    let width = 0;
    let height = 0;
    let index = -1;
    let animation = 0;

    function x(i) {
      return (
        2 +
        (width - 4) *
          (candles ? (i + 0.5) / points.length : i / Math.max(last, 1))
      );
    }

    function y(value) {
      return 10 + (height * (top - value)) / (top - bottom);
    }

    function stroke(x1, y1, x2, y2, col, weight = 1) {
      context.beginPath();
      context.moveTo(x1, y1);
      context.lineTo(x2, y2);
      context.strokeStyle = col;
      context.lineWidth = weight;
      context.stroke();
    }

    function axes() {
      context.font =
        "12px -apple-system, BlinkMacSystemFont, Arial, sans-serif";
      context.fillStyle = shades.label;
      context.textBaseline = "middle";
      context.textAlign = "right";
      context.setLineDash([3, 4]);
      for (let tick = 0; tick <= 4; tick++) {
        const value = top - ((top - bottom) * tick) / 4;
        const level = y(value);
        stroke(0, level, width, level, shades.grid);
        context.fillText(price(value), canvas.clientWidth - 1, level);
      }
      context.setLineDash([]);
      const count = width > 550 ? 6 : width > 300 ? 4 : 3;
      const existing = new Set();
      for (let i = 0; i <= count; i++) {
        const pos = Math.round((last * i) / count);
        const label = date(points[pos].date, range);
        if (existing.has(label)) {
          continue;
        }
        existing.add(label);
        context.textAlign = i === 0 ? "left" : i === count ? "right" : "center";
        context.fillText(label, x(pos), height + 32);
      }
    }

    function area() {
      const line = new Path2D();
      points.forEach((point, i) => {
        if (i === 0) {
          line.moveTo(x(i), y(point.close));
        } else {
          line.lineTo(x(i), y(point.close));
        }
      });
      const fill = new Path2D(line);
      fill.lineTo(x(last), height + 10);
      fill.lineTo(x(0), height + 10);
      fill.closePath();
      const gradient = context.createLinearGradient(0, 5, 0, height + 10);
      gradient.addColorStop(0, color + "4a");
      gradient.addColorStop(0.68, color + "15");
      gradient.addColorStop(1, color + "00");
      context.fillStyle = gradient;
      context.fill(fill);
      context.strokeStyle = color;
      context.lineWidth = 2;
      context.lineJoin = "round";
      context.stroke(line);
    }

    function bars() {
      const size = Math.max(0.9, (width / points.length) * 0.68);
      points.forEach((p, i) => {
        const tone = p.open > p.close ? shades.down : shades.up;
        stroke(x(i), y(p.high), x(i), y(p.low), tone, 0.85);
        context.fillStyle = tone;
        context.fillRect(
          x(i) - size / 2,
          y(Math.max(p.open, p.close)),
          size,
          Math.max(1, Math.abs(y(p.close) - y(p.open))),
        );
      });
    }

    function pointer() {
      const selected = index < 0 ? last : index;
      const point = points[selected];
      const left = x(selected);
      const level = y(point.close);
      if (index >= 0) {
        context.setLineDash([4, 4]);
        stroke(left, 0, left, height + 10, "#8799a6");
        stroke(0, level, width, level, "#8799a6");
        context.setLineDash([]);
        tip.hidden = false;
        tip.textContent =
          point.date.slice(0, 16).replace("T", " ") +
          " UTC\n" +
          (candles
            ? "O " +
              price(point.open) +
              "   H " +
              price(point.high) +
              "\nL " +
              price(point.low) +
              "   C " +
              price(point.close)
            : price(point.close));
        tip.style.left =
          (left > width / 2
            ? Math.max(0, left - tip.offsetWidth - 13)
            : Math.max(
                0,
                Math.min(canvas.clientWidth - tip.offsetWidth, left + 13),
              )) + "px";
        tip.style.top =
          Math.max(0, Math.min(height - tip.offsetHeight, level - 45)) + "px";
      } else {
        tip.hidden = true;
      }

      if (!candles || index >= 0) {
        for (const radius of [9, 4]) {
          context.beginPath();
          context.arc(left, level, radius, 0, Math.PI * 2);
          context.fillStyle = radius === 4 ? color : color + "30";
          context.fill();
        }
      }
    }

    function draw(progress = 1) {
      context.clearRect(0, 0, canvas.clientWidth, canvas.clientHeight);
      axes();
      context.save();
      context.beginPath();
      context.rect(0, 0, (width + 11) * progress, height + 12);
      context.clip();
      if (candles) {
        bars();
      } else {
        area();
      }
      pointer();
      context.restore();
    }

    function fit() {
      const ratio = Math.min(3, window.devicePixelRatio || 1);
      width = Math.max(2, canvas.clientWidth - 79);
      height = Math.max(2, canvas.clientHeight - 42);
      canvas.width = canvas.clientWidth * ratio;
      canvas.height = canvas.clientHeight * ratio;
      context.setTransform(ratio, 0, 0, ratio, 0, 0);
      draw();
    }

    function select(next) {
      index = Math.max(-1, Math.min(next, last));
      cancelAnimationFrame(animation);
      draw();
    }

    canvas.addEventListener("pointermove", (event) => {
      const where = event.clientX - canvas.getBoundingClientRect().left;
      select(
        Math.max(0, Math.round(((where - 2) * last) / Math.max(1, width - 4))),
      );
    });
    canvas.addEventListener("pointerleave", () => select(-1));
    canvas.addEventListener("blur", () => select(-1));
    canvas.addEventListener("keydown", (event) => {
      if (event.key === "ArrowLeft" || event.key === "ArrowRight") {
        event.preventDefault();
        select(
          index < 0
            ? last
            : Math.max(0, index + (event.key === "ArrowLeft" ? -1 : 1)),
        );
      }
      if (event.key === "Escape") {
        select(-1);
      }
    });

    const observer = new ResizeObserver(fit);
    observer.observe(element);
    fit();
    if (!reduced.matches) {
      const start = performance.now();
      const animate = (now) => {
        const progress = Math.min(1, (now - start) / 420);
        draw(1 - Math.pow(1 - progress, 3));
        if (progress < 1) {
          animation = requestAnimationFrame(animate);
        }
      };
      animation = requestAnimationFrame(animate);
    }
    return () => {
      observer.disconnect();
      cancelAnimationFrame(animation);
    };
  }

  let mounted;
  let cleanup;
  function mount() {
    const current = document.querySelector(".plot");
    if (current === mounted) {
      return;
    }
    cleanup?.();
    mounted = current;
    cleanup = current ? chart(current) : null;
  }
  document.addEventListener("htmx:afterSettle", mount);
  document.addEventListener("DOMContentLoaded", mount);
})();
