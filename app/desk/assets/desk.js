(() => {
  const drawer = document.querySelector("#drawer");
  const panel = document.querySelector("#panel");
  const notice = document.querySelector("#notice");
  const reduced = window.matchMedia("(prefers-reduced-motion: reduce)");
  let timeout;
  let pending = 0;

  function tick() {
    const clock = document.querySelector("#clock");
    if (clock) {
      clock.textContent = new Date().toISOString().slice(11, 19);
    }
  }

  function notify(message) {
    clearTimeout(timeout);
    notice.textContent = message;
    notice.classList.add("visible");
    timeout = setTimeout(() => notice.classList.remove("visible"), 3200);
  }

  function close() {
    if (!drawer.open) {
      return;
    }
    if (reduced.matches) {
      drawer.close();
      return;
    }
    const exit = drawer.animate(
      [{ transform: "translateX(0)" }, { transform: "translateX(100%)" }],
      { duration: 170, easing: "ease-in" },
    );
    exit.onfinish = () => drawer.close();
  }

  function background(event) {
    const source = event.detail.elt;
    return source.matches(".activity,#market,input[name=revision]");
  }

  document.addEventListener("htmx:beforeRequest", (event) => {
    if (!background(event)) {
      pending++;
      document.body.classList.add("busy");
    }
  });

  document.addEventListener("htmx:afterRequest", (event) => {
    if (!background(event)) {
      pending = Math.max(0, pending - 1);
      if (pending === 0) {
        document.body.classList.remove("busy");
      }
    }
  });

  document.addEventListener("htmx:beforeSwap", (event) => {
    const target = event.detail.target;
    if (
      target?.matches(".activity") &&
      event.detail.serverResponse === target.innerHTML
    ) {
      event.detail.shouldSwap = false;
    }
  });

  document.addEventListener("htmx:afterSwap", (event) => {
    if (event.detail.target === panel) {
      if (!drawer.open) {
        drawer.showModal();
        drawer.scrollTop = 0;
      }
      const issue = panel.querySelector(".problem");
      if (issue) {
        issue.scrollIntoView({ block: "nearest" });
      }
    } else if (
      event.detail.target?.matches("#workspace,#market") &&
      event.detail.requestConfig?.elt?.matches("form")
    ) {
      close();
    }
    tick();
  });

  document.addEventListener("saved", (event) => {
    close();
    notify(event.detail.value);
  });
  drawer.addEventListener("click", (event) => {
    if (
      event.target.closest(".dismiss") ||
      event.clientX < drawer.getBoundingClientRect().left
    ) {
      close();
    }
  });
  drawer.addEventListener("close", () => panel.replaceChildren());
  drawer.addEventListener("cancel", (event) => {
    event.preventDefault();
    close();
  });

  document.addEventListener("keydown", (event) => {
    if (
      event.defaultPrevented ||
      event.metaKey ||
      event.ctrlKey ||
      event.altKey ||
      drawer.open ||
      event.target.matches("input,textarea,select")
    ) {
      return;
    }
    if (event.key.toLowerCase() === "n") {
      event.preventDefault();
      document.querySelector("#new-rule")?.click();
    }
  });

  for (const type of ["htmx:responseError", "htmx:sendError", "htmx:timeout"]) {
    document.addEventListener(type, () => {
      const message = "Could not reach the engine. Please try again.";
      if (drawer.open) {
        const feedback = document.createElement("p");
        feedback.textContent = message;
        feedback.className = "problem";
        panel.querySelector(".problem")?.remove();
        panel.prepend(feedback);
        drawer.scrollTop = 0;
      } else {
        notify(message);
      }
    });
  }

  tick();
  setInterval(tick, 1000);
})();
