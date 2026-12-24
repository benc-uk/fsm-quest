const mapDialog = document.querySelector('#map');
const chart = document.querySelector('#map-chart');
const places = document.querySelector('#map-places');
const mapCount = document.querySelector('#map-count');
const [zoomOut, fit, zoomIn] = mapDialog.querySelectorAll('.map-zoom button');

function loadRenderer() {
  if (window.G6) return;
  return new Promise((resolve, reject) => {
    const script = document.createElement('script');
    script.src = 'https://cdn.jsdelivr.net/npm/@antv/g6@5.1.1/dist/g6.min.js';
    script.integrity = 'sha384-UD8c5szelcdeclSWhUiFuz1tiZeIweaJygrWmWcSllSAfocHUyRyQZ5iiQ0J1MGm';
    script.crossOrigin = 'anonymous';
    script.onload = resolve;
    script.onerror = () => reject(new Error('Could not load G6 from jsDelivr'));
    document.head.append(script);
  });
}

function drawMap({ titles, routes, current }) {
  // Seed the force layout in winding rows to keep consecutive stops close.
  const columns = Math.max(1, Math.round(Math.sqrt(titles.length * chart.clientWidth / chart.clientHeight)));
  const nodes = titles.map((title, i) => {
    const row = Math.floor(i / columns);
    const column = row % 2 ? columns - 1 - i % columns : i % columns;
    return {
      id: String(i), data: { title, here: i === current },
      style: { x: column * 182, y: row * 172 },
    };
  });
  const edges = routes.map(([from, to]) => ({ source: String(from), target: String(to) }));
  const ink = node => node.data.here ? '#a4321c' : '#5c3c1c';

  return new G6.Graph({
    container: chart, data: { nodes, edges }, padding: 14, animation: false,
    behaviors: ['drag-element', 'drag-canvas', 'zoom-canvas'],
    layout: {
      type: 'd3-force', animation: false, link: { distance: 182, strength: 0.32 },
      manyBody: { strength: -620 }, collide: { radius: 89 },
      x: { strength: 0.055 }, y: { strength: 0.04 },
    },
    node: {
      type: 'circle',
      style: {
        size: node => node.data.here ? 26 : 18, cursor: 'grab',
        fill: ink, stroke: '#ffedc2', lineWidth: 3,
        halo: true, haloStroke: ink, haloLineWidth: node => node.data.here ? 12 : 5,
        haloStrokeOpacity: 0.26,
        labelText: node => node.data.title, labelPlacement: 'bottom', labelOffsetY: 9,
        labelFontFamily: 'Georgia, serif', labelFontSize: 17, labelLineHeight: 19,
        labelFontWeight: 'bold', labelFill: ink, labelTextAlign: 'center',
        labelWordWrap: true, labelMaxWidth: 162, labelMaxLines: 6,
        labelBackground: true, labelBackgroundFill: '#f7e3b4',
        labelBackgroundRadius: 4, labelPadding: [3, 6],
      },
    },
    edge: {
      type: 'quadratic',
      style: {
        curveOffset: 22, stroke: '#79502a', lineWidth: 2.5, lineDash: [7, 5],
        endArrow: true, endArrowSize: 10,
      },
    },
  });
}

// Also provide a text equivalent for screen readers and when G6 is unavailable.
function listPlaces({ titles, routes, current }) {
  titles.forEach((title, i) => {
    const item = document.createElement('li');
    const onward = routes.filter(([from]) => from === i).map(([, to]) => titles[to]);
    item.textContent = title + (i === current ? ' (you are here)' : '');
    if (onward.length) item.textContent += ' - Travelled to: ' + onward.join(', ');
    places.append(item);
  });
}

mapDialog.addEventListener('keydown', event => {
  if (event.key === 'Escape') mapDialog.close();
});

document.querySelector('#open-map').addEventListener('click', async () => {
  const request = new AbortController();
  const { signal } = request;
  let graph;
  async function fitMap() {
    await graph.fitView({}, false);
    if (!signal.aborted && graph.getZoom() > 1.1) await graph.zoomTo(1.1, false);
  }
  const resize = new ResizeObserver(() => {
    graph.resize();
    fitMap();
  });
  mapDialog.addEventListener('close', () => {
    request.abort();
    resize.disconnect();
    graph?.destroy();
    places.replaceChildren();
    mapDialog.classList.remove('graph-ready');
  }, { once: true });

  mapCount.textContent = 'Loading map...';
  mapDialog.showModal();
  try {
    const response = await fetch('/map', { signal });
    if (response.status === 410) {
      mapCount.textContent = 'Your session expired. Refresh the page to start a new adventure.';
      return;
    }
    if (!response.ok) throw new Error(`Map request failed: ${response.status}`);
    const journey = await response.json();
    if (signal.aborted) return;
    listPlaces(journey);
    await loadRenderer();
    if (signal.aborted) return;
    const count = journey.titles.length;
    mapCount.textContent = `${count} ${count === 1 ? 'location' : 'locations'} visited`;

    mapDialog.classList.add('graph-ready');
    graph = drawMap(journey);
    await graph.render();
    if (signal.aborted) return;
    resize.observe(chart);
    zoomOut.addEventListener('click', () => graph.zoomBy(0.8), { signal });
    zoomIn.addEventListener('click', () => graph.zoomBy(1.25), { signal });
    fit.addEventListener('click', fitMap, { signal });
  } catch (error) {
    if (signal.aborted) return;
    mapDialog.classList.remove('graph-ready');
    mapCount.textContent = places.childElementCount
      ? 'Map drawing unavailable. Showing travelled paths instead.'
      : 'Could not load your map. Close it and try again.';
    console.error(error);
  }
});
