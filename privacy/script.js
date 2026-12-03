(function () {
  "use strict";

  const doc = document;
  const root = doc.documentElement;

  const progressBar = doc.getElementById("progressBar");
  const nav = doc.querySelector(".nav");
  const tocLinks = Array.from(doc.querySelectorAll(".toc a"));
  const navLinks = Array.from(doc.querySelectorAll(".nav-links a"));
  const copyStatus = doc.getElementById("copyStatus");
  const year = doc.getElementById("year");

  const sections = [doc.getElementById("glance")]
    .concat(Array.from(doc.querySelectorAll(".policy-section")))
    .filter(Boolean);

  if (year) {
    year.textContent = String(new Date().getFullYear());
  }

  let ticking = false;

  function onScroll() {
    if (ticking) return;
    ticking = true;
    window.requestAnimationFrame(update);
  }

  function update() {
    ticking = false;

    const scrollTop = window.scrollY || root.scrollTop;
    const maxScroll = root.scrollHeight - root.clientHeight;
    const percent = maxScroll > 0 ? (scrollTop / maxScroll) * 100 : 0;

    if (progressBar) {
      progressBar.style.width = Math.min(100, Math.max(0, percent)) + "%";
    }

    if (nav) {
      nav.classList.toggle("is-scrolled", scrollTop > 8);
    }

    highlightSection(scrollTop);
  }

  function highlightSection(scrollTop) {
    if (!sections.length) return;

    const threshold = 160;
    let currentId = sections[0].id;

    for (const section of sections) {
      if (section.getBoundingClientRect().top <= threshold) {
        currentId = section.id;
      }
    }

    const atBottom =
      scrollTop + window.innerHeight >= root.scrollHeight - 2;

    if (atBottom) {
      currentId = sections[sections.length - 1].id;
    }

    for (const link of tocLinks.concat(navLinks)) {
      const isActive = link.getAttribute("href") === "#" + currentId;
      link.classList.toggle("active", isActive);
      link.classList.toggle("is-active", isActive);

      if (isActive) {
        link.setAttribute("aria-current", "location");
      } else {
        link.removeAttribute("aria-current");
      }
    }
  }

  window.addEventListener("scroll", onScroll, { passive: true });
  window.addEventListener("resize", onScroll);

  update();
})();
