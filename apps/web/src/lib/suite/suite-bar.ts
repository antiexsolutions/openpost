// The shared top bar of the suite: app switcher and account menu.
//
// This one file is used unchanged by every app of the suite, so the bar looks
// and works the same everywhere. It knows nothing about the app around it: no
// framework, no imports, its styles stay inside a shadow root, and everything it
// shows is passed in. Change it in Brandkito and copy it to the other apps
// (docs/ECOSYSTEM.md, "The top bar").
//
// While the bar is shown, `--suite-bar-height` on <html> holds its height, so a
// full-height layout can leave room: calc(100dvh - var(--suite-bar-height, 0px)).

export interface SuiteApp {
  id: string;
  name: string;
  url: string;
}

export interface SuiteConfig {
  name: string;
  logo?: string;
  /** The id of the app the bar is shown in. */
  self: string;
  apps: SuiteApp[];
  /** Path, on this app, that signs the person out of every app. */
  signout: string;
}

export interface SuiteUser {
  name: string;
  email: string;
}

const HEIGHT = 44;

const WORDS = {
  en: { apps: "Apps", account: "Account", signOut: "Sign out of all apps" },
  de: { apps: "Apps", account: "Konto", signOut: "Von allen Apps abmelden" },
  es: { apps: "Aplicaciones", account: "Cuenta", signOut: "Cerrar sesión en todas las apps" },
  fr: { apps: "Applications", account: "Compte", signOut: "Se déconnecter de toutes les apps" },
  hi: { apps: "ऐप्स", account: "खाता", signOut: "सभी ऐप्स से साइन आउट करें" },
  ja: { apps: "アプリ", account: "アカウント", signOut: "すべてのアプリからログアウト" },
  pt: { apps: "Aplicativos", account: "Conta", signOut: "Sair de todos os apps" },
  zh: { apps: "应用", account: "账户", signOut: "退出所有应用" },
};

const CSS = `
:host { all: initial; display: block; position: sticky; top: 0; z-index: 35; flex: none;
  font: 500 13px/1.2 system-ui, -apple-system, "Segoe UI", Roboto, sans-serif;
  --bg: #fff; --ink: #26262b; --soft: #63636e; --line: #e4e4e9; --hover: #f1f1f4; --on: #e9e9ee; }
:host([data-dark]) { --bg: #17171b; --ink: #f2f2f5; --soft: #a5a5b0; --line: #2f2f37; --hover: #25252b; --on: #313139; }
* { box-sizing: border-box; }
nav { display: flex; align-items: center; gap: 4px; height: ${HEIGHT}px; padding: 0 12px;
  background: var(--bg); color: var(--ink); border-bottom: 1px solid var(--line); }
.brand { display: flex; align-items: center; gap: 8px; font-weight: 700; padding: 0 10px 0 4px; white-space: nowrap; }
.brand img { height: 22px; width: auto; display: block; }
a, button { font: inherit; color: inherit; text-decoration: none; border: 0; background: none; cursor: pointer; }
a:hover, button:hover { background: var(--hover); }
a:focus-visible, button:focus-visible { outline: 2px solid currentColor; outline-offset: -2px; }
.tabs { display: flex; gap: 2px; }
/* Nothing in the bar shrinks: what does not fit is measured, see fit(). */
.brand, .tabs, .box { flex: none; }
.tabs a { padding: 8px 12px; border-radius: 8px; color: var(--soft); white-space: nowrap; }
.tabs a:hover { color: var(--ink); }
.tabs a[aria-current], .menu a[aria-current] { background: var(--on); color: var(--ink); }
.box { position: relative; }
.end { margin-inline-start: auto; }
.icon { display: grid; place-items: center; width: 36px; height: 36px; border-radius: 10px; }
.icon svg { width: 18px; height: 18px; fill: currentColor; }
.avatar { width: 28px; height: 28px; border-radius: 50%; display: grid; place-items: center;
  background: var(--on); font-size: 12px; font-weight: 700; }
.menu { position: absolute; top: 40px; min-width: 220px; max-width: calc(100vw - 24px); padding: 6px;
  background: var(--bg); border: 1px solid var(--line); border-radius: 12px; box-shadow: 0 12px 32px rgb(0 0 0 / .18); }
.menu[hidden] { display: none; }
.end .menu { inset-inline-end: 0; }
.menu a { display: block; padding: 11px 12px; border-radius: 8px; }
.who { padding: 8px 12px 10px; margin-bottom: 6px; border-bottom: 1px solid var(--line); }
.who div { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.who div + div { margin-top: 4px; color: var(--soft); font-weight: 400; }
.switcher { display: none; }
:host([data-compact]) .tabs { display: none; }
:host([data-compact]) .switcher { display: block; }
@media (pointer: coarse) { .icon { width: 44px; height: 44px; } .menu { top: 46px; } }
@media print { :host { display: none; } }
`;

const GRID =
  '<svg viewBox="0 0 18 18" aria-hidden="true"><circle cx="3" cy="3" r="2"/><circle cx="9" cy="3" r="2"/><circle cx="15" cy="3" r="2"/><circle cx="3" cy="9" r="2"/><circle cx="9" cy="9" r="2"/><circle cx="15" cy="9" r="2"/><circle cx="3" cy="15" r="2"/><circle cx="9" cy="15" r="2"/><circle cx="15" cy="15" r="2"/></svg>';

function make<K extends keyof HTMLElementTagNameMap>(
  tag: K,
  className = "",
  text = "",
): HTMLElementTagNameMap[K] {
  const node = document.createElement(tag);
  if (className) node.className = className;
  if (text) node.textContent = text;
  return node;
}

/** Draws the bar inside `host` and returns a function that removes it. */
export function mountSuiteBar(host: HTMLElement, config: SuiteConfig, user: SuiteUser): () => void {
  const root = document.documentElement;
  const shadow = host.shadowRoot ?? host.attachShadow({ mode: "open" });
  const lang = root.lang.slice(0, 2);
  const words = lang in WORDS ? WORDS[lang as keyof typeof WORDS] : WORDS.en;

  const appLinks = () =>
    config.apps.map((app) => {
      const link = make("a", "", app.name);
      if (app.id === config.self) {
        link.href = app.url;
        link.setAttribute("aria-current", "true");
      } else {
        // The login page passes a signed-in person straight on, and with `sso`
        // it starts the shared login without another click.
        link.href = `${app.url}/login?sso=1`;
      }
      return link;
    });

  const menus: { button: HTMLButtonElement; panel: HTMLElement }[] = [];
  const close = () => {
    for (const { button, panel } of menus) {
      panel.hidden = true;
      button.setAttribute("aria-expanded", "false");
    }
  };
  const menu = (className: string, label: string) => {
    const box = make("div", `box ${className}`);
    const button = make("button", "icon");
    button.type = "button";
    button.setAttribute("aria-label", label);
    button.setAttribute("aria-expanded", "false");
    button.title = label;
    const panel = make("div", "menu");
    panel.hidden = true;
    button.onclick = () => {
      const open = panel.hidden;
      close();
      panel.hidden = !open;
      button.setAttribute("aria-expanded", String(open));
    };
    box.append(button, panel);
    menus.push({ button, panel });
    return { box, button, panel };
  };

  const nav = make("nav");
  nav.setAttribute("aria-label", config.name || words.apps);

  const switcher = menu("switcher", words.apps);
  switcher.button.innerHTML = GRID;
  switcher.panel.append(...appLinks());

  const brand = make("span", "brand");
  if (config.logo) {
    const logo = make("img");
    logo.src = config.logo;
    logo.alt = config.name;
    // A logo that cannot load must not leave the bar without a name.
    logo.onerror = () => logo.replaceWith(config.name);
    brand.append(logo);
  } else {
    brand.textContent = config.name;
  }

  const tabs = make("div", "tabs");
  tabs.append(...appLinks());

  const account = menu("end", words.account);
  const initial = Array.from((user.name || user.email).trim())[0] ?? "?";
  account.button.append(make("span", "avatar", initial.toUpperCase()));
  const who = make("div", "who");
  who.append(make("div", "", user.name || user.email), make("div", "", user.email));
  const signOut = make("a", "", words.signOut);
  signOut.href = config.signout;
  // The server only accepts this from a page of the suite, so the browser must
  // say where the click came from even if the page asks it not to.
  signOut.referrerPolicy = "origin";
  account.panel.append(who, signOut);

  nav.append(switcher.box, brand, tabs, account.box);
  const style = make("style");
  style.textContent = CSS;
  shadow.replaceChildren(style, nav);

  const applyTheme = () => host.toggleAttribute("data-dark", root.classList.contains("dark"));
  applyTheme();
  const theme = new MutationObserver(applyTheme);
  theme.observe(root, { attributes: true, attributeFilter: ["class"] });

  // Tabs when they fit, the grid menu when they do not.
  const fit = () => {
    host.removeAttribute("data-compact");
    if (nav.scrollWidth > nav.clientWidth) host.setAttribute("data-compact", "");
  };
  const size = new ResizeObserver(fit);
  size.observe(host);
  // The logo has no width until it has loaded.
  size.observe(brand);

  const onPointer = (event: Event) => {
    if (!event.composedPath().some((node) => menus.some(({ button, panel }) => node === button || node === panel))) close();
  };
  const onKey = (event: KeyboardEvent) => {
    const open = menus.find(({ panel }) => !panel.hidden);
    if (event.key !== "Escape" || !open) return;
    event.stopPropagation();
    close();
    open.button.focus();
  };
  document.addEventListener("pointerdown", onPointer, true);
  document.addEventListener("keydown", onKey, true);
  root.style.setProperty("--suite-bar-height", `${HEIGHT}px`);

  return () => {
    theme.disconnect();
    size.disconnect();
    document.removeEventListener("pointerdown", onPointer, true);
    document.removeEventListener("keydown", onKey, true);
    root.style.removeProperty("--suite-bar-height");
    shadow.replaceChildren();
  };
}

let loading: Promise<SuiteConfig | null> | null = null;

/** The suite this app belongs to, or null when it stands alone. Asked once. */
export function loadSuiteConfig(url: string): Promise<SuiteConfig | null> {
  loading ??= fetch(url)
    .then((res) => (res.status === 200 ? (res.json() as Promise<SuiteConfig>) : null))
    .catch(() => null);
  return loading;
}
