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
  sankeyCategories: document.getElementById("sankey-categories"),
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

let reviewedSignalKeys = new Set();

function reviewAnchor(signalKey) {
  return `review-${encodeURIComponent(signalKey)}`;
}

function journalLinks(item) {
  const transactionIDs = item.related_ids || [item.id];

  return transactionIDs.map((transactionID) => `
    <a class="review-journal-link" href="/journal#transaction-${encodeURIComponent(transactionID)}">
      JE-${escapeHTML(String(transactionID))}
    </a>
  `).join("");
}

let activeView = "balance";
let analyticsData;
let pinnedSankeyCategory = null;

function activeSankeyCategory() {
  return pinnedSankeyCategory;
}

function card(id, label, value, detail, tone = "", detailTone = "") {
  return `
    <button class="analytics-card analytics-card-button ${tone}" type="button" data-summary-card="${id}" aria-haspopup="dialog">
      <p class="analytics-card-label">${label}</p>
      <p class="analytics-card-value">${value}</p>
      <p class="analytics-card-detail ${detailTone}">${detail}</p>
      <span class="analytics-card-action">View breakdown <span aria-hidden="true">→</span></span>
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

function signedMoney(value) {
  const prefix = value > 0 ? "+" : value < 0 ? "−" : "";
  return `${prefix}${money.format(Math.abs(value))}`;
}

function movementTone(value) {
  if (value > 0) return "positive";
  if (value < 0) return "negative";
  return "neutral";
}

function detailHero(kicker, value, message, tone = "positive") {
  return `
    <section class="analytics-detail-hero ${tone}">
      <p>${kicker}</p>
      <strong>${value}</strong>
      <span>${message}</span>
    </section>
  `;
}

function cashBridge(steps) {
  return `
    <section class="analytics-bridge" aria-label="Cash balance breakdown">
      ${steps.map((step, index) => `
        ${index ? '<span class="analytics-bridge-arrow" aria-hidden="true">→</span>' : ""}
        <div class="analytics-bridge-step ${step.tone || "neutral"}" tabindex="0" data-tooltip="${step.tooltip || `${step.label}: ${step.value}`}">
          <span>${step.label}</span>
          <strong>${step.value}</strong>
        </div>
      `).join("")}
    </section>
  `;
}

function forecastTrend(balances, lowest) {
  const lowIndex = balances.findIndex((point) => point.date === lowest.date);
  const previewIndices = new Set(
    Array.from({ length: Math.min(13, balances.length) }, (_, index) =>
      Math.round(index * (balances.length - 1) / (Math.min(13, balances.length) - 1 || 1)),
    ),
  );
  previewIndices.add(lowIndex);
  const preview = [...previewIndices]
    .sort((left, right) => left - right)
    .map((index) => balances[index]);
  const values = preview.map((point) => point.balance);
  const minimum = Math.min(...values);
  const maximum = Math.max(...values);
  const range = maximum - minimum || 1;

  return `
    <section class="analytics-trend-preview" aria-label="First fourteen days of the cash forecast">
      <div class="analytics-trend-heading"><span>Early forecast movement</span><small>Low point: ${dateLabel(lowest.date)}</small></div>
      <div class="analytics-trend-bars">
        ${preview.map((point) => {
          const height = 22 + ((point.balance - minimum) / range) * 78;
          const isLowest = point.date === lowest.date;
          return `<span class="${isLowest ? "lowest" : ""}" style="--bar-height:${height.toFixed(1)}%" data-tooltip="${dateLabel(point.date)}: ${money.format(point.balance)}" tabindex="0"></span>`;
        }).join("")}
      </div>
      <div class="analytics-trend-axis"><span>${dateLabel(preview[0].date)}</span><span>${dateLabel(preview.at(-1).date)}</span></div>
    </section>
  `;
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
  const endingChange = ending.balance - openingCashBalance;
  const endingChangeDetail = endingChange < 0
    ? `↓ ${money.format(Math.abs(endingChange))} below cash at start · ${dateLabel(ending.date)}`
    : endingChange > 0
      ? `↑ ${money.format(endingChange)} above cash at start · ${dateLabel(ending.date)}`
      : `Matches cash at start · ${dateLabel(ending.date)}`;

  elements.summary.innerHTML = [
    card("opening", "Cash at start", money.format(openingCashBalance), "Opening balance for this view", "is-neutral"),
    card("ending", "Expected cash at end", money.format(ending.balance), endingChangeDetail, ending.balance < 0 ? "is-risk" : "is-positive", endingChange < 0 ? "negative" : endingChange > 0 ? "positive" : ""),
    card("lowest", "Lowest expected balance", money.format(lowest.balance), `Expected on ${dateLabel(lowest.date)}`, lowest.balance < 0 ? "is-risk" : "is-positive"),
    card("review", "Needs attention", reviewCount ? `${reviewCount} item${reviewCount === 1 ? "" : "s"}` : "All clear", reviewCount ? "Review the items below" : "No unusual entries found", reviewCount ? "is-watch" : "is-positive"),
  ].join("");
}

function summaryDetail(cardID) {
  const openingCashBalance = Number(analyticsData.opening_cash_balance);
  const balances = projectedBalances(analyticsData, openingCashBalance);
  const ending = balances.at(-1);
  const lowest = balances.reduce(
    (lowestBalance, point) => point.balance < lowestBalance.balance ? point : lowestBalance,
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
    const recordedEndingBalance = openingCashBalance + recordedNetCash;
    return {
      title: "Cash at start",
      tone: "neutral",
      content: `
        ${detailHero("Recorded starting point", money.format(openingCashBalance), "The baseline for this analytics window.", "neutral")}
        <p class="analytics-detail-intro">This is the cash on hand before the recorded activity shown in the chart. It is not a forecast—every projected balance starts here.</p>
        ${cashBridge([
          { label: "Opening cash", value: money.format(openingCashBalance), tone: "neutral" },
          { label: "Recorded movement", value: signedMoney(recordedNetCash), tone: movementTone(recordedNetCash) },
          { label: "Cash before forecast", value: money.format(recordedEndingBalance), tone: "positive" },
        ])}
      `,
    };
  }

  if (cardID === "ending") {
    return {
      title: "Expected cash at end",
      tone: ending.balance < 0 ? "risk" : "positive",
      content: `
        ${detailHero(`Projected for ${dateLabel(ending.date)}`, money.format(ending.balance), `Based on the next ${analyticsData.forecast.length} days of expected cash flow.`, ending.balance < 0 ? "risk" : "positive")}
        <p class="analytics-detail-intro">This forecast combines what has already happened with the expected cash movement ahead. It is a planning signal, not a guaranteed balance.</p>
        ${cashBridge([
          { label: "Opening cash", value: money.format(openingCashBalance), tone: "neutral" },
          { label: "Recorded activity", value: signedMoney(recordedNetCash), tone: movementTone(recordedNetCash) },
          { label: "Forecasted activity", value: signedMoney(projectedNetCash), tone: movementTone(projectedNetCash) },
          { label: "Expected cash", value: money.format(ending.balance), tone: ending.balance < 0 ? "negative" : "positive" },
        ])}
      `,
    };
  }

  if (cardID === "lowest") {
    const message = lowest.balance < 0
      ? "This forecast falls below zero, so it is a signal to review upcoming spending, receivables, or your available cash reserve."
      : "The forecast stays above zero during the selected period. This is still the point with the least room for unexpected spending.";

    return {
      title: "Lowest expected balance",
      tone: lowest.balance < 0 ? "risk" : "positive",
      content: `
        ${detailHero(`Expected on ${dateLabel(lowest.date)}`, money.format(lowest.balance), lowest.balance < 0 ? "Below zero during the forecast window." : "The lowest point in this forecast window.", lowest.balance < 0 ? "risk" : "positive")}
        <p class="analytics-detail-intro">${message}</p>
        ${forecastTrend(balances, lowest)}
      `,
    };
  }

  const amountOutliers = analyticsData.anomalies.filter((item) => item.type === "amount_outlier").length;
  const possibleDuplicates = analyticsData.anomalies.filter((item) => item.type === "potential_duplicate").length;
  const total = analyticsData.summary.anomaly_count;
  const message = total
    ? "These entries differ from usual spending patterns or may be repeated. They are prompts to review—not automatic corrections."
    : "No unusual entries were identified in the recorded activity for this view.";

  return {
    title: "Needs attention",
    tone: total ? "watch" : "positive",
    content: `
      ${detailHero(total ? "Review signals" : "Review signals", total ? `${total} item${total === 1 ? "" : "s"}` : "All clear", total ? "These entries deserve a closer look." : "No unusual entries were identified.", total ? "watch" : "positive")}
      <p class="analytics-detail-intro">${message}</p>
      <section class="analytics-review-summary" aria-label="Review signal breakdown">
        <div class="outlier"><span>Unusual amounts</span><strong>${amountOutliers}</strong><small>Higher than usual for their category</small></div>
        <div class="duplicate"><span>Possible duplicates</span><strong>${possibleDuplicates}</strong><small>Matching date, amount, and category</small></div>
      </section>
      ${total ? '<a class="analytics-detail-link" href="#review-queue">Go to review queue <span aria-hidden="true">↓</span></a>' : ""}
    `,
  };
}

function showSummaryDetail(cardID) {
  const detail = summaryDetail(cardID);
  elements.detailTitle.textContent = detail.title;
  elements.detailContent.innerHTML = detail.content;
  elements.detailDialog.dataset.tone = detail.tone;
  elements.detailDialog.showModal();
}

function renderFindings(anomalies) {
  elements.findings.innerHTML = anomalies.map((item) => {
    const reviewed = reviewedSignalKeys.has(item.signal_key);
    const label = item.type === "amount_outlier"
      ? "Unusual amount"
      : "Possible duplicate";

    return `
      <tr id="${reviewAnchor(item.signal_key)}" class="${reviewed ? "reviewed" : ""}">
        <td>${escapeHTML(item.date)}</td>
        <td>
          <span class="tag ${item.type}">${label}</span>
        </td>
        <td>${money.format(item.amount)}</td>
        <td>
          <strong>${escapeHTML(item.description)}</strong>
          <span class="review-journal-links">
            ${item.type === "potential_duplicate" ? "Related entries: " : "Journal entry: "}
            ${journalLinks(item)}
          </span>
        </td>
        <td>${escapeHTML(item.reason)}</td>
        <td>
          <button
            class="review-action ${reviewed ? "reviewed" : ""}"
            type="button"
            data-review-key="${escapeHTML(item.signal_key)}"
            data-reviewed="${reviewed}"
          >
            ${reviewed ? "Undo review" : "Mark reviewed"}
          </button>
        </td>
      </tr>
    `;
  }).join("") || `
    <tr>
      <td colspan="6">No findings.</td>
    </tr>
  `;

  const requestedReview = location.hash.slice(1);

  if (requestedReview.startsWith("review-")) {
    requestAnimationFrame(() => {
      document.getElementById(requestedReview)?.scrollIntoView({
        behavior: "smooth",
        block: "center",
      });
    });
  }
}

function renderSankeyCategories(items) {
  const activeCategory = activeSankeyCategory();
  let previousGroup = "";

  elements.sankeyCategories.innerHTML = items.map((item, index) => {
    const heading = item.group === previousGroup
      ? ""
      : `<p class="sankey-category-group">${item.group}</p>`;
    previousGroup = item.group;

    return `${heading}
      <button class="sankey-category ${item.name === activeCategory ? "active" : ""}" type="button" data-sankey-category="${index}" aria-pressed="${item.name === pinnedSankeyCategory}">
        <span class="sankey-category-name">${escapeHTML(item.name)}</span>
        <span class="sankey-category-amount">${money.format(item.amount)}</span>
      </button>`;
  }).join("") || "<p class=\"sankey-category-empty\">No cash movement in this period.</p>";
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
    activeSankeyCategory(),
  );

  elements.cashSummary.textContent =
    `Starting with ${money.format(sankey.openingCash)}, the business received ` +
    `${money.format(sankey.cashIn)}, spent ${money.format(sankey.cashOut)}, ` +
    `and closed with ${money.format(sankey.closingCash)}.`;

  elements.sankeyChart.option = sankey.option;
  renderSankeyCategories(sankey.sankeyItems);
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

elements.sankeyCategories.addEventListener("click", (event) => {
  const category = event.target.closest("[data-sankey-category]");
  if (!category) return;

  const { sankeyItems } = buildSankey(
    analyticsData.cash_movements,
    analyticsData.opening_cash_balance,
  );
  const selected = sankeyItems[Number(category.dataset.sankeyCategory)]?.name;
  pinnedSankeyCategory = pinnedSankeyCategory === selected ? null : selected;
  renderCharts();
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
  const clickedBackdrop = event.clientX < bounds.left || event.clientX > bounds.right ||
    event.clientY < bounds.top || event.clientY > bounds.bottom;

  if (clickedBackdrop) {
    elements.detailDialog.close();
  }
});

elements.detailContent.addEventListener("click", (event) => {
  if (event.target.closest("a[href='#review-queue']")) {
    elements.detailDialog.close();
  }
});

elements.findings.addEventListener("click", async (event) => {
  const button = event.target.closest("[data-review-key]");
  if (!button) return;

  const signalKey = button.dataset.reviewKey;
  const reviewed = button.dataset.reviewed === "true";

  button.disabled = true;

  try {
    const response = await fetch(
      `/api/reviews/${encodeURIComponent(signalKey)}`,
      { method: reviewed ? "DELETE" : "PUT" },
    );

    if (!response.ok) {
      throw new Error("Could not update review status");
    }

    if (reviewed) {
      reviewedSignalKeys.delete(signalKey);
    } else {
      reviewedSignalKeys.add(signalKey);
    }

    renderFindings(analyticsData.anomalies);
  } catch (error) {
    showError(error.message);
  } finally {
    button.disabled = false;
  }
});

Promise.all([
  fetch("/api/analytics").then((response) => {
    if (!response.ok) {
      throw new Error(`Could not load Summa analytics (${response.status})`);
    }
    return response.json();
  }),
  fetch("/api/reviews").then((response) => {
    if (!response.ok) {
      throw new Error(`Could not load review status (${response.status})`);
    }
    return response.json();
  }),
])
  .then(([analytics, reviews]) => {
    reviewedSignalKeys = new Set(reviews.reviewed_signal_keys);
    render(analytics);
  })
  .catch((error) => {
    showError(`${error.message}. Make sure the Summa server is running, then refresh.`);
  });
