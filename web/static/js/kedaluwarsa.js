(() => {
  const { api, postForm, esc, angka, money, tanggal, waktu, statusMap, toast } = window.Gudang;

  const rowsBody = document.getElementById('expiry-rows');
  const historyBody = document.getElementById('expiry-history');
  const listNote = document.getElementById('expiry-list-note');
  const historyNote = document.getElementById('expiry-history-note');
  const searchInput = document.getElementById('expiry-search');
  const statusFilter = document.getElementById('expiry-status');
  const applyButton = document.getElementById('expiry-apply');

  const treatmentDialog = document.getElementById('treatment-dialog');
  const treatmentForm = document.getElementById('treatment-form');
  const treatmentName = document.getElementById('treatment-item-name');
  const treatmentBatch = document.getElementById('treatment-item-batch');
  const treatmentStatus = document.getElementById('treatment-item-status');
  const treatmentLayer = document.getElementById('treatment-layer');
  const treatmentJenis = document.getElementById('treatment-jenis');
  const treatmentSumber = document.getElementById('treatment-sumber');
  const treatmentAlasan = document.getElementById('treatment-alasan');
  const treatmentQty = document.getElementById('treatment-qty');
  const treatmentCompensation = document.getElementById('treatment-compensation');
  const treatmentNote = document.getElementById('treatment-note');
  const treatmentLoss = document.getElementById('treatment-loss');
  const treatmentBlockMeta = document.getElementById('treatment-block-meta');
  const treatmentBlockWarning = document.getElementById('treatment-block-warning');
  const treatmentSubmit = document.getElementById('treatment-submit');

  const blockDialog = document.getElementById('expiry-block-dialog');
  const blockForm = document.getElementById('expiry-block-form');
  const blockReason = document.getElementById('expiry-block-reason');
  const blockBatchId = document.getElementById('expiry-block-batch-id');

  const layerById = new Map();
  let currentDetail = null;
  let totalBatch = 0;

  function expiryBadge(status) {
    const info = statusMap[status] || { label: status || '-', cls: '' };
    const cls = status === 'KEDALUWARSA' ? 'expired' : status === 'DIBLOKIR' ? 'blocked' : 'near';
    return `<span class="expiry-status ${cls}">${esc(info.label)}</span>`;
  }

  function daysText(value) {
    if (!value) return '-';
    const target = new Date(`${String(value).slice(0, 10)}T00:00:00`);
    const today = new Date();
    today.setHours(0, 0, 0, 0);
    const days = Math.round((target - today) / 86400000);
    if (days < 0) return `Lewat ${Math.abs(days)} hari`;
    return `${days} hari tersisa`;
  }

  async function loadSummary() {
    try {
      const ringkasan = await api('/gudang/persediaan/ringkasan');
      document.getElementById('expiry-near').textContent = ringkasan.batch_mendekati_kedaluwarsa;
      document.getElementById('expiry-expired').textContent = ringkasan.batch_kedaluwarsa;
      document.getElementById('expiry-blocked').textContent = ringkasan.batch_diblokir;
    } catch (err) {
      toast(err.message, 'Gagal memuat ringkasan');
    }
  }

  async function loadBatches() {
    if (!rowsBody) return;
    rowsBody.innerHTML = '<tr><td colspan="6" class="muted">Memuat data...</td></tr>';
    try {
      const hasil = await api('/gudang/persediaan?semua=1&page=1&per_page=100');
      const daftar = hasil.data || [];
      totalBatch = Number(hasil.meta?.total || daftar.length);
      rowsBody.innerHTML = daftar.length ? daftar.map(item => {
        const blocked = item.status_jual === 'DIBLOKIR';
        const problematic = ['KEDALUWARSA', 'MENDEKATI_KEDALUWARSA', 'DIBLOKIR'].includes(item.status_jual);
        const hasStock = Number(item.total_stok) > 0;
        const treatment = problematic && hasStock
          ? `<button class="btn btn-primary btn-xs" type="button" data-treatment-batch="${item.batch_id}">Tindak Lanjut</button>`
          : '';
        const block = blocked
          ? '<button class="btn btn-muted btn-xs" type="button" disabled>Terblokir</button>'
          : (hasStock ? `<button class="btn btn-outline btn-xs" type="button" data-block-batch="${item.batch_id}">Blokir</button>` : '');
        return `<tr data-search="${esc(`${item.nama_obat} ${item.kode_obat} ${item.no_batch}`)}" data-status="${esc(item.status_jual)}" data-stock="${Number(item.total_stok)}">
          <td><strong>${esc(item.nama_obat)}</strong><small>${esc(item.kode_obat)} · ${esc(item.satuan_dasar)}</small></td>
          <td><span class="expiry-batch">${esc(item.no_batch)}</span></td>
          <td class="${item.status_jual === 'KEDALUWARSA' ? 'negative' : item.status_jual === 'MENDEKATI_KEDALUWARSA' ? 'amber-text' : ''}"><strong>${tanggal(item.tgl_kadaluarsa)}</strong><small>${daysText(item.tgl_kadaluarsa)}</small></td>
          <td>${expiryBadge(item.status_jual)}</td>
          <td><strong>${angka(item.total_stok)} ${esc(item.satuan_dasar)}</strong></td>
          <td>${treatment}${block}</td>
        </tr>`;
      }).join('') : '<tr><td colspan="6" class="muted">Tidak ada batch.</td></tr>';
      filterRows();
    } catch (err) {
      rowsBody.innerHTML = `<tr><td colspan="6" class="muted">${esc(err.message)}</td></tr>`;
      if (listNote) listNote.textContent = 'Gagal memuat data';
    }
  }

  async function loadHistory() {
    if (!historyBody) return;
    try {
      const hasil = await api('/gudang/tindak-lanjut?page=1&per_page=20');
      const daftar = hasil.data || [];
      historyBody.innerHTML = daftar.length ? daftar.map(item => {
        const jenis = item.jenis === 'RETUR_PBF' ? 'Pengembalian ke PBF' : 'Pemusnahan';
        return `<tr>
          <td>${waktu(item.tanggal)}</td>
          <td><strong>${esc(item.nama_obat)}</strong><small>${esc(item.kode_obat)}</small></td>
          <td><span class="expiry-batch">${esc(item.no_batch)}</span></td>
          <td><span class="expiry-source ${item.jenis === 'RETUR_PBF' ? 'blue' : 'red'}">${jenis}</span></td>
          <td>${angka(item.qty_dasar)} ${esc(item.satuan_dasar)}</td>
          <td class="${item.nilai_kompensasi > 0 ? 'positive' : ''}">${item.nilai_kompensasi > 0 ? `<strong>${money(item.nilai_kompensasi)}</strong>` : money(0)}</td>
          <td class="${item.nilai_kerugian > 0 ? 'negative' : ''}">${item.nilai_kerugian > 0 ? `<strong>${money(item.nilai_kerugian)}</strong>` : money(0)}</td>
          <td>${esc(item.dicatat_oleh)}</td>
        </tr>`;
      }).join('') : '<tr><td colspan="8" class="muted">Belum ada tindak lanjut.</td></tr>';
      if (historyNote) historyNote.textContent = `Menampilkan ${daftar.length} dari ${hasil.meta?.total || daftar.length} transaksi tindak lanjut`;
    } catch (err) {
      if (historyBody) historyBody.innerHTML = `<tr><td colspan="8" class="muted">${esc(err.message)}</td></tr>`;
      if (historyNote) historyNote.textContent = 'Gagal memuat riwayat.';
    }
  }

  function needsBlockFirst() {
    if (!currentDetail) return false;
    return currentDetail.status_batch !== 'DIBLOKIR' && treatmentAlasan.value !== 'KEDALUWARSA';
  }

  function updateTreatmentRule() {
    const needs = needsBlockFirst();
    if (treatmentBlockWarning) treatmentBlockWarning.hidden = !needs;
    if (treatmentSubmit) treatmentSubmit.disabled = needs;
  }

  function renderLayers(detail) {
    currentDetail = detail;
    layerById.clear();
    const layers = (detail.lapisan || []).filter(layer => Number(layer.qty_sisa) > 0);
    layers.forEach(layer => layerById.set(String(layer.receipt_id), layer));
    treatmentLayer.innerHTML = layers.length
      ? layers.map(layer => `<option value="${layer.receipt_id}">${esc(layer.no_faktur)} — sisa ${angka(layer.qty_sisa)} ${esc(detail.satuan_dasar)}</option>`).join('')
      : '<option value="">Tidak ada lapisan bersisa</option>';
    treatmentLayer.disabled = !layers.length;
    updateLayer();
  }

  function selectedLayer() {
    return layerById.get(String(treatmentLayer.value || ''));
  }

  function updateLayer() {
    const layer = selectedLayer();
    if (!layer) {
      treatmentQty.value = '0';
      treatmentQty.max = '0';
      if (treatmentLoss) treatmentLoss.textContent = 'Nilai Kerugian: Rp0';
      return;
    }
    const sisa = Number(layer.qty_sisa || 0);
    treatmentQty.max = String(sisa);
    treatmentQty.value = String(sisa);
    updateLoss();
  }

  function updateLoss() {
    const layer = selectedLayer();
    const qty = Number(treatmentQty.value || 0);
    const compensation = Number(treatmentCompensation.value || 0);
    const price = Number(layer?.harga_beli_per_dasar || 0);
    const perolehan = price * qty;
    if (treatmentCompensation) {
      treatmentCompensation.max = perolehan > 0 ? String(perolehan) : '0';
    }
    if (treatmentLoss) {
      treatmentLoss.textContent = `Nilai Kerugian: ${money(Math.max(0, perolehan - compensation))}`;
    }
  }

  async function openTreatment(batchId) {
    if (!treatmentDialog) return;
    const detail = await api(`/gudang/persediaan/batch/${batchId}`);
    treatmentName.textContent = detail.nama_obat;
    treatmentBatch.textContent = `${detail.no_batch} · total ${angka(detail.total_stok)} ${detail.satuan_dasar}`;
    treatmentStatus.className = `expiry-status ${detail.status_jual === 'DIBLOKIR' ? 'blocked' : detail.status_jual === 'KEDALUWARSA' ? 'expired' : 'near'}`;
    treatmentStatus.textContent = statusMap[detail.status_jual]?.label || detail.status_jual;
    const blocked = detail.status_batch === 'DIBLOKIR';
    if (treatmentBlockMeta) {
      treatmentBlockMeta.hidden = !blocked;
      treatmentBlockMeta.textContent = blocked
        ? `Diblokir oleh ${detail.nama_pemblokir || 'Tidak tercatat'} · ${waktu(detail.tanggal_blokir)} · ${detail.alasan_blokir || '-'}`
        : '';
    }
    treatmentJenis.value = 'PEMUSNAHAN';
    treatmentSumber.value = 'INTERNAL_APOTEK';
    treatmentAlasan.value = blocked ? 'PENARIKAN' : 'KEDALUWARSA';
    treatmentCompensation.value = '0';
    treatmentNote.value = '';
    renderLayers(detail);
    updateTreatmentRule();
    if (treatmentDialog.showModal) treatmentDialog.showModal();
  }

  async function openBlock(batchId) {
    blockBatchId.value = String(batchId);
    blockReason.value = '';
    if (blockDialog?.showModal) blockDialog.showModal();
  }

  function filterRows() {
    if (!rowsBody) return;
    const query = (searchInput?.value || '').toLowerCase().trim();
    const status = statusFilter?.value || 'BERMASALAH';
    const problematic = ['KEDALUWARSA', 'MENDEKATI_KEDALUWARSA', 'DIBLOKIR'];
    const rows = [...rowsBody.querySelectorAll('tr[data-search]')];
    let visible = 0;
    rows.forEach(row => {
      const haystack = `${row.dataset.search || ''} ${row.textContent}`.toLowerCase();
      const hasStock = Number(row.dataset.stock || 0) > 0;
      const statusMatch = status === 'SEMUA'
        || (status === 'BERMASALAH' ? problematic.includes(row.dataset.status) && hasStock : row.dataset.status === status);
      row.hidden = !(haystack.includes(query) && statusMatch);
      if (!row.hidden) visible += 1;
    });
    if (listNote) listNote.textContent = `Menampilkan ${visible} dari ${totalBatch} batch`;
  }

  treatmentLayer?.addEventListener('change', updateLayer);
  treatmentAlasan?.addEventListener('change', updateTreatmentRule);
  treatmentQty?.addEventListener('input', updateLoss);
  treatmentCompensation?.addEventListener('input', updateLoss);

  treatmentForm?.addEventListener('submit', async event => {
    event.preventDefault();
    const layer = selectedLayer();
    const qty = Number(treatmentQty.value || 0);
    if (!layer || qty <= 0) {
      toast('Pilih lapisan dan isi jumlah tindak lanjut lebih dari 0.', 'Tindak lanjut');
      return;
    }
    if (qty > Number(layer.qty_sisa)) {
      toast('Jumlah melebihi sisa stok lapisan.', 'Tindak lanjut');
      return;
    }
    if (needsBlockFirst()) {
      toast('Blokir batch terlebih dahulu untuk alasan Rusak atau Penarikan.', 'Tindak lanjut');
      return;
    }
    const perolehan = Number(layer.harga_beli_per_dasar || 0) * qty;
    if (Number(treatmentCompensation.value || 0) > perolehan) {
      toast('Nilai kompensasi tidak boleh melebihi nilai perolehan.', 'Tindak lanjut');
      return;
    }
    try {
      await postForm('/gudang/tindak-lanjut', {
        batch_receipt_id: layer.receipt_id,
        jenis: treatmentJenis.value,
        sumber_tindak_lanjut: treatmentSumber.value,
        alasan: treatmentAlasan.value,
        qty_dasar: qty,
        nilai_kompensasi: Number(treatmentCompensation.value || 0),
        catatan: treatmentNote.value.trim(),
        kembali: '/kedaluwarsa',
      });
      treatmentDialog.close();
      toast('Tindak lanjut berhasil dicatat.', 'Kedaluwarsa & Blokir');
      await Promise.all([loadSummary(), loadBatches(), loadHistory()]);
    } catch (err) {
      toast(err.message, 'Gagal menyimpan tindak lanjut');
    }
  });

  blockForm?.addEventListener('submit', async event => {
    event.preventDefault();
    const id = blockBatchId.value;
    const alasan = blockReason.value.trim();
    if (!id || !alasan) return;
    try {
      await postForm(`/gudang/persediaan/batch/${id}/blokir`, { alasan, kembali: '/kedaluwarsa' });
      blockDialog.close();
      toast('Batch berhasil diblokir.', 'Kedaluwarsa & Blokir');
      await Promise.all([loadSummary(), loadBatches()]);
    } catch (err) {
      toast(err.message, 'Gagal memblokir batch');
    }
  });

  applyButton?.addEventListener('click', filterRows);
  searchInput?.addEventListener('input', filterRows);
  statusFilter?.addEventListener('change', filterRows);

  document.addEventListener('click', event => {
    const treatment = event.target.closest('[data-treatment-batch]');
    if (treatment) {
      openTreatment(treatment.dataset.treatmentBatch).catch(err => toast(err.message, 'Gagal memuat batch'));
      return;
    }
    const block = event.target.closest('[data-block-batch]');
    if (block) openBlock(block.dataset.blockBatch);
  });

  (async () => {
    await Promise.all([loadSummary(), loadBatches(), loadHistory()]);
  })();
})();
