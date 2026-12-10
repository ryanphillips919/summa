const form = document.querySelector("[data-journal-form]");

if (form) {
  const lines = form.querySelector("[data-journal-lines]");
  const template = document.querySelector("#journal-line-template");
  const debitTotal = form.querySelector("[data-debit-total]");
  const creditTotal = form.querySelector("[data-credit-total]");
  const state = form.querySelector("[data-balance-state]");
  const post = form.querySelector("[data-post-adjustment]");
  const amount = (value) => /^\d+(\.\d{1,2})?$/.test(value.trim()) ? Math.round(Number(value) * 100) : 0;
  const money = (cents) => new Intl.NumberFormat("en-US", { style: "currency", currency: "USD" }).format(cents / 100);
  const updateTotals = () => {
    const debits = [...form.querySelectorAll("[data-debit]")].reduce((sum, input) => sum + amount(input.value), 0);
    const credits = [...form.querySelectorAll("[data-credit]")].reduce((sum, input) => sum + amount(input.value), 0);
    const balanced = debits > 0 && debits === credits;
    debitTotal.textContent = money(debits); creditTotal.textContent = money(credits);
    state.textContent = balanced ? "Balanced and ready to post" : "Enter balanced amounts to post";
    state.classList.toggle("balanced", balanced); post.disabled = !balanced;
  };
  form.querySelector("[data-add-line]").addEventListener("click", () => {
    lines.insertAdjacentHTML("beforeend", template.innerHTML);
    if (window.lucide) window.lucide.createIcons(); updateTotals();
  });
  lines.addEventListener("input", updateTotals);
  lines.addEventListener("click", (event) => {
    const remove = event.target.closest("[data-remove-line]");
    if (remove && lines.querySelectorAll(".journal-line").length > 2) { remove.closest(".journal-line").remove(); updateTotals(); }
  });
  updateTotals();
}

function reviewAnchor(signalKey) {
  return `review-${encodeURIComponent(signalKey)}`;
}

function journalTag(label, className, signalKey, reviewed) {
  const link = document.createElement("a");
  link.className = `journal-review-tag ${className}${reviewed ? " reviewed" : ""}`;
  link.href = `/analytics#${reviewAnchor(signalKey)}`;
  link.textContent = reviewed ? `${label} · reviewed` : label;
  return link;
}

async function loadJournalReviewTags() {
  const rows = [...document.querySelectorAll("[data-journal-transaction]")];
  if (!rows.length) return;

  try {
    const [analyticsResponse, reviewResponse] = await Promise.all([
      fetch("/api/analytics"),
      fetch("/api/reviews"),
    ]);

    if (!analyticsResponse.ok || !reviewResponse.ok) return;

    const analytics = await analyticsResponse.json();
    const reviews = await reviewResponse.json();
    const reviewed = new Set(reviews.reviewed_signal_keys);
    const tagsByTransaction = new Map();

    for (const finding of analytics.anomalies || []) {
      for (const transactionID of finding.related_ids || [finding.id]) {
        const tags = tagsByTransaction.get(String(transactionID)) || [];
        tags.push(finding);
        tagsByTransaction.set(String(transactionID), tags);
      }
    }

    for (const row of rows) {
      const container = row.querySelector("[data-journal-review-tags]");
      const findings = tagsByTransaction.get(row.dataset.journalTransaction) || [];
      if (!container || !findings.length) continue;

      for (const finding of findings) {
        const label = finding.type === "amount_outlier"
          ? "Unusual amount"
          : "Possible duplicate";

        container.append(
          journalTag(
            label,
            finding.type,
            finding.signal_key,
            reviewed.has(finding.signal_key),
          ),
        );
      }
    }
  } catch {
    // A journal page should remain usable even if analytics is unavailable.
  }
}

loadJournalReviewTags();