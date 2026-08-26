const $ = (id) => document.getElementById(id);

function page(entries) {
  const cards = $("overview-cards");
  cards.innerHTML = "";
  for (const [label, value, danger] of entries) {
    const card = document.createElement("div");
    card.className = "card" + (danger ? " danger" : "");
    card.innerHTML = `<div class="label">${label}</div><div class="value">${value}</div>`;
    cards.appendChild(card);
  }
}

async function api(path, options) {
  const response = await fetch(path, options);
  return response.json();
}

async function refresh() {
  const state = await api("/api/state");
  const data = state.data || {};
  const zone = data.zone || {};
  const slew = data.slew || {};
  const hoist = data.hoist || {};
  const wind = data.wind || {};
  const limit = data.limit || {};
  page([
    ["塔吊数量", Object.keys(data.cluster ? data.cluster.positions || {} : {}).length],
    ["分区占用", (zone.occupants || []).length, zone.conflict],
    ["冲突闩锁", zone.latch ? "锁定" : "释放", zone.latch],
    ["回转状态", slew.moving ? "运转" : "停止", wind.active],
    ["落钩状态", hoist.hook_lowered ? "已落钩" : "未落钩"],
    ["制动状态", hoist.brake_engaged ? "抱闸" : "松闸"],
    ["风速", (wind.level || 0) + " m/s", wind.active],
    ["限位闩锁", limit.latch ? "锁定" : "释放", limit.latch],
    ["审计记录", data.audit || 0],
  ]);
  $("crane-data").textContent = JSON.stringify(data.cluster || {}, null, 2);
  $("zone-data").textContent = JSON.stringify(zone, null, 2);
  $("hoist-data").textContent = JSON.stringify(hoist, null, 2);
  const alarms = await api("/api/audit?limit=30");
  $("alarm-data").textContent = JSON.stringify(alarms.data || [], null, 2);
}

document.querySelectorAll("#nav button").forEach((button) => {
  button.addEventListener("click", () => {
    document.querySelectorAll("#nav button").forEach((item) => item.classList.remove("active"));
    button.classList.add("active");
    document.querySelectorAll("main section").forEach((section) => section.classList.add("hidden"));
    $("page-" + button.dataset.page).classList.remove("hidden");
  });
});

$("survey-btn").addEventListener("click", async () => {
  await api("/api/cluster/survey", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ cranes: { "crane-1": { x: 0, y: 0 }, "crane-2": { x: 82, y: 0 } } }),
  });
  refresh();
});

$("clear-conflict-btn").addEventListener("click", async () => {
  await api("/api/zone/clear", { method: "POST", headers: { "Content-Type": "application/json" }, body: "{}" });
  refresh();
});

$("lower-btn").addEventListener("click", async () => {
  await api("/api/crane/command", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ source: "cab", action: "lower", axis: "hoist" }),
  });
  refresh();
});

setInterval(refresh, 3000);
refresh();
