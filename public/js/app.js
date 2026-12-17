(() => {
  "use strict";

  const LEADERBOARD_BASE =
    "https://raw.githubusercontent.com/nathanrooy/escapemanhattan-submissions/main/leaderboard";
  const METERS_PER_MILE = 1609.344;

  // base map
  const map = new maplibregl.Map({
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
  const countBike = document.getElementById("count-bike");
  const countFoot = document.getElementById("count-foot");
  const btnPrev = document.getElementById("btn-prev");
  const btnNext = document.getElementById("btn-next");
  const pageInfo = document.getElementById("page-info");
  const form = document.getElementById("upload-form");
  const resultEl = document.getElementById("result");

  let currentCategory = "bike";
  let currentPage = 1;
  let totalPages = 1;
  let currentEntries = [];
  let selectedId = null;
  let mapReady = false;

  // decode a 1e6-precision Google polyline into GeoJSON [lng, lat] pairs
  function decodePolyline(str) {
    if (!str) return [];
    const coords = [];
    let idx = 0, lat = 0, lng = 0;

    while (idx < str.length) {
      let shift = 0, result = 0, b;
      do {
        b = str.charCodeAt(idx++) - 63;
        result |= (b & 0x1f) << shift;
        shift += 5;
      } while (b >= 0x20);
      lat += result & 1 ? ~(result >> 1) : result >> 1;

      shift = 0;
      result = 0;
      do {
        b = str.charCodeAt(idx++) - 63;
        result |= (b & 0x1f) << shift;
        shift += 5;
      } while (b >= 0x20);
      lng += result & 1 ? ~(result >> 1) : result >> 1;

      coords.push([lng / 1e6, lat / 1e6]);
    }
    return coords;
  }

  function renderPaths() {
    if (!mapReady) return;

    // draw lower ranks first so #1 paints on top
    const features = [...currentEntries]
      .sort((a, b) => b.rank - a.rank)
      .map((e) => ({
        type: "Feature",
        properties: { id: e.id, rank: e.rank },
        geometry: { type: "LineString", coordinates: decodePolyline(e.path_escape) },
      }));

    map.getSource("escape-paths").setData({ type: "FeatureCollection", features });

    // fit map to displayed escape routes
    const bounds = new maplibregl.LngLatBounds();
    features.forEach((f) => f.geometry.coordinates.forEach((pt) => bounds.extend(pt)));
    if (!bounds.isEmpty()) {
      map.fitBounds(bounds, { padding: { top: 48, right: 48, bottom: 48, left: 380 }, maxZoom: 13 });
    }
  }

  map.on("load", () => {
    map.addSource("escape-paths", {
      type: "geojson",
      data: { type: "FeatureCollection", features: [] },
    });
    map.addLayer({
      id: "escape-paths-line",
      type: "line",
      source: "escape-paths",
      layout: { "line-cap": "round", "line-join": "round" },
      paint: {
        "line-color": ["case", ["==", ["get", "rank"], 1], "#e03124", "#2c333b"],
        "line-width": ["case", ["==", ["get", "rank"], 1], 3, 2],
      },
    });
    mapReady = true;
    renderPaths();
  });

  function formatDuration(sec) {
    const s = Math.max(0, Math.round(sec || 0));
    const h = Math.floor(s / 3600);
    const m = Math.floor((s % 3600) / 60);
    const rem = s % 60;
    if (h > 0) return `${h}h ${String(m).padStart(2, "0")}m ${String(rem).padStart(2, "0")}s`;
    return `${m}m ${String(rem).padStart(2, "0")}s`;
  }

  function escapeHTML(str) {
    return String(str || "")
      .replace(/&/g, "&amp;")
      .replace(/</g, "&lt;")
      .replace(/>/g, "&gt;")
      .replace(/"/g, "&quot;");
  }

  function safeURL(raw) {
    try {
      const u = new URL(raw);
      if (u.protocol === "http:" || u.protocol === "https:") return u.href;
    } catch (_) {
      // ignore invalid URL
    }
    return "#";
  }

  function renderList() {
    listEl.innerHTML = currentEntries
      .map((e) => {
        const miles = e.escape_meters / METERS_PER_MILE;
        const pathMiles = e.escape_path_meters / METERS_PER_MILE;
        const eff = e.escape_path_meters > 0 ? (e.escape_meters / e.escape_path_meters) * 100 : 0;
        const details =
          e.id === selectedId
            ? `<div style="padding: 4px 0 6px 14px; font-size: 0.9em;">
                 <div>${escapeHTML(e.title)} (${escapeHTML(e.date)})</div>
                 <div>Path: ${pathMiles.toFixed(2)} mi (${eff.toFixed(1)}% eff)</div>
                 <div>Time: ${formatDuration(e.duration_seconds)}</div>
                 <div><a href="${escapeHTML(safeURL(e.verification_url))}" target="_blank" rel="noopener noreferrer">View Activity</a></div>
               </div>`
            : "";

        return `
          <div data-id="${escapeHTML(e.id)}" style="cursor: pointer; padding: 4px 0;">
            <div>#${e.rank} ${escapeHTML(e.athlete_name)} — ${miles.toFixed(2)} mi</div>
            ${details}
          </div>
        `;
      })
      .join("");

    listEl.querySelectorAll("[data-id]").forEach((row) => {
      row.addEventListener("click", (ev) => {
        if (ev.target.tagName === "A") return;
        const id = row.dataset.id;
        selectedId = selectedId === id ? null : id;
        renderList();
      });
    });
  }

  // load leaderboard data from git
  async function loadLeaderboard(category, page = 1) {
    listEl.textContent = "Loading...";
    try {
      const resp = await fetch(`${LEADERBOARD_BASE}/${category}/page-${page}.json`);
      if (!resp.ok) throw new Error(`HTTP ${resp.status}`);
      const data = await resp.json();

      currentCategory = data.category;
      currentPage = data.page;
      totalPages = data.total_pages;
      currentEntries = data.entries || [];
      selectedId = null;

      countBike.textContent = data.counts?.bike ?? 0;
      countFoot.textContent = data.counts?.foot ?? 0;

      btnPrev.disabled = currentPage <= 1;
      btnNext.disabled = currentPage >= totalPages;
      pageInfo.textContent = `Page ${currentPage} of ${totalPages}`;

      renderList();
      renderPaths();
    } catch (err) {
      listEl.textContent = `Error: ${err.message}`;
    }
  }

  document.querySelectorAll("[data-category]").forEach((btn) => {
    btn.addEventListener("click", () => loadLeaderboard(btn.dataset.category, 1));
  });

  btnPrev.addEventListener("click", () => {
    if (currentPage > 1) loadLeaderboard(currentCategory, currentPage - 1);
  });
  btnNext.addEventListener("click", () => {
    if (currentPage < totalPages) loadLeaderboard(currentCategory, currentPage + 1);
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
