(() => {
  // Tab dan filter ditangani server (link dan form GET); JS hanya membuka lapisan penerimaan.
  document.addEventListener('click', event => {
    const button = event.target.closest('[data-report-layer]');
    if (!button) return;

    const row = button.closest('tr');
    const detail = row?.nextElementSibling;
    if (!detail?.classList.contains('report-layer-row')) return;

    detail.hidden = !detail.hidden;
    button.setAttribute('aria-expanded', String(!detail.hidden));
    button.classList.toggle('is-open', !detail.hidden);
  });
})();
