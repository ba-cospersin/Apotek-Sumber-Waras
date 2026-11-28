(() => {
  const { api, postForm, esc, angka, money, tanggal, waktu, today, toast } = window.Gudang;

  const form = document.getElementById('opname-form');
  const dateInput = document.getElementById('opname-date');
  const medicineSelect = document.getElementById('opname-medicine');
  const batchSelect = document.getElementById('opname-batch');
  const systemInput = document.getElementById('system-qty');
  const physicalInput = document.getElementById('physical-qty');
  const differenceBox = document.getElementById('difference-box');
  const differenceLabel = document.getElementById('difference-label');
  const differenceOutput = document.getElementById('stock-difference');
  const noteInput = document.getElementById('opname-note');
  const summary = document.getElementById('allocation-summary');
  const layersBody = document.getElementById('opname-layers');
  const historyBody = document.getElementById('opname-history');
  const historyNote = document.getElementById('opname-history-note');
  const detailDialog = document.getElementById('opname-detail-dialog');
  const detailBody = document.getElementById('opname-detail-body');

  const batchById = new Map();
  let daftarBatch = [];
  let previewTimer = null;
  let previewSeq = 0;

  const selisihMap = {
    SESUAI: { label: 'Sesuai', cls: 'safe' },
    KURANG: { label: 'Kurang', cls: 'danger' },
    LEBIH: { label: 'Lebih', cls: 'info' },
  };

  function currentBatch() {
    return batchById.get(String(batchSelect?.value || ''));
  }

  function setDifference(diff, unit) {
    const value = Number(diff || 0);
    if (differenceOutput) differenceOutput.textContent = `${value > 0 ? '+' : ''}${angka(value)} ${esc(unit || '')}`;
    if (differenceLabel) differenceLabel.textContent = value < 0 ? 'Kurang dari sistem:' : value > 0 ? 'Lebih dari sistem:' : 'Sesuai sistem:';
    if (differenceBox) {
      differenceBox.classList.toggle('difference-negative', value < 0);
      differenceBox.classList.toggle('difference-positive', value > 0);
      differenceBox.classList.toggle('difference-neutral', value === 0);
    }
  }

  function renderLayers(layers, unit) {
    if (!layersBody) return;
    layersBody.innerHTML = (layers || []).length ? layers.map(layer => {
      const delta = Number(layer.qty_penyesuaian || 0);
      const cls = delta < 0 ? 'negative' : delta > 0 ? 'positive' : '';
      return `<tr><td><strong>${esc(layer.no_faktur)}</strong><span class="layer-date">Tgl: ${tanggal(layer.tanggal_terima)}</span></td><td>${angka(layer.qty_sisa_sebelum)} ${esc(unit)}</td><td class="${cls}">${delta > 0 ? '+' : ''}${angka(delta)} ${esc(unit)}</td><td><strong>${angka(layer.qty_sisa_sesudah)} ${esc(unit)}</strong></td></tr>`;
    }).join('') : '<tr><td colspan="4" class="muted">Tidak ada lapisan yang perlu disesuaikan.</td></tr>';
  }

  async function loadPreview() {
    const batch = currentBatch();
    if (!batch || !physicalInput || physicalInput.value === '') {
      if (summary) summary.textContent = 'Pilih batch dan isi qty fisik untuk melihat simulasi penyesuaian.';
      renderLayers([], batch?.satuan_dasar || '');
      return;
    }

    const qty = Number(physicalInput.value);
    if (!Number.isFinite(qty) || qty < 0) return;
    setDifference(qty - Number(batch.total_stok || 0), batch.satuan_dasar);
    const seq = ++previewSeq;

    try {
      const hasil = await api(`/gudang/stock-opname/preview?batch_id=${encodeURIComponent(batch.batch_id)}&qty_fisik=${encodeURIComponent(qty)}`);
      if (seq !== previewSeq) return;
      const status = selisihMap[hasil.status_selisih] || { label: hasil.status_selisih, cls: '' };
      if (summary) {
        summary.innerHTML = `Batch <strong>${esc(hasil.no_batch)}</strong> — sistem ${angka(hasil.qty_sistem)} ${esc(hasil.satuan_dasar)}, fisik ${angka(hasil.qty_fisik)} ${esc(hasil.satuan_dasar)} · selisih <strong>${hasil.selisih > 0 ? '+' : ''}${angka(hasil.selisih)} ${esc(hasil.satuan_dasar)}</strong>`;
      }
      renderLayers(hasil.lapisan, hasil.satuan_dasar);
      setDifference(hasil.selisih, hasil.satuan_dasar);
    } catch (err) {
      if (seq !== previewSeq) return;
      if (summary) summary.textContent = err.message;
      renderLayers([], batch.satuan_dasar);
    }
  }

  function schedulePreview() {
    window.clearTimeout(previewTimer);
    previewTimer = window.setTimeout(loadPreview, 300);
  }

  function applyBatchSelection() {
    const batch = currentBatch();
    if (!batch) {
      if (systemInput) systemInput.value = '';
      if (physicalInput) physicalInput.value = '';
      setDifference(0, '');
      if (summary) summary.textContent = 'Pilih obat dan batch untuk mulai menghitung.';
      renderLayers([], '');
      return;
    }
    if (systemInput) systemInput.value = `${angka(batch.total_stok)} ${batch.satuan_dasar}`;
    if (physicalInput) physicalInput.value = String(batch.total_stok);
    setDifference(0, batch.satuan_dasar);
    loadPreview();
  }

  function medicineBatches() {
    return daftarBatch
      .filter(batch =>
        batch.status_batch !== 'DIBLOKIR' &&
        String(batch.medicine_id) === String(medicineSelect?.value || '')
      )
      .sort((a, b) =>
        String(a.tgl_kadaluarsa).localeCompare(String(b.tgl_kadaluarsa)) ||
        String(a.no_batch).localeCompare(String(b.no_batch))
      );
  }

  function renderBatchOptions(previous) {
    const batches = medicineBatches();
    batchSelect.innerHTML = batches.length ? batches.map(batch =>
      `<option value="${batch.batch_id}">${esc(batch.no_batch)} · ED ${tanggal(batch.tgl_kadaluarsa)}</option>`
    ).join('') : '<option value="">Tidak ada batch</option>';
    if (previous && batches.some(batch => String(batch.batch_id) === String(previous))) {
      batchSelect.value = String(previous);
    } else if (batches.length) {
      batchSelect.value = String(batches[0].batch_id);
    }
  }

  async function loadBatches() {
    const hasil = await api('/gudang/persediaan?semua=1&page=1&per_page=100');
    daftarBatch = hasil.data || [];
    batchById.clear();
    daftarBatch.forEach(batch => batchById.set(String(batch.batch_id), batch));

    const previousMedicine = medicineSelect?.value || '';
    const previousBatch = batchSelect?.value || '';
    const medicines = new Map();
    daftarBatch.forEach(batch => {
      if (batch.status_batch === 'DIBLOKIR') return;
      if (!medicines.has(String(batch.medicine_id))) medicines.set(String(batch.medicine_id), batch);
    });
    const daftarObat = [...medicines.values()].sort((a, b) =>
      String(a.nama_obat).localeCompare(String(b.nama_obat), 'id')
    );

    medicineSelect.innerHTML = daftarObat.length ? daftarObat.map(obat =>
      `<option value="${obat.medicine_id}" title="${esc(obat.kode_obat || '')}">${esc(obat.nama_obat)}</option>`
    ).join('') : '<option value="">Tidak ada obat</option>';
    if (previousMedicine && medicines.has(previousMedicine)) {
      medicineSelect.value = previousMedicine;
    } else if (daftarObat.length) {
      medicineSelect.value = String(daftarObat[0].medicine_id);
    }

    renderBatchOptions(previousBatch);
    applyBatchSelection();
  }

  async function loadHistory() {
    if (!historyBody) return;
    try {
      const hasil = await api('/gudang/stock-opname?page=1&per_page=20');
      const daftar = hasil.data || [];
      historyBody.innerHTML = daftar.length ? daftar.map(item => {
        const status = selisihMap[item.status_selisih] || { label: item.status_selisih, cls: '' };
        return `<tr>
          <td>${waktu(item.tanggal)}</td>
          <td><strong>${esc(item.nama_obat)}</strong><small>${esc(item.kode_obat)}</small></td>
          <td class="mono">${esc(item.no_batch)}</td>
          <td>${angka(item.qty_sistem)} ${esc(item.satuan_dasar)}</td>
          <td>${angka(item.qty_fisik)} ${esc(item.satuan_dasar)}</td>
          <td><span class="status-pill ${status.cls}">${item.selisih > 0 ? '+' : ''}${angka(item.selisih)} ${esc(item.satuan_dasar)}</span></td>
          <td>${esc(item.dicatat_oleh)}</td>
          <td><button class="btn btn-outline btn-xs" type="button" data-opname-detail="${item.opname_id}">Detail</button></td>
        </tr>`;
      }).join('') : '<tr><td colspan="8" class="muted">Belum ada stock opname.</td></tr>';
      if (historyNote) historyNote.textContent = `Menampilkan ${daftar.length} dari ${hasil.meta?.total || daftar.length} riwayat opname.`;
    } catch (err) {
      if (historyBody) historyBody.innerHTML = `<tr><td colspan="8" class="muted">${esc(err.message)}</td></tr>`;
      if (historyNote) historyNote.textContent = 'Gagal memuat riwayat.';
    }
  }

  async function openDetail(id) {
    if (!detailDialog || !detailBody) return;
    detailBody.innerHTML = '<p class="muted">Memuat detail...</p>';
    if (detailDialog.showModal) detailDialog.showModal();
    try {
      const detail = await api(`/gudang/stock-opname/${id}`);
      detailBody.innerHTML = `
        <div class="opname-detail-meta">
          <div><span>Obat</span><strong>${esc(detail.nama_obat)}</strong></div>
          <div><span>Batch</span><strong>${esc(detail.no_batch)}</strong></div>
          <div><span>Tanggal</span><strong>${waktu(detail.tanggal)}</strong></div>
          <div><span>Qty Sistem</span><strong>${angka(detail.qty_sistem)} ${esc(detail.satuan_dasar)}</strong></div>
          <div><span>Qty Fisik</span><strong>${angka(detail.qty_fisik)} ${esc(detail.satuan_dasar)}</strong></div>
          <div><span>Petugas</span><strong>${esc(detail.dicatat_oleh)}</strong></div>
        </div>
        <div class="opname-detail-note-box">
          <strong>Catatan Pemeriksaan</strong>
          <p>${esc(detail.catatan || 'Tidak ada catatan pemeriksaan.')}</p>
        </div>
        <div class="table-wrap"><table class="data-table opname-detail-table"><thead><tr><th>Faktur</th><th>Tgl Terima</th><th>Sebelum</th><th>Penyesuaian</th><th>Sesudah</th></tr></thead><tbody>
          ${(detail.penyesuaian || []).map(layer => `<tr><td>${esc(layer.no_faktur)}</td><td>${tanggal(layer.tanggal_terima)}</td><td>${angka(layer.qty_sisa_sebelum)} ${esc(detail.satuan_dasar)}</td><td class="${layer.qty_penyesuaian < 0 ? 'negative' : layer.qty_penyesuaian > 0 ? 'positive' : ''}">${layer.qty_penyesuaian > 0 ? '+' : ''}${angka(layer.qty_penyesuaian)} ${esc(detail.satuan_dasar)}</td><td><strong>${angka(layer.qty_sisa_sesudah)} ${esc(detail.satuan_dasar)}</strong></td></tr>`).join('')}
        </tbody></table></div>`;
    } catch (err) {
      detailBody.innerHTML = `<p class="muted">${esc(err.message)}</p>`;
    }
  }

  async function submit(event) {
    event.preventDefault();
    const batch = currentBatch();
    if (!batch) {
      toast('Pilih obat dan batch terlebih dahulu.', 'Stock opname');
      return;
    }
    if (physicalInput.value === '' || physicalInput.value === null) {
      toast('Qty fisik wajib diisi.', 'Stock opname');
      return;
    }
    try {
      const hasil = await postForm('/gudang/stock-opname', {
        batch_id: batch.batch_id,
        qty_fisik: physicalInput.value,
        catatan: noteInput.value.trim(),
        tgl_opname: dateInput.value,
        kembali: '/stock-opname',
      });
      const pesan = hasil.status_selisih === 'KURANG'
        ? `Opname tersimpan: kurang ${angka(Math.abs(hasil.selisih))} ${hasil.satuan_dasar}.`
        : hasil.status_selisih === 'LEBIH'
          ? `Opname tersimpan: lebih ${angka(hasil.selisih)} ${hasil.satuan_dasar}.`
          : 'Opname tersimpan: stok sesuai.';
      toast(pesan, 'Stock opname');
      noteInput.value = '';
      await Promise.all([loadBatches(), loadHistory()]);
    } catch (err) {
      toast(err.message, 'Gagal menyimpan opname');
    }
  }

  medicineSelect?.addEventListener('change', () => {
    renderBatchOptions();
    applyBatchSelection();
  });
  batchSelect?.addEventListener('change', applyBatchSelection);
  physicalInput?.addEventListener('input', schedulePreview);
  form?.addEventListener('submit', submit);
  document.addEventListener('click', event => {
    const detail = event.target.closest('[data-opname-detail]');
    if (detail) openDetail(detail.dataset.opnameDetail);
  });

  (async () => {
    if (dateInput) dateInput.value = today();
    try {
      await Promise.all([loadBatches(), loadHistory()]);
    } catch (err) {
      toast(err.message, 'Gagal memuat stock opname');
    }
  })();
})();
