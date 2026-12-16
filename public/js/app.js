(() => {
  "use strict";

  const LEADERBOARD_BASE =
    "https://raw.githubusercontent.com/nathanrooy/escapemanhattan-submissions/main/leaderboard";
  const METERS_PER_MILE = 1609.344;

  // base map
  new maplibregl.Map({
    container: "map",
    center: [-73.966, 40.783],
    zoom: 10,
    style: {
      version: 8,
      sources: {
        "esri-light-gray-base": {
          type: "raster",
          tiles: [
            "https://server.arcgisonline.com/ArcGIS/rest/services/Canvas/World_Light_Gray_Base/MapServer/tile/{z}/{y}/{x}",
          ],
          tileSize: 256,
          maxzoom: 16,
          attribution: "Tiles &copy; Esri &mdash; Esri, DeLorme, NAVTEQ",
        },
      },
      layers: [
        {
          id: "basemap",
          type: "raster",
          source: "esri-light-gray-base",
        },
      ],
    },
  });

  const listEl = document.getElementById("leaderboard-list");
  const form = document.getElementById("upload-form");
  const resultEl = document.getElementById("result");

  function escapeHTML(str) {
    return String(str || "")
      .replace(/&/g, "&amp;")
      .replace(/</g, "&lt;")
      .replace(/>/g, "&gt;")
      .replace(/"/g, "&quot;");
  }

  // load leaderboard data from git
  async function loadLeaderboard(category) {
    listEl.textContent = "Loading...";
    try {
      const resp = await fetch(`${LEADERBOARD_BASE}/${category}/page-1.json`);
      if (!resp.ok) throw new Error(`HTTP ${resp.status}`);
      const data = await resp.json();

      listEl.innerHTML = data.entries
        .map((e) => {
          const miles = (e.escape_meters / METERS_PER_MILE).toFixed(2);
          return `<div>#${e.rank} ${escapeHTML(e.athlete_name)} — ${miles} mi</div>`;
        })
        .join("");
    } catch (err) {
      listEl.textContent = `Error: ${err.message}`;
    }
  }

  document.querySelectorAll("[data-category]").forEach((btn) => {
    btn.addEventListener("click", () => loadLeaderboard(btn.dataset.category));
  });

  form.addEventListener("submit", async (ev) => {
    ev.preventDefault();
    resultEl.textContent = "Uploading...";

    try {
      const resp = await fetch("/api/submit", {
        method: "POST",
        body: new FormData(form),
      });
      const data = await resp.json();
      resultEl.textContent = JSON.stringify(data, null, 2);
    } catch (err) {
      resultEl.textContent = `Error: ${err.message}`;
    }
  });

  loadLeaderboard("bike");
})();
