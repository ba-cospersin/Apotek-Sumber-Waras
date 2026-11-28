(() => {
  const { api, postForm, esc, angka, money, tanggal, waktu, statusMap, toast } = window.Gudang;

  const rowsBody = document.getElementById('batch-rows');
  const summaryText = document.getElementById('batch-summary-text');
  const listNote = document.getElementById('batch-list-note');
  const searchInput = document.getElementById('batch-search-input');
  const statusFilter = document.getElementById('batch-status-filter');
  const applyButton = document.getElementById('batch-apply-filter');
  const detailDialog = document.getElementById('batch-detail-dialog');
  const detailBlock = document.getElementById('batch-detail-block');
  const detailBlockInfo = document.getElementById('batch-detail-block-info');
  const blockDialog = document.getElementById('block-dialog');
  const blockForm = document.getElementById('block-form');
  const blockReason = document.getElementById('block-reason');
  const blockBatchId = document.getElementById('block-batch-id');

  function badge(status) {
    const info = statusMap[status] || { label: status || '-', cls: '' };
    return `<span class="batch-status ${info.cls}">${esc(info.label)}</span>`;
  }

  async function loadSummary() {
    try {
      const ringkasan = await api('/gudang/persediaan/ringkasan');
      if (summaryText) {
        summaryText.textContent = `${ringkasan.total_batch} batch · ${ringkasan.batch_boleh_dijual} boleh dijual · ${ringkasan.batch_mendekati_kedaluwarsa} mendekati ED · ${ringkasan.batch_diblokir} diblokir · stok boleh dijual ${angka(ringkasan.stok_boleh_dijual)}`;
      }
    } catch (err) {
      if (summaryText) summaryText.textContent = err.message;
    }
  }

  async function loadBatches() {
    if (!rowsBody) return;
    rowsBody.innerHTML = '<tr><td colspan="8" class="muted">Memuat data...</td></tr>';
    const params = new URLSearchParams({ page: '1', per_page: '100' });
    if (searchInput?.value.trim()) params.set('q', searchInput.value.trim());
    if (statusFilter?.value) params.set('status', statusFilter.value);

    try {
      const hasil = await api(`/gudang/persediaan?${params.toString()}`);
      const daftar = hasil.data || [];
      rowsBody.innerHTML = daftar.length ? daftar.map(item => {
        const info = statusMap[item.status_jual] || { label: item.status_jual, cls: '' };
        const expiryClass = item.status_jual === 'KEDALUWARSA' ? 'red-text' : item.status_jual === 'MENDEKATI_KEDALUWARSA' ? 'amber-text' : '';
        const sellableClass = item.stok_boleh_dijual > 0 ? 'green-text' : 'red-text';
        return `
          <tr class="batch-data-row" data-search="${esc(`${item.nama_obat} ${item.kode_obat} ${item.no_batch}`)}" data-status="${esc(item.status_jual)}">
            <td><button class="batch-expand" type="button" data-detail-batch="${item.batch_id}" aria-label="Lihat detail">›</button></td>
            <td><strong>${esc(item.nama_obat)}</strong><small>${esc(item.kode_obat)} · ${esc(item.satuan_dasar)}</small></td>
            <td><span class="batch-chip">${esc(item.no_batch)}</span></td>
            <td class="${expiryClass}">${tanggal(item.tgl_kadaluarsa)}</td>
            <td>${badge(item.status_jual)}</td>
            <td>${angka(item.total_stok)} ${esc(item.satuan_dasar)}</td>
            <td class="sellable ${sellableClass}">${angka(item.stok_boleh_dijual)} ${esc(item.satuan_dasar)}</td>
            <td><button class="batch-view-btn" type="button" data-detail-batch="${item.batch_id}" aria-label="Lihat penelusuran" title="Detail batch">›</button></td>
          </tr>`;
      }).join('') : '<tr><td colspan="8" class="muted">Tidak ada batch yang cocok.</td></tr>';
      if (listNote) listNote.textContent = `Menampilkan ${daftar.length} dari ${hasil.meta?.total || daftar.length} batch`;
    } catch (err) {
      rowsBody.innerHTML = `<tr><td colspan="8" class="muted">${esc(err.message)}</td></tr>`;
      if (listNote) listNote.textContent = 'Gagal memuat data';
    }
  }

  async function openDetail(batchId) {
    if (!detailDialog) return;
    try {
      const detail = await api(`/gudang/persediaan/batch/${batchId}`);
      document.getElementById('batch-detail-name').textContent = detail.nama_obat;
      document.getElementById('batch-detail-code').textContent = `${detail.kode_obat} · ${detail.satuan_dasar}`;
      document.getElementById('batch-detail-status').innerHTML = badge(detail.status_jual);
      document.getElementById('batch-detail-no').textContent = detail.no_batch;
      document.getElementById('batch-detail-expiry').textContent = tanggal(detail.tgl_kadaluarsa);
      document.getElementById('batch-detail-total').textContent = `${angka(detail.total_stok)} ${detail.satuan_dasar}`;
      document.getElementById('batch-detail-sellable').textContent = `${angka(detail.stok_boleh_dijual)} ${detail.satuan_dasar}`;
      document.getElementById('batch-detail-layers').innerHTML = (detail.lapisan || []).length
        ? detail.lapisan.map(layer => `<div class="drawer-layer"><strong>${esc(layer.no_faktur)}</strong><span>${tanggal(layer.tanggal_terima)} — ${angka(layer.qty_sisa)} ${esc(detail.satuan_dasar)}</span><small>Harga dasar ${money(layer.harga_beli_per_dasar)} / ${esc(detail.satuan_dasar)}</small></div>`).join('')
        : '<p class="muted">Belum ada lapisan penerimaan.</p>';

      if (detailBlockInfo) {
        const blocked = detail.status_batch === 'DIBLOKIR';
        detailBlockInfo.hidden = !blocked;
        detailBlockInfo.innerHTML = blocked
          ? `<strong>Diblokir</strong><span>Oleh ${esc(detail.nama_pemblokir || 'Tidak tercatat')} · ${waktu(detail.tanggal_blokir)}</span><small>Alasan: ${esc(detail.alasan_blokir || '-')}</small>`
          : '';
      }
      detailBlock.dataset.batchId = String(detail.batch_id);
      detailBlock.disabled = detail.status_batch === 'DIBLOKIR';
      detailBlock.textContent = detail.status_batch === 'DIBLOKIR' ? 'Sudah Diblokir' : 'Blokir Batch';
      if (detailDialog.showModal) detailDialog.showModal();
    } catch (err) {
      toast(err.message, 'Gagal memuat detail');
    }
  }

  detailBlock?.addEventListener('click', () => {
    if (detailBlock.disabled) return;
    blockBatchId.value = detailBlock.dataset.batchId || '';
    blockReason.value = '';
    detailDialog?.close();
    if (blockDialog?.showModal) blockDialog.showModal();
  });

  blockForm?.addEventListener('submit', async event => {
    event.preventDefault();
    const id = blockBatchId.value;
    const alasan = blockReason.value.trim();
    if (!id || !alasan) return;
    try {
      await postForm(`/gudang/persediaan/batch/${id}/blokir`, { alasan, kembali: '/cek-stok' });
      blockDialog?.close();
      toast('Batch berhasil diblokir.', 'Cek Stok');
      await Promise.all([loadSummary(), loadBatches()]);
    } catch (err) {
      toast(err.message, 'Gagal memblokir batch');
    }
  });

  applyButton?.addEventListener('click', loadBatches);
  statusFilter?.addEventListener('change', loadBatches);
  searchInput?.addEventListener('keydown', event => {
    if (event.key === 'Enter') {
      event.preventDefault();
      loadBatches();
    }
  });

  document.addEventListener('click', event => {
    const detailButton = event.target.closest('[data-detail-batch]');
    if (detailButton) openDetail(detailButton.dataset.detailBatch);
  });

  (async () => {
    await Promise.all([loadSummary(), loadBatches()]);
  })();
})();
