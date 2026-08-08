#!/usr/bin/env node
/**
 * Setup Directus Insights Dashboard for Products & Inventory
 *
 * Creates a dashboard with 8 panels at /admin/insights
 *
 * Usage:
 *   node setup-insights-dashboard.js [--reset]
 *
 * Environment:
 *   DIRECTUS_URL  (default: http://localhost:8055)
 *   DIRECTUS_EMAIL (default: admin@example.com)
 *   DIRECTUS_PASSWORD (default: d1r3ctu5)
 */

const DIRECTUS_URL = process.env.DIRECTUS_URL || "http://localhost:8055";
const EMAIL = process.env.DIRECTUS_EMAIL || "admin@example.com";
const PASSWORD = process.env.DIRECTUS_PASSWORD || "d1r3ctu5";
const RESET = process.argv.includes("--reset");

let TOKEN = "";

// ── Helpers ──────────────────────────────────────────────────────────────────

async function api(method, path, body = null) {
  const opts = {
    method,
    headers: {
      Authorization: `Bearer ${TOKEN}`,
      "Content-Type": "application/json",
    },
  };
  if (body) opts.body = JSON.stringify(body);

  const res = await fetch(`${DIRECTUS_URL}${path}`, opts);
  const text = await res.text();
  let data;
  try {
    data = JSON.parse(text);
  } catch {
    data = text;
  }
  if (!res.ok) {
    console.error(`  ✗ ${method} ${path} → ${res.status}`);
    console.error(`    ${JSON.stringify(data).slice(0, 300)}`);
    return null;
  }
  return data?.data !== undefined ? data.data : data;
}

// ── Auth ─────────────────────────────────────────────────────────────────────

async function login() {
  console.log(`\nAuthenticating with Directus (${DIRECTUS_URL})...`);
  const res = await fetch(`${DIRECTUS_URL}/auth/login`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ email: EMAIL, password: PASSWORD }),
  });
  const json = await res.json();
  if (!res.ok) {
    throw new Error(`Login failed: ${JSON.stringify(json)}`);
  }
  TOKEN = json.data.access_token;
  console.log("  OK - Authenticated");
}

// ── Cleanup (optional) ──────────────────────────────────────────────────────

async function resetDashboard() {
  console.log("\nRemoving existing dashboard and panels...");

  const dashboards = await api("GET", "/dashboards");
  const existing = Array.isArray(dashboards)
    ? dashboards.filter((d) => d.name === "Products & Inventory Insights")
    : [];

  for (const dash of existing) {
    const panels = await api("GET", `/panels?filter[dashboard][_eq]=${dash.id}`);
    if (Array.isArray(panels)) {
      for (const p of panels) {
        await api("DELETE", `/panels/${p.id}`);
        console.log(`    Deleted panel: ${p.name}`);
      }
    }
    await api("DELETE", `/dashboards/${dash.id}`);
    console.log(`    Deleted dashboard: ${dash.name}`);
  }
}

// ── Dashboard ────────────────────────────────────────────────────────────────

async function createDashboard() {
  console.log("\nCreating dashboard...");
  const dashboard = await api("POST", "/dashboards", {
    name: "Products & Inventory Insights",
    icon: "dashboard",
    note: "Overview of product catalog and inventory metrics for VYTA",
    color: "#003AAD",
  });
  console.log(`  OK - Dashboard created (id: ${dashboard.id})`);
  return dashboard.id;
}

// ── Panels ───────────────────────────────────────────────────────────────────

async function createPanels(dashboardId) {
  console.log("\nCreating panels...");

  const panels = [
    // Row 1: Key metrics (stat panels)
    {
      name: "Total Products",
      icon: "box",
      color: "#003AAD",
      type: "stat",
      width: 3,
      height: 4,
      position_x: 0,
      position_y: 0,
      options: {
        collection: "products",
        field: "id",
        aggregate: "count",
        filter: { is_active: { _eq: true } },
      },
    },
    {
      name: "Total Stock Units",
      icon: "inventory_2",
      color: "#00C853",
      type: "stat",
      width: 3,
      height: 4,
      position_x: 3,
      position_y: 0,
      options: {
        collection: "products",
        field: "stock_quantity",
        aggregate: "sum",
        filter: { is_active: { _eq: true } },
      },
    },
    {
      name: "Inventory Value",
      icon: "attach_money",
      color: "#FF6D00",
      type: "stat",
      width: 3,
      height: 4,
      position_x: 6,
      position_y: 0,
      options: {
        collection: "products",
        field: "stock_value",
        aggregate: "sum",
        filter: { is_active: { _eq: true } },
      },
    },
    {
      name: "Out of Stock Items",
      icon: "warning",
      color: "#D50000",
      type: "stat",
      width: 3,
      height: 4,
      position_x: 9,
      position_y: 0,
      options: {
        collection: "products",
        field: "id",
        aggregate: "count",
        filter: {
          _and: [
            { stock_quantity: { _eq: 0 } },
            { is_active: { _eq: true } },
          ],
        },
      },
    },

    // Row 2: Charts
    {
      name: "Products by Category",
      icon: "donut_large",
      color: "#6200EA",
      type: "chart",
      width: 6,
      height: 6,
      position_x: 0,
      position_y: 4,
      options: {
        type: "donut",
        collection: "products",
        x: { field: "category", type: "group" },
        y: { field: "id", type: "aggregate", aggregate: "count" },
        color: "category",
        filter: { is_active: { _eq: true } },
      },
    },
    {
      name: "Stock by Category",
      icon: "bar_chart",
      color: "#00BFA5",
      type: "chart",
      width: 6,
      height: 6,
      position_x: 6,
      position_y: 4,
      options: {
        type: "bar",
        collection: "products",
        x: { field: "category", type: "group" },
        y: {
          field: "stock_quantity",
          type: "aggregate",
          aggregate: "sum",
        },
        color: "category",
        filter: { is_active: { _eq: true } },
      },
    },

    // Row 3: Lists
    {
      name: "Recent Inventory Transactions",
      icon: "receipt_long",
      color: "#304FFE",
      type: "list",
      width: 6,
      height: 6,
      position_x: 0,
      position_y: 10,
      options: {
        collection: "inventory_transactions",
        fields: [
          "transaction_type",
          "quantity_change",
          "reason",
          "created_at",
        ],
        sort: "-created_at",
        limit: 10,
        filter: {},
      },
    },
    {
      name: "Low Stock Alerts",
      icon: "notifications_active",
      color: "#FF1744",
      type: "list",
      width: 6,
      height: 6,
      position_x: 6,
      position_y: 10,
      options: {
        collection: "products",
        fields: ["name", "category", "stock_quantity", "reorder_level", "sku"],
        sort: "stock_quantity",
        limit: 10,
        filter: {
          _and: [
            { stock_quantity: { _lt: 5 } },
            { is_active: { _eq: true } },
          ],
        },
      },
    },
  ];

  for (let i = 0; i < panels.length; i++) {
    const panel = panels[i];
    const result = await api("POST", "/panels", {
      dashboard: dashboardId,
      ...panel,
      show_header: true,
    });
    if (result) {
      console.log(`  OK [${i + 1}/${panels.length}] ${panel.name}`);
    } else {
      console.log(`  FAIL [${i + 1}/${panels.length}] ${panel.name}`);
    }
  }
}

// ── Main ─────────────────────────────────────────────────────────────────────

async function main() {
  console.log("==============================================");
  console.log("  VYTA Insights Dashboard Setup");
  console.log("==============================================");

  await login();

  if (RESET) {
    await resetDashboard();
  }

  const dashboardId = await createDashboard();
  await createPanels(dashboardId);

  console.log("\n==============================================");
  console.log("  Done! Dashboard is ready.");
  console.log(`  Open: ${DIRECTUS_URL}/admin/insights?dashboard=${dashboardId}`);
  console.log("==============================================\n");
}

main().catch((err) => {
  console.error("\nFatal error:", err.message);
  process.exit(1);
});
