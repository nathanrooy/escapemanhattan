(() => {
  "use strict";

  const LEADERBOARD_BASE =
    "https://raw.githubusercontent.com/nathanrooy/escapemanhattan-submissions/main/leaderboard";
  const GEOFENCE_URL =
    "https://raw.githubusercontent.com/nathanrooy/escapemanhattan/main/internal/geo/geofence.csv";
  const METERS_PER_MILE = 1609.344;
  const EARTH_RADIUS_M = 6371000;
  const DTOR = Math.PI / 180;

  // base map
  const map = new maplibregl.Map({
    container: "map",
    center: [-73.966, 40.783],
    zoom: 10,
    minZoom: 4,
    maxZoom: 17,
    attributionControl: false,
    style: {
      version: 8,
      glyphs: `${window.location.origin}/fonts/{fontstack}/{range}.pbf`,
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
          paint: { "raster-saturation": -0.2, "raster-contrast": 0.04 },
        },
      ],
    },
  });

  map.addControl(new maplibregl.AttributionControl({ compact: true }), "top-right");
  const collapseAttribution = () => {
    const el = document.querySelector(".maplibregl-ctrl-attrib");
    if (el) {
      el.classList.remove("maplibregl-compact-show");
      el.removeAttribute("open");
    }
  };
  collapseAttribution();
  map.once("load", collapseAttribution);

  const panelEl = document.getElementById("overlay-panel");
  const panelBody = document.getElementById("panel-body");
  const btnCollapse = document.getElementById("btn-collapse");
  const collapsedSummary = document.getElementById("collapsed-summary");
  const collapsedRecord = document.getElementById("collapsed-record");
  const listEl = document.getElementById("leaderboard-list");
  const countBike = document.getElementById("count-bike");
  const countFoot = document.getElementById("count-foot");
  const recordDistEl = document.getElementById("record-distance");
  const btnPrev = document.getElementById("btn-prev");
  const btnNext = document.getElementById("btn-next");
  const pageInfo = document.getElementById("page-info");
  const btnResetView = document.getElementById("btn-reset-view");
  const btnZoomIn = document.getElementById("btn-zoom-in");
  const btnZoomOut = document.getElementById("btn-zoom-out");
  const btnSubmitOpen = document.getElementById("btn-submit-open");
  const modalSubmit = document.getElementById("modal-submit");
  const btnRules = document.getElementById("btn-rules");
  const modalRules = document.getElementById("modal-rules");
  const form = document.getElementById("upload-form");
  const gpxInput = document.getElementById("gpx-input");
  const dropzone = document.getElementById("dropzone");
  const dropzoneLabel = document.getElementById("dropzone-label");
  const dropzoneMeta = document.getElementById("dropzone-meta");
  const btnSubmitSend = document.getElementById("btn-submit-send");
  const statusEl = document.getElementById("submit-status");

  let currentCategory = "bike";
  let currentPage = 1;
  let totalPages = 1;
  let currentRecordMeters = 0;
  let currentEntries = [];
  let selectedId = null;
  let hoveredId = null;
  let endpointMarkers = [];
  let crowMarker = null;
  let manhattanMarker = null;
  let geofenceRing = [];
  let mapReady = false;
  let loadSeq = 0;
  const frontierCache = new Map();
  const pageCache = new Map();

  const emptyFC = () => ({ type: "FeatureCollection", features: [] });

  function getFitPadding() {
    const collapsed = panelEl.classList.contains("collapsed");
    if (window.innerWidth <= 768) {
      return { top: 48, right: 32, bottom: collapsed ? 96 : Math.round(window.innerHeight * 0.54), left: 32 };
    }
    return { top: 64, right: 64, bottom: 64, left: collapsed ? 64 : 424 };
  }

  function fitToOverview() {
    if (!mapReady) return;
    const ring = frontierCache.get(currentRecordMeters);
    const bounds = new maplibregl.LngLatBounds();
    if (ring && ring.length) {
      ring.forEach((pt) => bounds.extend(pt));
    } else if (currentEntries.length) {
      currentEntries.forEach((e) => e._escape.forEach((pt) => bounds.extend(pt)));
    } else if (geofenceRing.length) {
      geofenceRing.forEach((pt) => bounds.extend(pt));
    }
    if (!bounds.isEmpty()) {
      map.fitBounds(bounds, { padding: getFitPadding(), duration: 300, maxZoom: 12.5 });
    }
  }

  function haversineMeters(lng1, lat1, lng2, lat2) {
    const dLat = (lat2 - lat1) * DTOR;
    const dLng = (lng2 - lng1) * DTOR;
    const a =
      Math.sin(dLat / 2) ** 2 +
      Math.cos(lat1 * DTOR) * Math.cos(lat2 * DTOR) * Math.sin(dLng / 2) ** 2;
    return EARTH_RADIUS_M * 2 * Math.atan2(Math.sqrt(a), Math.sqrt(Math.max(0, 1 - a)));
  }

  function pointInPolygon(lng, lat, poly) {
    let inside = false;
    for (let i = 0, j = poly.length - 1; i < poly.length; j = i++) {
      const [xi, yi] = poly[i];
      const [xj, yj] = poly[j];
      if ((yi > lat) !== (yj > lat) && lng < ((xj - xi) * (lat - yi)) / (yj - yi) + xi) {
        inside = !inside;
      }
    }
    return inside;
  }

  function destinationPoint(lng, lat, bearing, distMeters) {
    const phi1 = lat * DTOR;
    const lam1 = lng * DTOR;
    const dr = distMeters / EARTH_RADIUS_M;
    const sinPhi1 = Math.sin(phi1);
    const cosPhi1 = Math.cos(phi1);
    const sinDr = Math.sin(dr);
    const cosDr = Math.cos(dr);
    const phi2 = Math.asin(sinPhi1 * cosDr + cosPhi1 * sinDr * Math.cos(bearing));
    const lam2 = lam1 + Math.atan2(Math.sin(bearing) * sinDr * cosPhi1, cosDr - sinPhi1 * Math.sin(phi2));
    return [lam2 / DTOR, phi2 / DTOR];
  }

  function distanceToManhattan(lng, lat, poly) {
    let best = Infinity;
    for (let i = 0; i < poly.length; i++) {
      const d = haversineMeters(lng, lat, poly[i][0], poly[i][1]);
      if (d < best) best = d;
    }
    return best;
  }

  // compute exact geodesic equidistant contour around Manhattan at radiusMeters
  function computeFrontierRing(poly, radiusMeters, samples = 180) {
    const n = poly.length > 1 && poly[0][0] === poly[poly.length - 1][0] && poly[0][1] === poly[poly.length - 1][1]
      ? poly.length - 1
      : poly.length;
    const open = poly.slice(0, n);

    let cx = 0, cy = 0;
    for (const [x, y] of open) {
      cx += x;
      cy += y;
    }
    cx /= n;
    cy /= n;

    let maxR = 0;
    for (const [x, y] of open) {
      maxR = Math.max(maxR, haversineMeters(cx, cy, x, y));
    }

    const out = [];
    for (let i = 0; i < samples; i++) {
      const brg = (2 * Math.PI * i) / samples;
      let lo = 0;
      for (let r = maxR + 250; r >= 0; r -= 250) {
        const [px, py] = destinationPoint(cx, cy, brg, r);
        if (pointInPolygon(px, py, open)) {
          lo = r;
          break;
        }
      }
      let hi = maxR + radiusMeters + 5000;
      let pt = [cx, cy];
      for (let it = 0; it < 22; it++) {
        const mid = 0.5 * (lo + hi);
        pt = destinationPoint(cx, cy, brg, mid);
        if (pointInPolygon(pt[0], pt[1], open) || distanceToManhattan(pt[0], pt[1], open) < radiusMeters) {
          lo = mid;
        } else {
          hi = mid;
        }
      }
      out.push(pt);
    }
    out.push(out[0]);
    return out;
  }

  // split frontier ring into left-to-right upper (W->N->E) and lower (W->S->E) arcs
  // with clearance around #1's peak so curved text always sits cleanly outside the ring
  function buildFrontierLabelArcs(ring, peakPoint) {
    const n = ring.length > 1 && ring[0][0] === ring[ring.length - 1][0] && ring[0][1] === ring[ring.length - 1][1]
      ? ring.length - 1
      : ring.length;
    if (n < 40) return { upper: [ring], lower: [] };

    let peakIdx = -1;
    if (peakPoint) {
      let bestDist = Infinity;
      for (let i = 0; i < n; i++) {
        const d = haversineMeters(ring[i][0], ring[i][1], peakPoint[0], peakPoint[1]);
        if (d < bestDist) {
          bestDist = d;
          peakIdx = i;
        }
      }
    }

    const gap = Math.max(6, Math.round(n * 0.05));
    const minArc = Math.max(5, Math.round(n * 0.03));
    const nearPeak = (idx) => peakIdx >= 0 && Math.min(Math.abs(idx - peakIdx), n - Math.abs(idx - peakIdx)) <= gap;

    const splitByClearance = (indices) => {
      const arcs = [];
      let cur = [];
      for (const idx of indices) {
        if (nearPeak(idx)) {
          if (cur.length >= minArc) arcs.push(cur);
          cur = [];
        } else {
          cur.push(ring[idx]);
        }
      }
      if (cur.length >= minArc) arcs.push(cur);
      return arcs;
    };

    const q = Math.round(n / 4);
    const pad = Math.max(2, Math.round(n * 0.015));

    const upperIdx = [];
    for (let i = 3 * q + pad; i < n; i++) upperIdx.push(i);
    for (let i = 0; i <= q - pad; i++) upperIdx.push(i);

    const lowerIdx = [];
    for (let i = 3 * q - pad; i >= q + pad; i--) lowerIdx.push(i);

    return { upper: splitByClearance(upperIdx), lower: splitByClearance(lowerIdx) };
  }

  function renderFrontier() {
    if (!mapReady) return;
    if (geofenceRing.length < 3 || currentRecordMeters <= 0) {
      map.getSource("frontier-ring").setData(emptyFC());
      map.getSource("frontier-label-upper").setData(emptyFC());
      map.getSource("frontier-label-lower").setData(emptyFC());
      return;
    }

    let ring = frontierCache.get(currentRecordMeters);
    if (!ring) {
      ring = computeFrontierRing(geofenceRing, currentRecordMeters);
      frontierCache.set(currentRecordMeters, ring);
    }

    map.getSource("frontier-ring").setData({
      type: "Feature",
      properties: {},
      geometry: { type: "LineString", coordinates: ring },
    });

    const leader = currentEntries.find((e) => e.rank === 1);
    const leaderPeak = leader && leader._escape.length ? leader._escape[leader._escape.length - 1] : null;
    const { upper, lower } = buildFrontierLabelArcs(ring, leaderPeak);
    const label = `RECORD FRONTIER · ${(currentRecordMeters / METERS_PER_MILE).toFixed(2)} MI`;
    const toFC = (arcs) => ({
      type: "FeatureCollection",
      features: arcs.map((coords) => ({
        type: "Feature",
        properties: { label },
        geometry: { type: "LineString", coordinates: coords },
      })),
    });
    map.getSource("frontier-label-upper").setData(toFC(upper));
    map.getSource("frontier-label-lower").setData(toFC(lower));
  }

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
        geometry: { type: "LineString", coordinates: e._escape },
      }));

    map.getSource("escape-paths").setData({ type: "FeatureCollection", features });
  }

  function shortAthleteName(name) {
    const parts = (name || "").trim().split(/\s+/);
    if (parts.length <= 1) return parts[0] || "Athlete";
    return `${parts[0]} ${parts[parts.length - 1][0]}.`;
  }

  function clearEndpointMarkers() {
    endpointMarkers.forEach((m) => m.marker.remove());
    endpointMarkers = [];
  }

  function updateLabelCollisions() {
    if (!mapReady) return;
    const placed = [];
    const activeId = hoveredId || selectedId;

    const ordered = [...endpointMarkers].sort((a, b) => {
      if (a.entry.id === activeId) return -1;
      if (b.entry.id === activeId) return 1;
      return a.entry.rank - b.entry.rank;
    });

    for (const item of ordered) {
      const proj = map.project(item.point);
      const halfW = (item.el.offsetWidth || 86) / 2 + 2;
      const h = item.el.offsetHeight || 20;
      // matches anchor="bottom" with offset=[0, -8]
      const box = { x1: proj.x - halfW, y1: proj.y - 8 - h - 2, x2: proj.x + halfW, y2: proj.y - 6 };
      const collides = placed.some((b) => !(box.x2 < b.x1 || box.x1 > b.x2 || box.y2 < b.y1 || box.y1 > b.y2));
      if (collides && item.entry.id !== activeId) {
        item.el.style.visibility = "hidden";
      } else {
        item.el.style.visibility = "visible";
        placed.push(box);
      }
    }
  }

  function renderEndpointMarkers() {
    clearEndpointMarkers();
    if (!mapReady) return;

    currentEntries.forEach((entry) => {
      const furthest = entry._escape[entry._escape.length - 1];
      if (!furthest) return;

      const el = document.createElement("div");
      el.className = `map-pill${entry.rank === 1 ? " rank-1" : ""}`;
      el.innerHTML =
        `<span class="map-pill-rank">#${entry.rank}</span>` +
        `<span class="map-pill-name">${escapeHTML(shortAthleteName(entry.athlete_name))}</span>`;

      el.addEventListener("mouseenter", () => {
        hoveredId = entry.id;
        syncSelection();
      });
      el.addEventListener("mouseleave", () => {
        if (hoveredId === entry.id) {
          hoveredId = null;
          syncSelection();
        }
      });
      el.addEventListener("click", (ev) => {
        ev.stopPropagation();
        selectEntry(entry.id);
      });

      const marker = new maplibregl.Marker({
        element: el,
        anchor: "bottom",
        offset: [0, -8],
      })
        .setLngLat(furthest)
        .addTo(map);

      endpointMarkers.push({ entry, el, marker, point: furthest });
    });

    updateLabelCollisions();
  }

  function syncSelection() {
    if (!mapReady) return;

    const activeId = hoveredId || selectedId;
    const active = currentEntries.find((e) => e.id === activeId);
    if (!active) {
      map.setPaintProperty("escape-paths-line", "line-opacity", ["case", ["==", ["get", "rank"], 1], 0.82, 0.55]);
      map.getSource("active-path").setData(emptyFC());
      map.getSource("context-paths").setData(emptyFC());
      map.getSource("crow-line").setData(emptyFC());
      map.getSource("crow-points").setData(emptyFC());
      if (crowMarker) {
        crowMarker.remove();
        crowMarker = null;
      }
    } else {
      map.setPaintProperty("escape-paths-line", "line-opacity", 0.16);
      map.getSource("active-path").setData({
        type: "Feature",
        properties: { id: active.id },
        geometry: { type: "LineString", coordinates: active._escape },
      });

      const contextFeatures = [];
      if (active._before.length > 1) {
        contextFeatures.push({
          type: "Feature",
          properties: { role: "before" },
          geometry: { type: "LineString", coordinates: active._before },
        });
      }
      if (active._after.length > 1) {
        contextFeatures.push({
          type: "Feature",
          properties: { role: "after" },
          geometry: { type: "LineString", coordinates: active._after },
        });
      }
      map.getSource("context-paths").setData({ type: "FeatureCollection", features: contextFeatures });

      const furthest = active._escape[active._escape.length - 1];
      if (active.point_manhattan && furthest) {
        map.getSource("crow-line").setData({
          type: "Feature",
          properties: {},
          geometry: { type: "LineString", coordinates: [active.point_manhattan, furthest] },
        });
        map.getSource("crow-points").setData({
          type: "FeatureCollection",
          features: [
            { type: "Feature", properties: { role: "contact" }, geometry: { type: "Point", coordinates: active.point_manhattan } },
            { type: "Feature", properties: { role: "farthest" }, geometry: { type: "Point", coordinates: furthest } },
          ],
        });
        if (crowMarker) crowMarker.remove();
        const mid = [
          (active.point_manhattan[0] + furthest[0]) / 2,
          (active.point_manhattan[1] + furthest[1]) / 2,
        ];
        const crowEl = document.createElement("div");
        crowEl.className = "crow-badge";
        crowEl.textContent = `${(active.escape_meters / METERS_PER_MILE).toFixed(2)} MI`;
        crowMarker = new maplibregl.Marker({ element: crowEl, anchor: "center" }).setLngLat(mid).addTo(map);
      } else {
        map.getSource("crow-line").setData(emptyFC());
        map.getSource("crow-points").setData(emptyFC());
        if (crowMarker) {
          crowMarker.remove();
          crowMarker = null;
        }
      }
    }

    endpointMarkers.forEach((m) => {
      const isActive = m.entry.id === activeId;
      m.el.classList.toggle("active", isActive);
      m.el.classList.toggle("dimmed", Boolean(activeId) && !isActive);
    });
    updateLabelCollisions();
  }

  function parseHash() {
    const parts = window.location.hash.replace(/^#\/?/, "").split("/").filter(Boolean);
    const category = parts[0] === "foot" ? "foot" : "bike";
    let id = null;
    if (parts[1]) {
      try { id = decodeURIComponent(parts[1]); } catch (_) { id = parts[1]; }
    }
    return { category, id };
  }

  function updateHash() {
    const next = selectedId
      ? `#${currentCategory}/${encodeURIComponent(selectedId)}`
      : currentCategory === "bike" ? "" : `#${currentCategory}`;
    if (window.location.hash !== next) {
      const url = next || `${window.location.pathname}${window.location.search}`;
      history.replaceState(null, "", url);
    }
  }

  function fitSelected() {
    if (!mapReady || !selectedId) return;
    const active = currentEntries.find((e) => e.id === selectedId);
    if (!active) return;
    const bounds = new maplibregl.LngLatBounds();
    active._escape.forEach((pt) => bounds.extend(pt));
    if (active.point_manhattan) bounds.extend(active.point_manhattan);
    if (!bounds.isEmpty()) {
      map.fitBounds(bounds, { padding: getFitPadding(), duration: 300, maxZoom: 13.5 });
    }
  }

  function selectEntry(id, resetOnDeselect = false) {
    selectedId = selectedId === id ? null : id;
    updateHash();
    renderList();
    syncSelection();
    if (selectedId) fitSelected();
    else if (resetOnDeselect) fitToOverview();
  }

  async function loadGeofence() {
    try {
      const resp = await fetch(GEOFENCE_URL);
      if (!resp.ok) throw new Error(`HTTP ${resp.status}`);
      const text = await resp.text();
      const ring = text
        .trim()
        .split(/\r?\n/)
        .map((line) => line.split(",").map(Number));
      if (ring.length > 2) {
        if (ring[0][0] !== ring[ring.length - 1][0] || ring[0][1] !== ring[ring.length - 1][1]) {
          ring.push(ring[0]);
        }
        geofenceRing = ring;
        map.getSource("geofence").setData({
          type: "Feature",
          properties: {},
          geometry: { type: "Polygon", coordinates: [ring] },
        });
        if (!manhattanMarker) {
          const tag = document.createElement("div");
          tag.className = "manhattan-tag";
          tag.textContent = "MANHATTAN";
          manhattanMarker = new maplibregl.Marker({ element: tag, anchor: "center" })
            .setLngLat([-73.966, 40.783])
            .addTo(map);
        }
        renderFrontier();
        if (!selectedId) fitToOverview();
      }
    } catch (err) {
      console.error("Failed to load geofence:", err);
    }
  }

  map.on("load", () => {
    map.addSource("geofence", { type: "geojson", data: emptyFC() });
    map.addSource("frontier-ring", { type: "geojson", data: emptyFC() });
    map.addSource("frontier-label-upper", { type: "geojson", data: emptyFC() });
    map.addSource("frontier-label-lower", { type: "geojson", data: emptyFC() });
    map.addSource("context-paths", { type: "geojson", data: emptyFC() });
    map.addSource("escape-paths", { type: "geojson", data: emptyFC() });
    map.addSource("active-path", { type: "geojson", data: emptyFC() });
    map.addSource("crow-line", { type: "geojson", data: emptyFC() });
    map.addSource("crow-points", { type: "geojson", data: emptyFC() });

    map.addLayer({
      id: "geofence-fill",
      type: "fill",
      source: "geofence",
      paint: { "fill-color": "#e03124", "fill-opacity": 0.16 },
    });
    map.addLayer({
      id: "geofence-outline",
      type: "line",
      source: "geofence",
      paint: { "line-color": "#e03124", "line-width": 1.6, "line-opacity": 0.85 },
    });
    map.addLayer({
      id: "frontier-ring-halo",
      type: "line",
      source: "frontier-ring",
      paint: { "line-color": "#e03124", "line-width": 5, "line-opacity": 0.08 },
    });
    map.addLayer({
      id: "frontier-ring-line",
      type: "line",
      source: "frontier-ring",
      paint: {
        "line-color": "#e03124",
        "line-width": 2,
        "line-opacity": 0.85,
        "line-dasharray": [6, 4],
      },
    });
    const labelLayout = {
      "symbol-placement": "line",
      "symbol-spacing": 440,
      "text-field": ["get", "label"],
      "text-font": ["noto-sans-bold"],
      "text-size": ["interpolate", ["linear"], ["zoom"], 6, 9, 10, 10.5, 13, 11.5],
      "text-letter-spacing": 0.16,
      "text-keep-upright": true,
      "text-rotation-alignment": "map",
      "text-pitch-alignment": "map",
      "text-max-angle": 30,
      "text-padding": 10,
    };
    const labelPaint = {
      "text-color": "#e03124",
      "text-opacity": 0.9,
      "text-halo-color": "rgba(244, 243, 240, 0.85)",
      "text-halo-width": 1.6,
      "text-halo-blur": 0.5,
    };
    map.addLayer({
      id: "frontier-label-upper-layer",
      type: "symbol",
      source: "frontier-label-upper",
      layout: { ...labelLayout, "text-offset": [0, -1.25] },
      paint: labelPaint,
    });
    map.addLayer({
      id: "frontier-label-lower-layer",
      type: "symbol",
      source: "frontier-label-lower",
      layout: { ...labelLayout, "text-offset": [0, 1.25] },
      paint: labelPaint,
    });
    map.addLayer({
      id: "escape-paths-line",
      type: "line",
      source: "escape-paths",
      layout: { "line-cap": "round", "line-join": "round" },
      paint: {
        "line-color": ["case", ["==", ["get", "rank"], 1], "#24201c", "#4c463f"],
        "line-width": ["case", ["==", ["get", "rank"], 1], 3.0, 2.2],
        "line-opacity": ["case", ["==", ["get", "rank"], 1], 0.82, 0.55],
      },
    });
    map.addLayer({
      id: "escape-paths-hit",
      type: "line",
      source: "escape-paths",
      paint: { "line-width": 14, "line-opacity": 0 },
    });
    map.addLayer({
      id: "context-paths-casing",
      type: "line",
      source: "context-paths",
      layout: { "line-cap": "round", "line-join": "round" },
      paint: { "line-color": "#fbfaf7", "line-width": 4.8, "line-opacity": 0.78 },
    });
    map.addLayer({
      id: "context-paths-line",
      type: "line",
      source: "context-paths",
      layout: { "line-cap": "round", "line-join": "round" },
      paint: { "line-color": "#4f5d6e", "line-width": 2.4, "line-opacity": 0.82 },
    });
    map.addLayer({
      id: "active-path-casing",
      type: "line",
      source: "active-path",
      layout: { "line-cap": "round", "line-join": "round" },
      paint: { "line-color": "#fbfaf7", "line-width": 6.5, "line-opacity": 0.85 },
    });
    map.addLayer({
      id: "active-path-line",
      type: "line",
      source: "active-path",
      layout: { "line-cap": "round", "line-join": "round" },
      paint: { "line-color": "#e03124", "line-width": 3.5 },
    });
    map.addLayer({
      id: "crow-line-layer",
      type: "line",
      source: "crow-line",
      paint: { "line-color": "#e03124", "line-width": 2, "line-opacity": 0.9, "line-dasharray": [4, 4] },
    });
    map.addLayer({
      id: "crow-points-layer",
      type: "circle",
      source: "crow-points",
      paint: {
        "circle-radius": ["case", ["==", ["get", "role"], "farthest"], 5.5, 4.5],
        "circle-color": ["case", ["==", ["get", "role"], "farthest"], "#e03124", "#fbfaf7"],
        "circle-stroke-color": "#e03124",
        "circle-stroke-width": 2.2,
      },
    });

    map.on("mousemove", "escape-paths-hit", (ev) => {
      const feat = ev.features && ev.features[0];
      if (!feat) return;
      map.getCanvas().style.cursor = "pointer";
      if (hoveredId !== feat.properties.id) {
        hoveredId = feat.properties.id;
        syncSelection();
      }
    });
    map.on("mouseleave", "escape-paths-hit", () => {
      map.getCanvas().style.cursor = "";
      if (hoveredId !== null) {
        hoveredId = null;
        syncSelection();
      }
    });
    map.on("click", "escape-paths-hit", (ev) => {
      const feat = ev.features && ev.features[0];
      if (feat) selectEntry(feat.properties.id);
    });
    map.on("click", (ev) => {
      const hits = map.queryRenderedFeatures(ev.point, { layers: ["escape-paths-hit"] });
      if (hits.length === 0 && selectedId !== null) selectEntry(null);
    });
    map.on("moveend", updateLabelCollisions);
    map.on("zoomend", updateLabelCollisions);

    mapReady = true;
    loadGeofence();
    renderPaths();
    renderEndpointMarkers();
    syncSelection();
    if (selectedId) fitSelected();
    else if (currentEntries.length) fitToOverview();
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
        const isSelected = e.id === selectedId;
        const rankStr = String(e.rank).padStart(2, "0");

        const details = isSelected
          ? `<div class="lb-details">
               <div class="detail-grid">
                 <div class="detail-cell">
                   <span class="detail-k">Escape Distance</span>
                   <span class="detail-v mono">${miles.toFixed(2)} mi</span>
                 </div>
                 <div class="detail-cell">
                   <span class="detail-k">Escape Path</span>
                   <span class="detail-v mono">${pathMiles.toFixed(2)} mi</span>
                 </div>
                 <div class="detail-cell">
                   <span class="detail-k">Efficiency</span>
                   <span class="detail-v mono">${eff.toFixed(1)}%</span>
                 </div>
                 <div class="detail-cell">
                   <span class="detail-k">Elapsed Time</span>
                   <span class="detail-v mono">${formatDuration(e.duration_seconds)}</span>
                 </div>
               </div>
               <a class="verify-link" href="${escapeHTML(safeURL(e.verification_url))}" target="_blank" rel="noopener noreferrer">View Activity ↗</a>
             </div>`
          : "";

        return `
          <div class="lb-item${isSelected ? " selected" : ""}" data-id="${escapeHTML(e.id)}" data-rank="${e.rank}">
            <div class="lb-row">
              <div class="lb-rank">${rankStr}</div>
              <div class="lb-main">
                <div class="lb-athlete">${escapeHTML(e.athlete_name)}</div>
                <div class="lb-meta">${escapeHTML(e.title)} · ${escapeHTML(e.date)}</div>
              </div>
              <div class="lb-metrics">
                <div class="lb-dist mono">${miles.toFixed(2)} mi</div>
                <div class="lb-eff mono">${eff.toFixed(1)}% eff</div>
              </div>
            </div>
            ${details}
          </div>
        `;
      })
      .join("");

    listEl.querySelectorAll("[data-id]").forEach((row) => {
      row.addEventListener("mouseenter", () => {
        hoveredId = row.dataset.id;
        syncSelection();
      });
      row.addEventListener("mouseleave", () => {
        if (hoveredId === row.dataset.id) {
          hoveredId = null;
          syncSelection();
        }
      });
      row.addEventListener("click", (ev) => {
        if (ev.target.tagName === "A") return;
        selectEntry(row.dataset.id, true);
      });
    });
  }

  async function fetchLeaderboardPage(category, page) {
    const key = `${category}:${page}`;
    if (pageCache.has(key)) return pageCache.get(key);

    const resp = await fetch(`${LEADERBOARD_BASE}/${category}/page-${page}.json`);
    if (!resp.ok) throw new Error(`HTTP ${resp.status}`);
    const data = await resp.json();
    const parsed = {
      ...data,
      entries: (data.entries || []).map((e) => ({
        ...e,
        _escape: decodePolyline(e.path_escape),
        _before: decodePolyline(e.path_before),
        _after: decodePolyline(e.path_after),
      })),
    };
    pageCache.set(key, parsed);
    return parsed;
  }

  // load leaderboard data from git
  async function loadLeaderboard(category, page = 1, targetId = null) {
    const seq = ++loadSeq;
    if (!pageCache.has(`${category}:${page}`)) {
      listEl.textContent = "Loading...";
    }
    try {
      let data = await fetchLeaderboardPage(category, page);

      if (targetId && !data.entries.some((e) => e.id === targetId)) {
        for (let p = 1; p <= data.total_pages; p++) {
          if (p === page) continue;
          try {
            const candidate = await fetchLeaderboardPage(category, p);
            if (candidate.entries.some((e) => e.id === targetId)) {
              data = candidate;
              break;
            }
          } catch (_) {
            // continue searching remaining pages
          }
        }
      }
      if (seq !== loadSeq) return;

      currentCategory = data.category;
      currentPage = data.page;
      totalPages = data.total_pages;
      currentRecordMeters = data.record_meters || 0;
      hoveredId = null;
      currentEntries = data.entries;
      selectedId = targetId && currentEntries.some((e) => e.id === targetId) ? targetId : null;

      countBike.textContent = data.counts?.bike ?? 0;
      countFoot.textContent = data.counts?.foot ?? 0;
      recordDistEl.textContent = currentRecordMeters > 0
        ? `${(currentRecordMeters / METERS_PER_MILE).toFixed(2)} mi`
        : "—";
      collapsedRecord.textContent = currentRecordMeters > 0
        ? `${currentCategory.toUpperCase()} #1 · ${(currentRecordMeters / METERS_PER_MILE).toFixed(2)} mi`
        : currentCategory.toUpperCase();
      document.querySelectorAll("[data-category]").forEach((btn) => {
        btn.classList.toggle("active", btn.dataset.category === currentCategory);
      });

      btnPrev.disabled = currentPage <= 1;
      btnNext.disabled = currentPage >= totalPages;
      pageInfo.textContent = `Page ${currentPage} of ${totalPages}`;

      updateHash();
      renderList();
      renderPaths();
      renderEndpointMarkers();
      renderFrontier();
      syncSelection();
      if (selectedId) {
        fitSelected();
        const row = listEl.querySelector(`[data-id="${CSS.escape(selectedId)}"]`);
        if (row) row.scrollIntoView({ block: "nearest" });
      } else {
        fitToOverview();
      }
    } catch (err) {
      if (seq === loadSeq) listEl.textContent = `Error: ${err.message}`;
    }
  }

  btnCollapse.addEventListener("click", () => {
    const collapsed = panelEl.classList.toggle("collapsed");
    panelBody.hidden = collapsed;
    collapsedSummary.hidden = !collapsed;
    btnCollapse.setAttribute("aria-expanded", String(!collapsed));
    btnCollapse.title = collapsed ? "Expand leaderboard" : "Collapse leaderboard";
  });

  document.querySelectorAll("[data-category]").forEach((btn) => {
    btn.addEventListener("click", () => loadLeaderboard(btn.dataset.category, 1));
  });

  btnResetView.addEventListener("click", () => {
    selectedId = null;
    hoveredId = null;
    updateHash();
    renderList();
    syncSelection();
    fitToOverview();
  });
  btnZoomIn.addEventListener("click", () => map.zoomIn({ duration: 180 }));
  btnZoomOut.addEventListener("click", () => map.zoomOut({ duration: 180 }));

  btnPrev.addEventListener("click", () => {
    if (currentPage > 1) loadLeaderboard(currentCategory, currentPage - 1);
  });
  btnNext.addEventListener("click", () => {
    if (currentPage < totalPages) loadLeaderboard(currentCategory, currentPage + 1);
  });

  function openModal(el) { el.hidden = false; }
  function closeModal(el) { el.hidden = true; }

  btnSubmitOpen.addEventListener("click", () => {
    statusEl.hidden = true;
    const radio = form.querySelector(`input[name="category"][value="${currentCategory}"]`);
    if (radio) radio.checked = true;
    openModal(modalSubmit);
  });
  btnRules.addEventListener("click", () => openModal(modalRules));

  document.querySelectorAll("[data-close-modal]").forEach((btn) => {
    btn.addEventListener("click", () => closeModal(document.getElementById(btn.dataset.closeModal)));
  });
  document.querySelectorAll(".modal-backdrop").forEach((bg) => {
    bg.addEventListener("click", (ev) => {
      if (ev.target === bg) closeModal(bg);
    });
  });
  document.addEventListener("keydown", (ev) => {
    if (ev.key !== "Escape") return;
    const open = document.querySelectorAll(".modal-backdrop:not([hidden])");
    if (open.length) open.forEach(closeModal);
    else if (selectedId !== null) selectEntry(null);
  });

  function updateDropzone(file) {
    if (!file) {
      dropzoneLabel.innerHTML = "Drop a <code>.gpx</code> file here or click to browse";
      dropzoneMeta.textContent = "Single activity file · Must contain timestamps & touch Manhattan";
      return;
    }
    const sizeText = file.size > 1024 * 1024
      ? `${(file.size / (1024 * 1024)).toFixed(2)} MB`
      : `${(file.size / 1024).toFixed(1)} KB`;
    dropzoneLabel.textContent = file.name;
    dropzoneMeta.textContent = `${sizeText} · Ready to upload`;
  }

  gpxInput.addEventListener("change", () => updateDropzone(gpxInput.files?.[0]));
  dropzone.addEventListener("dragover", (ev) => {
    ev.preventDefault();
    dropzone.classList.add("dragover");
  });
  dropzone.addEventListener("dragleave", () => dropzone.classList.remove("dragover"));
  dropzone.addEventListener("drop", (ev) => {
    ev.preventDefault();
    dropzone.classList.remove("dragover");
    const file = ev.dataTransfer?.files?.[0];
    if (file) {
      const dt = new DataTransfer();
      dt.items.add(file);
      gpxInput.files = dt.files;
      updateDropzone(file);
    }
  });

  async function maybeGzipFile(file) {
    if (!file || typeof CompressionStream === "undefined") return null;
    try {
      const head = new Uint8Array(await file.slice(0, 2).arrayBuffer());
      if (head[0] === 0x1f && head[1] === 0x8b) return null;
      const stream = file.stream().pipeThrough(new CompressionStream("gzip"));
      return await new Response(stream).blob();
    } catch (_) {
      return null;
    }
  }

  form.addEventListener("submit", async (ev) => {
    ev.preventDefault();
    statusEl.hidden = true;
    btnSubmitSend.disabled = true;
    btnSubmitSend.textContent = "Submitting...";

    try {
      const formData = new FormData(form);
      const file = gpxInput.files?.[0];
      const gzBlob = await maybeGzipFile(file);
      if (gzBlob && gzBlob.size < file.size) {
        formData.set("gpx", gzBlob, `${file.name}.gz`);
      }

      const resp = await fetch("/api/submit", { method: "POST", body: formData });
      const text = await resp.text();
      let data = {};
      try {
        data = JSON.parse(text);
      } catch (_) {
        // non-JSON response (e.g. proxy 413/504)
      }
      if (!resp.ok) {
        if (resp.status === 413) throw new Error("GPX file is too large to upload.");
        throw new Error(data.error || `HTTP ${resp.status}`);
      }

      statusEl.className = "status-banner ok";
      statusEl.innerHTML = `Submitted for review — <a href="${escapeHTML(safeURL(data.pr_url))}" target="_blank" rel="noopener noreferrer">PR #${escapeHTML(data.pr_number)} ↗</a>`;
      statusEl.hidden = false;
      form.reset();
      updateDropzone(null);
    } catch (err) {
      statusEl.className = "status-banner err";
      statusEl.textContent = err.message;
      statusEl.hidden = false;
    } finally {
      btnSubmitSend.disabled = false;
      btnSubmitSend.textContent = "Submit for Review";
    }
  });

  window.addEventListener("hashchange", () => {
    const { category, id } = parseHash();
    if (category === currentCategory && (!id || currentEntries.some((e) => e.id === id))) {
      if (selectedId !== id) {
        selectedId = id;
        renderList();
        syncSelection();
        if (selectedId) fitSelected();
        else fitToOverview();
      }
    } else {
      loadLeaderboard(category, 1, id);
    }
  });

  const initial = parseHash();
  loadLeaderboard(initial.category, 1, initial.id);
})();
