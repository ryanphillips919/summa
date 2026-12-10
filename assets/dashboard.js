// Each metric card opens its detail <dialog>. The browser centers the dialog,
// dims the page and closes it on Esc or the × button; clicking the dimmed
// area outside it closes it too, like the mobile menu.
document.querySelectorAll("[data-dialog]").forEach((card) => {
  const dialog = document.getElementById(card.dataset.dialog);
  if (!dialog) return;
  card.addEventListener("click", () => {
    dialog.querySelector("details").open = false;
    dialog.showModal();
  });
  dialog.addEventListener("click", (event) => {
    if (event.target === dialog) dialog.close();
  });
});
