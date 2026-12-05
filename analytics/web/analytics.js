import "./echarts-view.js";
import {
  buildCashChartOption,
  buildSankey,
} from "./chart-options.js";

const money = new Intl.NumberFormat("en-US", {
  style: "currency",
  currency: "USD",
});

const elements = {
  balanceView: document.getElementById("balance-view"),
  cashChart: document.getElementById("cash-chart"),
  cashSummary: document.getElementById("cash-summary"),
  chartNote: document.getElementById("chart-note"),
  chartTitle: document.getElementById("chart-title"),
  detailClose: document.getElementById("analytics-detail-close"),
  detailContent: document.getElementById("analytics-detail-content"),
  detailDialog: document.getElementById("analytics-detail-dialog"),
  detailTitle: document.getElementById("analytics-detail-title"),
  error: document.getElementById("error"),
  flowView: document.getElementById("flow-view"),
  findings: document.getElementById("anomalies"),
  sankeyChart: document.getElementById("sankey-chart"),
  summary: document.getElementById("summary"),
};

let activeView = "balance";
let analyticsData;

function card(id, label, value, detail, tone = "") {
  return `
    <button class="analytics-card analytics-card-button ${tone}" type="button" data-summary-card="${id}" aria-haspopup="dialog">
      <p class="analytics-card-label">${label}</p>
      <p class="analytics-card-value">${value}</p>
      <p class="analytics-card-detail">${detail}</p>
      <span class="analytics-card-action">View details <span aria-hidden="true">→</span></span>
    </button>
  `;
}

function dateLabel(date) {
  return new Intl.DateTimeFormat("en-US", {
    month: "short",
    day: "numeric",
  }).format(new Date(`${date}T00:00:00`));
}

function projectedBalances(data, openingCashBalance) {
  let balance = openingCashBalance;

  data.daily_cash_flow.forEach((point) => {
    balance += point.net_cash_flow;
  });

  return data.forecast.map((point) => {
    balance += point.predicted_net_cash_flow;
    return { date: point.date, balance };
  });
}

function showError(message) {
  elements.error.textContent = message;
  elements.error.hidden = false;
}

function escapeHTML(value) {
  const node = document.createElement("span");
  node.textContent = value || "-";
  return node.innerHTML;
}

function renderSummary(data) {
  const openingCashBalance = Number(data.opening_cash_balance);
  const balances = projectedBalances(data, openingCashBalance);
  const ending = balances.at(-1);
  const lowest = balances.reduce(
    (lowestBalance, point) =>
      point.balance < lowestBalance.balance ? point : lowestBalance,
    ending,
  );
  const reviewCount = data.summary.anomaly_count;

  elements.summary.innerHTML = [
    card(
      "opening",
      "Cash at start",
      money.format(openingCashBalance),
      "Opening balance for this view",
      "is-neutral",
    ),
    card(
      "ending",
      "Expected cash at end",
      money.format(ending.balance),
      `By ${dateLabel(ending.date)}`,
      ending.balance < 0 ? "is-risk" : "is-positive",
    ),
    card(
      "lowest",
      "Lowest expected balance",
      money.format(lowest.balance),
      `Expected on ${dateLabel(lowest.date)}`,
      lowest.balance < 0 ? "is-risk" : "is-positive",
    ),
    card(
      "review",
      "Needs attention",
      reviewCount
        ? `${reviewCount} item${reviewCount === 1 ? "" : "s"}`
        : "All clear",
      reviewCount ? "Review the items below" : "No unusual entries found",
      reviewCount ? "is-watch" : "is-positive",
    ),
  ].join("");
}

function summaryDetail(cardID) {
  const openingCashBalance = Number(analyticsData.opening_cash_balance);
  const balances = projectedBalances(analyticsData, openingCashBalance);
  const ending = balances.at(-1);
  const lowest = balances.reduce(
    (lowestBalance, point) =>
      point.balance < lowestBalance.balance ? point : lowestBalance,
    ending,
  );

  const recordedNetCash = analyticsData.daily_cash_flow.reduce(
    (total, point) => total + point.net_cash_flow,
    0,
  );

  const projectedNetCash = analyticsData.forecast.reduce(
    (total, point) => total + point.predicted_net_cash_flow,
    0,
  );

  if (cardID === "opening") {
    return {
      title: "Cash at start",
      content: `
        <p>This is the recorded cash balance at the start of the analytics window. It is the baseline for the chart and every projected balance.</p>
        <dl class="analytics-detail-list">
          <div><dt>Opening cash</dt><dd>${money.format(openingCashBalance)}</dd></div>
          <div><dt>Recorded cash movement in this view</dt><dd>${money.format(recordedNetCash)}</dd></div>
        </dl>
      `,
    };
  }

  if (cardID === "ending") {
    return {
      title: "Expected cash at end",
      content: `
        <p>This is the estimated cash balance on ${dateLabel(ending.date)}. It combines the starting balance, recorded activity, and the next ${analyticsData.forecast.length} days of forecasted cash flow.</p>
        <dl class="analytics-detail-list">
          <div><dt>Starting cash</dt><dd>${money.format(openingCashBalance)}</dd></div>
          <div><dt>Recorded activity</dt><dd>${money.format(recordedNetCash)}</dd></div>
          <div><dt>Forecasted activity</dt><dd>${money.format(projectedNetCash)}</dd></div>
          <div><dt>Expected cash at end</dt><dd>${money.format(ending.balance)}</dd></div>
        </dl>
      `,
    };
  }

  if (cardID === "lowest") {
    const message = lowest.balance < 0
      ? "This forecast falls below zero, so it is a signal to review upcoming spending, receivables, or your available cash reserve."
      : "The forecast stays above zero during the selected period. This is still the point with the least room for unexpected spending.";

    return {
      title: "Lowest expected balance",
      content: `
        <p>${message}</p>
        <dl class="analytics-detail-list">
          <div><dt>Lowest projected balance</dt><dd>${money.format(lowest.balance)}</dd></div>
          <div><dt>Expected date</dt><dd>${dateLabel(lowest.date)}</dd></div>
        </dl>
      `,
    };
  }

  const amountOutliers = analyticsData.anomalies.filter(
    (item) => item.type === "amount_outlier",
  ).length;

  const possibleDuplicates = analyticsData.anomalies.filter(
    (item) => item.type === "potential_duplicate",
  ).length;

  const total = analyticsData.summary.anomaly_count;
  const message = total
    ? "These entries differ from usual spending patterns or may be repeated. They are prompts to review—not automatic corrections."
    : "No unusual entries were identified in the recorded activity for this view.";

  return {
    title: "Needs attention",
    content: `
      <p>${message}</p>
      <dl class="analytics-detail-list">
        <div><dt>Unusual amounts</dt><dd>${amountOutliers}</dd></div>
        <div><dt>Possible duplicates</dt><dd>${possibleDuplicates}</dd></div>
      </dl>
      ${total ? '<a class="analytics-detail-link" href="#review-queue">Go to review queue <span aria-hidden="true">↓</span></a>' : ""}
    `,
  };
}

function showSummaryDetail(cardID) {
  const detail = summaryDetail(cardID);

  elements.detailTitle.textContent = detail.title;
  elements.detailContent.innerHTML = detail.content;
  elements.detailDialog.showModal();
}

function renderFindings(anomalies) {
  elements.findings.innerHTML = anomalies.map((item) => `
    <tr>
      <td>${escapeHTML(item.date)}</td>
      <td>
        <span class="tag ${item.type}">
          ${item.type === "amount_outlier" ? "Unusual amount" : "Possible duplicate"}
        </span>
      </td>
      <td>${money.format(item.amount)}</td>
      <td>${escapeHTML(item.description)}</td>
      <td>${escapeHTML(item.reason)}</td>
    </tr>
  `).join("") || `
    <tr>
      <td colspan="5">No findings.</td>
    </tr>
  `;
}

function renderCharts() {
  const balanceView = activeView === "balance";

  elements.chartTitle.textContent = balanceView
    ? "Projected Cash Balance"
    : "Daily Cash Flow Forecast";

  elements.chartNote.textContent = balanceView
    ? "Solid: recorded cash balance. Dashed: expected cash balance. The shaded area is the forecast period."
    : "Solid: recorded daily cash flow. Dashed: expected daily cash flow. The shaded area is the forecast period.";

  elements.balanceView.classList.toggle("active", balanceView);
  elements.flowView.classList.toggle("active", !balanceView);

  elements.cashChart.option = buildCashChartOption(
    analyticsData,
    activeView,
  );

  const sankey = buildSankey(
    analyticsData.cash_movements,
    analyticsData.opening_cash_balance,
  );

  elements.cashSummary.textContent =
    `Starting with ${money.format(sankey.openingCash)}, the business received ` +
    `${money.format(sankey.cashIn)}, spent ${money.format(sankey.cashOut)}, ` +
    `and closed with ${money.format(sankey.closingCash)}.`;

  elements.sankeyChart.option = sankey.option;
}

function render(data) {
  const openingCashBalance = Number(data.opening_cash_balance);

  if (!Number.isFinite(openingCashBalance)) {
    throw new Error(
      "The analytics response does not include an opening cash balance",
    );
  }

  analyticsData = data;

  renderSummary(data);
  renderFindings(data.anomalies);
  renderCharts();
}

function selectView(view) {
  activeView = view;
  renderCharts();
}

elements.balanceView.addEventListener("click", () => {
  selectView("balance");
});

elements.flowView.addEventListener("click", () => {
  selectView("flow");
});

elements.summary.addEventListener("click", (event) => {
  const summaryCard = event.target.closest("[data-summary-card]");

  if (summaryCard) {
    showSummaryDetail(summaryCard.dataset.summaryCard);
  }
});

elements.detailClose.addEventListener("click", () => {
  elements.detailDialog.close();
});

elements.detailDialog.addEventListener("click", (event) => {
  const bounds = elements.detailDialog.getBoundingClientRect();
  const clickedBackdrop = event.clientX < bounds.left ||
    event.clientX > bounds.right ||
    event.clientY < bounds.top ||
    event.clientY > bounds.bottom;

  if (clickedBackdrop) {
    elements.detailDialog.close();
  }
});

elements.detailContent.addEventListener("click", (event) => {
  if (event.target.closest("a[href='#review-queue']")) {
    elements.detailDialog.close();
  }
});

fetch("/api/analytics")
  .then((response) => {
    if (!response.ok) {
      throw new Error(`Could not load Summa analytics (${response.status})`);
    }

    return response.json();
  })
  .then(render)
  .catch((error) => {
    showError(`${error.message}. Make sure the Summa server is running, then refresh.`);
  });