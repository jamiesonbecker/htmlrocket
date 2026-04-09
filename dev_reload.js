(() => {
  if (window.__htmlrocketLiveReloadLoaded) return;
  window.__htmlrocketLiveReloadLoaded = true;

  const badge = document.createElement("div");
  badge.setAttribute("data-htmlrocket-live-reload", "true");
  badge.style.cssText = "position:fixed;right:12px;bottom:12px;z-index:2147483647;max-width:min(70vw,560px);padding:8px 10px;border-radius:999px;background:#111;color:#fff;font:12px/1.2 monospace;opacity:.88;box-shadow:0 4px 18px rgba(0,0,0,.2);white-space:nowrap;overflow:hidden;text-overflow:ellipsis";

  const setState = (text, ok) => {
    badge.textContent = text;
    badge.style.background = ok ? "#0b6e4f" : "#7a1f1f";
  };

  const mount = () => {
    if (!document.body || document.querySelector("[data-htmlrocket-live-reload]")) return;
    document.body.appendChild(badge);
  };

  const swapStylesheet = (targetPath) => {
    const links = document.querySelectorAll('link[rel~="stylesheet"][href]');
    let swapped = false;
    links.forEach((link) => {
      const href = link.getAttribute("href");
      if (!href) return;

      let url;
      try {
        url = new URL(href, window.location.href);
      } catch {
        return;
      }

      if (url.pathname !== targetPath) return;

      const clone = link.cloneNode();
      url.searchParams.set("__htmlrocket_reload", String(Date.now()));
      clone.href = url.toString();
      clone.addEventListener("load", () => link.remove(), { once: true });
      link.parentNode.insertBefore(clone, link.nextSibling);
      swapped = true;
    });
    return swapped;
  };

  const normalizeData = (data) => (data || "").replace(/\\n/g, "\n").trim();

  mount();
  setState("htmlRocket: connecting", true);
  document.addEventListener("DOMContentLoaded", mount, { once: true });

  const stream = new EventSource("/__htmlrocket/events");
  stream.addEventListener("open", () => setState("htmlRocket: watching", true));
  stream.addEventListener("error", () => setState("htmlRocket: reconnecting", false));
  stream.addEventListener("building", () => setState("htmlRocket: building", true));
  stream.addEventListener("watching", () => setState("htmlRocket: watching", true));
  stream.addEventListener("build-error", (event) => {
    const detail = normalizeData(event.data);
    setState(detail ? "htmlRocket: build error: " + detail : "htmlRocket: build error", false);
  });
  stream.addEventListener("reload", (event) => {
    const detail = normalizeData(event.data);
    if (detail.startsWith("css:")) {
      const targetPath = detail.slice(4);
      if (swapStylesheet(targetPath)) {
        setState("htmlRocket: css updated", true);
        setTimeout(() => setState("htmlRocket: watching", true), 900);
        return;
      }
    }

    setState("htmlRocket: reloading", true);
    window.location.reload();
  });
})();
