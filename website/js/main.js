const RELEASES_DOWNLOAD_URL = "https://github.com/Schengatto/vscode-stack-launcher/releases/latest/download/";
const LATEST_RELEASE_API_URL = "https://api.github.com/repos/Schengatto/vscode-stack-launcher/releases/latest";
const THEME_STORAGE_KEY = "theme";

const DOWNLOADS_BY_PLATFORM = {
  windows: { label: "Download for Windows", asset: "vscode-stack-launcher-windows-amd64-setup.exe" },
  macos: { label: "Download for macOS", asset: "vscode-stack-launcher-macos-arm64.tar.gz" },
  linux: { label: "Download for Linux", asset: "vscode-stack-launcher-linux-amd64.tar.gz" },
};

function isLightTheme() {
  return document.documentElement.dataset.theme === "light";
}

function storeTheme(theme) {
  try {
    localStorage.setItem(THEME_STORAGE_KEY, theme);
  } catch (error) {
    return;
  }
}

function updateThemeToggleLabel(themeToggle) {
  const nextTheme = isLightTheme() ? "dark" : "light";
  themeToggle.setAttribute("aria-label", `Switch to ${nextTheme} theme`);
}

function applyTheme(theme) {
  if (theme === "light") {
    document.documentElement.dataset.theme = "light";
    return;
  }
  delete document.documentElement.dataset.theme;
}

function initThemeToggle() {
  const themeToggle = document.querySelector(".theme-toggle");
  if (!themeToggle) return;
  updateThemeToggleLabel(themeToggle);
  themeToggle.addEventListener("click", () => {
    const nextTheme = isLightTheme() ? "dark" : "light";
    applyTheme(nextTheme);
    storeTheme(nextTheme);
    updateThemeToggleLabel(themeToggle);
  });
}

function setMenuOpen(hamburger, nav, isOpen) {
  nav.classList.toggle("open", isOpen);
  hamburger.setAttribute("aria-expanded", String(isOpen));
  hamburger.setAttribute("aria-label", isOpen ? "Close menu" : "Open menu");
}

function initMobileMenu() {
  const hamburger = document.querySelector(".hamburger");
  const nav = document.querySelector(".nav");
  if (!hamburger || !nav) return;
  hamburger.addEventListener("click", () => {
    setMenuOpen(hamburger, nav, !nav.classList.contains("open"));
  });
  nav.addEventListener("click", (event) => {
    if (event.target.closest("a")) setMenuOpen(hamburger, nav, false);
  });
  document.addEventListener("keydown", (event) => {
    if (event.key !== "Escape" || !nav.classList.contains("open")) return;
    setMenuOpen(hamburger, nav, false);
    hamburger.focus();
  });
}

function revealAll(elements) {
  elements.forEach((element) => element.classList.add("visible"));
}

function revealOnIntersection(entries, observer) {
  entries
    .filter((entry) => entry.isIntersecting)
    .forEach((entry) => {
      entry.target.classList.add("visible");
      observer.unobserve(entry.target);
    });
}

function initFadeIn() {
  const elements = document.querySelectorAll(".fade-in");
  const prefersReducedMotion = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
  if (prefersReducedMotion || !("IntersectionObserver" in window)) {
    revealAll(elements);
    return;
  }
  const observer = new IntersectionObserver(revealOnIntersection, { threshold: 0.1 });
  elements.forEach((element) => observer.observe(element));
}

function readPlatformHint() {
  const platformFromHints = navigator.userAgentData && navigator.userAgentData.platform;
  return `${platformFromHints || ""} ${navigator.userAgent || ""}`.toLowerCase();
}

function detectPlatform() {
  const platformHint = readPlatformHint();
  if (/android|cros|iphone|ipad/.test(platformHint)) return "other";
  if (platformHint.includes("mac")) return navigator.maxTouchPoints > 1 ? "other" : "macos";
  if (platformHint.includes("win")) return "windows";
  if (platformHint.includes("linux")) return "linux";
  return "other";
}

function updateHeroDownload(platform) {
  const heroDownload = document.getElementById("hero-download");
  const download = DOWNLOADS_BY_PLATFORM[platform];
  if (!heroDownload || !download) return;
  heroDownload.href = RELEASES_DOWNLOAD_URL + download.asset;
  heroDownload.querySelector(".hero-download-label").textContent = download.label;
}

function promoteDetectedDownload(platform) {
  const detectedCardButton = document.querySelector(`.download-card[data-platform="${platform}"] .btn`);
  if (!detectedCardButton) return;
  detectedCardButton.classList.replace("btn-secondary", "btn-primary");
}

function selectPlatformTab(tabs, platform) {
  tabs.forEach((tab) => {
    const isSelected = tab.dataset.platform === platform;
    tab.setAttribute("aria-selected", String(isSelected));
    tab.tabIndex = isSelected ? 0 : -1;
    document.getElementById(tab.getAttribute("aria-controls")).hidden = !isSelected;
  });
}

function moveTabSelection(tabs, event) {
  const step = { ArrowRight: 1, ArrowLeft: -1 }[event.key];
  if (!step) return;
  const nextTab = tabs[(tabs.indexOf(event.currentTarget) + step + tabs.length) % tabs.length];
  selectPlatformTab(tabs, nextTab.dataset.platform);
  nextTab.focus();
}

function initPlatformTabs(platform) {
  const tabs = Array.from(document.querySelectorAll('[role="tab"][data-platform]'));
  if (tabs.length === 0) return;
  const hasDetectedTab = tabs.some((tab) => tab.dataset.platform === platform);
  selectPlatformTab(tabs, hasDetectedTab ? platform : tabs[0].dataset.platform);
  tabs.forEach((tab) => {
    tab.addEventListener("click", () => selectPlatformTab(tabs, tab.dataset.platform));
    tab.addEventListener("keydown", (event) => moveTabSelection(tabs, event));
  });
}

function showReleaseVersion(tagName) {
  if (typeof tagName !== "string" || tagName.length === 0) return;
  document.querySelectorAll(".release-version").forEach((versionBadge) => {
    versionBadge.textContent = tagName;
    versionBadge.hidden = false;
  });
}

async function loadLatestReleaseVersion() {
  try {
    const response = await fetch(LATEST_RELEASE_API_URL, { headers: { Accept: "application/vnd.github+json" } });
    if (!response.ok) return;
    const release = await response.json();
    showReleaseVersion(release.tag_name);
  } catch (error) {
    return;
  }
}

initThemeToggle();
initMobileMenu();
initFadeIn();
const detectedPlatform = detectPlatform();
updateHeroDownload(detectedPlatform);
promoteDetectedDownload(detectedPlatform);
initPlatformTabs(detectedPlatform);
loadLatestReleaseVersion();
