import "./style.css";
import {
  Chart,
  BarController,
  BarElement,
  CategoryScale,
  LinearScale,
  Tooltip,
} from "chart.js";

Chart.register(BarController, BarElement, CategoryScale, LinearScale, Tooltip);

let chart: Chart | null = null;

type PrefixStat = {
  prefix: string;
  count: number;
  sampled: number;
  estMemBytes: number;
  avgMemBytes: number;
  noTtlRatio: number;
  avgTtlSec: number | null;
};

async function fetchPrefixes(): Promise<PrefixStat[]> {
  const res = await fetch("/api/prefixes");
  if (!res.ok) {
    throw new Error(`API error: ${res.status}`);
  }
  return res.json();
}

function formatBytes(n: number): string {
  if (n >= 1024 * 1024) return `${(n / 1024 / 1024).toFixed(1)} MB`;
  if (n >= 1024) return `${(n / 1024).toFixed(1)} KB`;
  return `${n} B`;
}

function formatTtl(sec: number | null): string {
  if (sec === null) return "-";
  if (sec >= 3600) return `${(sec / 3600).toFixed(1)} h`;
  if (sec >= 60) return `${(sec / 60).toFixed(1)} min`;
  return `${sec.toFixed(0)} s`;
}

function render(rows: PrefixStat[]): void {
  const app = document.querySelector<HTMLDivElement>("#app")!;

  const body = rows
    .map(
      (r) => `
    <tr>
      <td>${escapeHtml(r.prefix)}</td>
      <td class="num">${r.count.toLocaleString()}</td>
      <td class="num">${formatBytes(r.estMemBytes)}</td>
      <td class="num">${formatBytes(r.avgMemBytes)}</td>
      <td class="num">${(r.noTtlRatio * 100).toFixed(0)}%</td>
      <td class="num">${formatTtl(r.avgTtlSec)}</td>
    </tr>`,
    )
    .join("");

  app.innerHTML = `
  <h1>Redis Key Explorer v2</h1>
  <button id="reload">Reload</button>
  <div class="chart-box"><canvas id ="memChart"></canvas></div>
  <table>
    <thread>
      <tr>
        <th>Prefix</th><th>Count</th><th>Est. Memory</th>
        <th>Avg Size</th><th>No TTL</th><th>Avg TTL</th>
      </tr>
    </thread>
    <tbody>${body}</tbody>
  </table>`;

  document.querySelector("#reload")!.addEventListener("click", main);

  chart?.destroy();
  chart = new Chart(document.querySelector<HTMLCanvasElement>("#memChart")!, {
    type: "bar",
    data: {
      labels: rows.map((r) => r.prefix),
      datasets: [
        {
          label: "Estimated memory (MB)",
          data: rows.map((r) => r.estMemBytes / 1024 / 1024),
        },
      ],
    },
    options: { responsive: true, maintainAspectRatio: false },
  });
}

function escapeHtml(s: string): string {
  return s
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;")
    .replace(/"/g, "&quot;");
}

async function main(): Promise<void> {
  const app = document.querySelector<HTMLDivElement>("#app")!;
  app.textContent = "Loading...";
  try {
    render(await fetchPrefixes());
  } catch (e) {
    app.textContent = `Failed to load: ${(e as Error).message}`;
  }
}

main();
