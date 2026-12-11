(() => {
  "use strict";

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

  const form = document.getElementById("upload-form");
  const resultEl = document.getElementById("result");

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
})();
