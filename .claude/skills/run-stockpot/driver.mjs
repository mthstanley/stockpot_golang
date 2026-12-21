#!/usr/bin/env node
// Drives a locally running stockpot (Go API + Vite dev server) in the
// installed Google Chrome via playwright-core. See SKILL.md next to this file.
//
//   node driver.mjs check
//   node driver.mjs setup
//   node driver.mjs shot <route> [name] [--signed-out]
//   node driver.mjs flow
//
// Env: BASE (UI, default http://localhost:5173), API (default
// http://localhost:8080), SCHEMES (default "light,dark"), OUT (default
// ./out next to this file).
import { chromium } from "playwright-core";
import { mkdirSync } from "node:fs";

const BASE = process.env.BASE ?? "http://localhost:5173";
const API = process.env.API ?? "http://localhost:8080";
const SCHEMES = (process.env.SCHEMES ?? "light,dark").split(",");
const OUT = process.env.OUT ?? new URL("./out/", import.meta.url).pathname;
const DEMO = { username: "demo", password: "demo-password", name: "Demo Cook" };
const SEED_PLANS = [
  { name: "Weeknight Dinners", notes: "Quick meals for busy evenings.\nShop on Sunday, prep sauces ahead." },
  { name: "Holiday Feast", notes: "Christmas Eve dinner for 8." },
  { name: "Lunch Prep", notes: "Five work lunches that keep well in the fridge." },
  { name: "Soup Season" },
  { name: "Weekend Brunch", notes: "Pancakes, eggs and something sweet." },
];

mkdirSync(OUT, { recursive: true });
const log = (...a) => console.log(...a);
const fail = (msg) => { throw new Error(`FAIL: ${msg}`); };
const expect = (cond, msg) => { if (!cond) fail(msg); log(`  ok  ${msg}`); };

// ---- API helpers (talk to the Go API directly, no /api prefix) ----

async function token() {
  const auth = Buffer.from(`${DEMO.username}:${DEMO.password}`).toString("base64");
  const res = await fetch(`${API}/user/token`, { method: "POST", headers: { Authorization: `Basic ${auth}` } });
  return res.ok ? (await res.json()).data.token : null;
}

async function api(path, tok, init = {}) {
  const res = await fetch(`${API}${path}`, {
    ...init,
    headers: { Authorization: `Bearer ${tok}`, "Content-Type": "application/json", ...init.headers },
  });
  if (!res.ok) fail(`${init.method ?? "GET"} ${path} -> ${res.status} ${await res.text()}`);
  return (await res.json()).data;
}

async function setup() {
  let tok = await token();
  if (!tok) {
    // POST /user with an existing username returns 500, so only create
    // after sign-in has failed.
    const res = await fetch(`${API}/user`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(DEMO),
    });
    if (!res.ok) fail(`create demo user -> ${res.status} ${await res.text()}`);
    tok = await token();
    log(`created user "${DEMO.username}"`);
  }
  const existing = new Set((await api("/mealplan?size=100", tok)).map((p) => p.name));
  for (const plan of SEED_PLANS.filter((p) => !existing.has(p.name))) {
    const created = await api("/mealplan", tok, { method: "POST", body: JSON.stringify(plan) });
    log(`created meal plan ${created.id} "${created.name}"`);
  }
  const plans = await api("/mealplan?size=100", tok);
  log(`demo user has ${plans.length} meal plans:`, plans.map((p) => `${p.id} ${p.name}`).join(", "));
  return { tok, plans };
}

async function check() {
  const ui = await fetch(BASE).then((r) => r.status, () => "down");
  const proxied = await fetch(`${BASE}/api/recipe`).then((r) => r.status, () => "down");
  const direct = await fetch(`${API}/recipe`).then((r) => r.status, () => "down");
  log(`UI ${BASE} -> ${ui} | API via proxy ${BASE}/api/recipe -> ${proxied} | API ${API}/recipe -> ${direct}`);
  if (ui !== 200 || proxied !== 200 || direct !== 200) fail("servers not ready (see SKILL.md > Run)");
}

// ---- browser helpers ----

async function openPage(browser, scheme, errors) {
  const ctx = await browser.newContext({ colorScheme: scheme, viewport: { width: 1280, height: 800 } });
  const page = await ctx.newPage();
  page.on("console", (m) => m.type() === "error" && errors.push(`[${scheme}] ${m.text()}`));
  page.on("pageerror", (e) => errors.push(`[${scheme}] pageerror: ${e.message}`));
  return { ctx, page };
}

async function signIn(page) {
  await page.goto(`${BASE}/users/signin`);
  await page.fill("#username", DEMO.username);
  await page.fill("#password", DEMO.password);
  await page.click('input[type="submit"]');
  await page.waitForFunction(() => !location.pathname.startsWith("/users/signin"));
}

async function save(page, name) {
  const path = `${OUT}${name}.png`;
  await page.screenshot({ path, fullPage: true });
  log(`  shot ${path}`);
}

async function withBrowser(fn) {
  const browser = await chromium.launch({ channel: "chrome" });
  const errors = [];
  try {
    await fn(browser, errors);
  } finally {
    await browser.close();
  }
  log("console errors:", errors.length ? errors : "none");
  if (errors.length) process.exitCode = 1;
}

async function shot(route, name, signedOut) {
  if (!signedOut) await setup();
  const base = name ?? (route.replace(/^\/|\/$/g, "").replace(/[^a-z0-9]+/gi, "-") || "home");
  await withBrowser(async (browser, errors) => {
    for (const scheme of SCHEMES) {
      const { ctx, page } = await openPage(browser, scheme, errors);
      if (!signedOut) await signIn(page);
      await page.goto(`${BASE}${route}`);
      await page.waitForLoadState("networkidle");
      await save(page, `${base}-${scheme}`);
      await ctx.close();
    }
  });
}

// End-to-end meal plan flow; throws on the first failed expectation.
async function flow() {
  const { plans } = await setup();
  const seeded = plans.find((p) => p.name === "Weeknight Dinners");
  await withBrowser(async (browser, errors) => {
    for (const scheme of SCHEMES) {
      log(`[${scheme}]`);
      const { ctx, page } = await openPage(browser, scheme, errors);
      const navLink = () => page.locator("nav.navbar").getByRole("link", { name: "Meal Plans" });

      await page.goto(`${BASE}/`);
      await page.waitForSelector("nav.navbar");
      expect((await navLink().count()) === 0, "signed out: no Meal Plans nav link");

      await signIn(page);
      expect((await navLink().count()) === 1, "signed in: Meal Plans nav link shown");

      await page.goto(`${BASE}/mealplans`);
      await page.getByText("Weekend Brunch").waitFor();
      await save(page, `list-${scheme}`);

      await page.getByRole("searchbox", { name: "Search meal plans" }).fill("week");
      await page.keyboard.press("Enter");
      await page.waitForURL(/search=week/);
      await page.getByText("Holiday Feast").waitFor({ state: "detached" });
      const titles = await page.locator(".mealplan-card .title").allInnerTexts();
      expect(titles.includes("Weeknight Dinners") && !titles.includes("Holiday Feast"),
        `search "week" filters the list (${titles.join(", ")})`);
      await save(page, `search-${scheme}`);

      const name = `Driver plan (${scheme})`;
      await page.goto(`${BASE}/mealplans/create`);
      await page.getByLabel("Name").fill(name);
      await page.getByLabel(/Notes/).fill("Made by driver.mjs.\nSafe to delete.");
      await save(page, `create-${scheme}`);
      await page.getByRole("button", { name: "Create meal plan" }).click();
      await page.waitForURL(/\/mealplans\/\d+$/);
      const id = page.url().split("/").pop();
      await page.getByRole("heading", { name }).waitFor();
      expect(true, `create lands on /mealplans/${id}`);

      await page.goto(`${BASE}/mealplans/${seeded.id}`);
      await page.getByRole("heading", { name: seeded.name }).waitFor();
      await save(page, `detail-${scheme}`);
      await page.getByRole("link", { name: "Edit" }).click();
      await page.waitForURL(/\/edit$/);
      // The edit form only has its values once getMealPlan resolves.
      await page.waitForFunction((n) => document.querySelector("#name")?.value === n, seeded.name);
      await save(page, `edit-${scheme}`);

      await page.goto(`${BASE}/mealplans/${id}/edit`);
      await page.waitForFunction((n) => document.querySelector("#name")?.value === n, name);
      const renamed = `Renamed driver plan (${scheme})`;
      await page.getByLabel("Name").fill(renamed);
      await page.getByLabel(/Notes/).fill("");
      await page.getByRole("button", { name: "Save changes" }).click();
      await page.getByRole("heading", { name: renamed }).waitFor();
      expect((await page.locator(".meal-plan .notes").count()) === 0, "edit: rename + clear notes saved");

      // Delete asks via window.confirm; Playwright dismisses dialogs unless handled.
      page.once("dialog", (d) => d.accept());
      await page.getByRole("button", { name: "Delete" }).click();
      await page.waitForURL(/\/mealplans$/);
      await page.getByText("Weekend Brunch").waitFor();
      expect((await page.getByText(renamed).count()) === 0, "delete: back on list, plan gone");

      await ctx.close();
    }
  });
}

const [cmd, ...args] = process.argv.slice(2);
const flags = new Set(args.filter((a) => a.startsWith("--")));
const pos = args.filter((a) => !a.startsWith("--"));
try {
  if (cmd === "check") await check();
  else if (cmd === "setup") await setup();
  else if (cmd === "shot" && pos[0]) await shot(pos[0], pos[1], flags.has("--signed-out"));
  else if (cmd === "flow") await flow();
  else {
    log("usage: node driver.mjs check | setup | shot <route> [name] [--signed-out] | flow");
    process.exitCode = 2;
  }
} catch (e) {
  console.error(e.message);
  process.exitCode = 1;
}
