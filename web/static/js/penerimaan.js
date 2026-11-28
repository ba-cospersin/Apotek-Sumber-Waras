(() => {
  const { api, esc, angka, money, tanggal, today, toast } = window.Gudang;

  const form = document.getElementById('receiving-form');
  const supplierSelect = document.getElementById('receiving-supplier');
  const invoiceInput = document.getElementById('receiving-invoice');
  const invoiceDate = document.getElementById('receiving-invoice-date');
  const receiveDate = document.getElementById('receiving-date');
  const totalInput = document.getElementById('receiving-invoice-total');
  const rowsBody = document.getElementById('receiving-rows');
  const addButton = document.getElementById('receiving-add-row');
  const rowCount = document.getElementById('receiving-row-count');
  const totalDisplay = document.getElementById('receiving-total-display');
  const historyBody = document.getElementById('receiving-history');
  const historyNote = document.getElementById('receiving-history-note');
  const errorBox = document.getElementById('receiving-error');
  const detailDialog = document.getElementById('receiving-detail-dialog');
  const detailBody = document.getElementById('receiving-detail-body');

  let options = { pbf: [], obat: [] };
  const obatById = new Map();

  function showError(message) {
    if (!errorBox) return;
    errorBox.textContent = message || '';
    errorBox.hidden = !message;
  }

  function setToday() {
    if (invoiceDate) invoiceDate.value = today();
    if (receiveDate) receiveDate.value = today();
  }

  async function loadOptions() {
    options = await api('/gudang/opsi/penerimaan');
    obatById.clear();
    options.obat.forEach(obat => obatById.set(String(obat.id), obat));

    supplierSelect.innerHTML = '<option value="">Pilih PBF</option>' + options.pbf
      .map(pbf => `<option value="${pbf.id}">${esc(pbf.nama_pbf)}</option>`)
      .join('');
  }

  function medicineOptions(selected) {
    return '<option value="">Pilih obat</option>' + options.obat.map(obat =>
      `<option value="${obat.id}" ${String(obat.id) === String(selected) ? 'selected' : ''}>${esc(obat.kode)} - ${esc(obat.nama)}</option>`
    ).join('');
  }

  function unitOptions(obat, selected) {
    if (!obat) return '<option value="">Pilih</option>';
    return obat.satuan.map(satuan =>
      `<option value="${satuan.id}" ${String(satuan.id) === String(selected) ? 'selected' : ''}>${esc(satuan.nama_satuan)}</option>`
    ).join('');
  }

  function batchPrefix(obat) {
    return (obat?.kode || '').replace(/[^A-Za-z]/g, '').toUpperCase().slice(0, 3)
      || (obat?.nama || '').replace(/[^A-Za-z]/g, '').toUpperCase().slice(0, 3)
      || 'OBT';
  }

  function suggestBatchNo(obat, expiry) {
    if (!obat) return '';
    const parts = String(expiry || '').slice(0, 10).split('-');
    if (parts.length !== 3) return '';
    const [year, month] = parts;
    const sameMonth = (obat.batches || []).filter(
      batch => String(batch.tgl_kadaluarsa).slice(0, 7) === `${year}-${month}`
    );
    let max = 0;
    sameMonth.forEach(batch => {
      const match = /-(\d+)$/.exec(batch.no_batch);
      if (match) max = Math.max(max, Number(match[1]));
    });
    return `${batchPrefix(obat)}-${month}-${year}-${String(max + 1).padStart(2, '0')}`;
  }

  function batchNote(batch) {
    if (batch.status_batch === 'DIBLOKIR') return 'Diblokir';
    const expiry = new Date(`${batch.tgl_kadaluarsa}T00:00:00`);
    const now = new Date();
    now.setHours(0, 0, 0, 0);
    const cutoff = new Date(now);
    cutoff.setMonth(cutoff.getMonth() + 1);
    if (expiry <= now) return 'Kedaluwarsa';
    if (expiry <= cutoff) return 'Mendekati ED';
    return '';
  }

  function existingBatch(obat, code) {
    return (obat?.batches || []).find(batch => batch.no_batch === code);
  }

  function batchOptions(obat, selected) {
    const batches = [...(obat?.batches || [])].sort((a, b) =>
      String(a.tgl_kadaluarsa).localeCompare(String(b.tgl_kadaluarsa)) || a.id - b.id
    );
    const optionsList = ['<option value="__new__">+ Batch baru</option>'];
    batches.forEach(batch => {
      const note = batchNote(batch);
      const blocked = batch.status_batch === 'DIBLOKIR';
      const detail = `${batch.no_batch} · ED ${tanggal(batch.tgl_kadaluarsa)} · stok ${angka(batch.qty_sisa)} ${obat.satuan_dasar}${note ? ` · ${note}` : ''}${blocked ? ' · tidak bisa dipilih' : ''}`;
      optionsList.push(
        `<option value="${esc(batch.no_batch)}" title="${esc(detail)}" ${batch.no_batch === selected ? 'selected' : ''} ${blocked ? 'disabled' : ''}>` +
        `${esc(batch.no_batch)}</option>`
      );
    });
    return optionsList.join('');
  }

  function setBatchError(tr, message) {
    const node = tr.querySelector('[data-batch-error]');
    if (!node) return;
    node.textContent = message || '';
    node.hidden = !message;
  }

  function validateBatch(tr, tampilkanKosong = false) {
    const obat = obatById.get(tr.querySelector('[data-medicine]').value);
    const select = tr.querySelector('[data-batch-select]');
    const codeInput = tr.querySelector('[data-batch-new]');
    const expiry = tr.querySelector('[data-expiry]');

    if (!obat) {
      setBatchError(tr, '');
      return false;
    }
    if (select.value !== '__new__') {
      setBatchError(tr, '');
      return true;
    }

    const code = codeInput.value.trim().toUpperCase();
    const date = expiry.value;
    if (!date) {
      setBatchError(tr, tampilkanKosong ? 'Isi tanggal ED.' : '');
      return false;
    }
    if (!code) {
      setBatchError(tr, tampilkanKosong ? 'Isi kode batch.' : '');
      return false;
    }
    const match = /^([A-Z0-9]+)-(\d{2})-(\d{4})-(\d{2,})$/.exec(code);
    if (!match) {
      setBatchError(tr, 'Format: PREFIX-BULAN-TAHUN-URUT.');
      return false;
    }
    const [year, month] = date.split('-');
    if (match[2] !== month || match[3] !== year) {
      setBatchError(tr, 'Bulan/tahun harus sama dengan ED.');
      return false;
    }

    const existing = existingBatch(obat, code);
    if (existing) {
      if (existing.status_batch === 'DIBLOKIR') {
        setBatchError(tr, 'Batch diblokir.');
        return false;
      }
      if (existing.tgl_kadaluarsa !== date) {
        setBatchError(tr, `Kode dipakai ED ${tanggal(existing.tgl_kadaluarsa)}.`);
        return false;
      }
    }

    setBatchError(tr, '');
    return true;
  }

  function updateStockHint(tr) {
    const hint = tr.querySelector('[data-stock-hint]');
    if (!hint) return;
    const obat = obatById.get(tr.querySelector('[data-medicine]').value);
    const select = tr.querySelector('[data-batch-select]');
    const code = select.value === '__new__'
      ? tr.querySelector('[data-batch-new]').value.trim().toUpperCase()
      : select.value;
    const batch = existingBatch(obat, code);
    const unit = obat?.satuan.find(satuan => String(satuan.id) === tr.querySelector('[data-unit]').value);

    if (!obat || !batch) {
      hint.hidden = true;
      hint.textContent = '';
      hint.title = '';
      return;
    }
    hint.hidden = false;
    if (batch.status_batch === 'DIBLOKIR') {
      hint.textContent = 'Diblokir';
      hint.title = 'Batch diblokir - tidak bisa menerima stok baru';
      return;
    }
    const stok = Number(batch.qty_sisa || 0);
    const isi = Number(unit?.isi_per_satuan_dasar || 0);
    hint.textContent = `Stok ${angka(stok)}`;
    hint.title = isi > 1 && unit
      ? `Stok: ${angka(stok)} ${obat.satuan_dasar} (≈ ${angka(stok / isi)} ${unit.nama_satuan})`
      : `Stok: ${angka(stok)} ${obat.satuan_dasar}`;
  }

  function updateBatchUI(tr) {
    const obat = obatById.get(tr.querySelector('[data-medicine]').value);
    const select = tr.querySelector('[data-batch-select]');
    const codeInput = tr.querySelector('[data-batch-new]');
    const expiry = tr.querySelector('[data-expiry]');
    const isNew = select.value === '__new__';
    const batch = existingBatch(obat, select.value);
    select.title = !obat
      ? 'Pilih obat dulu'
      : batch
        ? `${batch.no_batch} · ED ${tanggal(batch.tgl_kadaluarsa)} · stok ${angka(batch.qty_sisa)} ${obat.satuan_dasar}`
        : 'Batch baru';

    if (!isNew && batch) {
      codeInput.value = '';
      delete codeInput.dataset.manual;
      expiry.value = batch.tgl_kadaluarsa;
    } else if (isNew) {
      if (select.dataset.lastMode !== 'new') {
        expiry.value = '';
        codeInput.value = '';
        delete codeInput.dataset.manual;
      }
      const suggestion = suggestBatchNo(obat, expiry.value);
      if (!codeInput.dataset.manual && suggestion) codeInput.value = suggestion;
      codeInput.placeholder = suggestion ? `Contoh: ${suggestion}` : 'Kode otomatis';
    }

    codeInput.hidden = !isNew || !expiry.value;
    codeInput.disabled = !obat || (isNew && !expiry.value);
    expiry.disabled = !obat;
    expiry.readOnly = !isNew;
    select.dataset.lastMode = isNew ? 'new' : 'existing';
    setBatchError(tr, '');
    updateStockHint(tr);
  }

  function refreshBatches(tr, selected) {
    const medicine = tr.querySelector('[data-medicine]');
    const obat = obatById.get(medicine.value);
    medicine.title = medicine.options[medicine.selectedIndex]?.text || '';
    const select = tr.querySelector('[data-batch-select]');
    select.innerHTML = obat ? batchOptions(obat, selected) : '<option value="">Pilih obat dulu</option>';
    select.disabled = !obat;
    const adaBatch = (obat?.batches || []).some(batch => batch.no_batch === selected);
    if (adaBatch) select.value = selected;
    else select.value = obat ? '__new__' : '';
    updateBatchUI(tr);
  }

  function updateUnitTitle(tr) {
    const obat = obatById.get(tr.querySelector('[data-medicine]').value);
    const unit = tr.querySelector('[data-unit]');
    const satuan = obat?.satuan.find(item => String(item.id) === unit.value);
    unit.title = satuan ? `1 ${satuan.nama_satuan} = ${angka(satuan.isi_per_satuan_dasar)} ${obat.satuan_dasar}` : '';
  }

  function refreshUnits(tr, selected) {
    const obat = obatById.get(tr.querySelector('[data-medicine]').value);
    const unit = tr.querySelector('[data-unit]');
    unit.innerHTML = unitOptions(obat, selected);
    unit.disabled = !obat;
    tr.querySelector('[data-qty]').disabled = !obat;
    tr.querySelector('[data-price]').disabled = !obat;
    updateUnitTitle(tr);
  }

  function addRow(data = {}) {
    const tr = document.createElement('tr');
    tr.innerHTML = `
      <td><select class="control" data-medicine>${medicineOptions(data.medicine_id)}</select></td>
      <td><div class="receiving-batch-cell"><select class="control" data-batch-select disabled></select><input class="control" data-batch-new placeholder="Kode batch" hidden disabled><small class="receiving-batch-error" data-batch-error hidden></small></div></td>
      <td><input class="control" data-expiry type="date" value="${esc(data.tgl_kadaluarsa || '')}" disabled></td>
      <td><select class="control" data-unit disabled></select><small class="receiving-stock-hint" data-stock-hint hidden></small></td>
      <td><input class="control receiving-qty" data-qty type="number" min="1" step="0.001" value="${data.qty || 1}" disabled></td>
      <td><input class="control receiving-price" data-price type="number" min="0.01" step="0.01" required placeholder="&gt; 0" title="Harga per satuan, wajib lebih dari 0" value="${data.harga_beli > 0 ? data.harga_beli : ''}" disabled></td>
      <td><strong data-base-qty>-</strong></td>
      <td><strong data-base-price>Rp0</strong></td>
      <td><button class="icon-button danger-text" type="button" data-receiving-remove aria-label="Hapus baris">×</button></td>`;
    rowsBody.appendChild(tr);
    refreshUnits(tr, data.unit_id);
    refreshBatches(tr, data.no_batch);
    if (data.tgl_kadaluarsa) {
      tr.querySelector('[data-expiry]').value = data.tgl_kadaluarsa;
      updateBatchUI(tr);
    }
    recalc();
    return tr;
  }

  function rowData(tr) {
    const obat = obatById.get(tr.querySelector('[data-medicine]').value);
    const unit = obat?.satuan.find(satuan => String(satuan.id) === tr.querySelector('[data-unit]').value);
    const select = tr.querySelector('[data-batch-select]');
    const codeInput = tr.querySelector('[data-batch-new]');
    const noBatch = select.value === '__new__' ? codeInput.value.trim().toUpperCase() : select.value;
    return {
      obat,
      unit,
      noBatch,
      tglKadaluarsa: tr.querySelector('[data-expiry]').value,
      qty: Number(tr.querySelector('[data-qty]').value || 0),
      harga: Number(tr.querySelector('[data-price]').value || 0),
    };
  }

  function recalc() {
    let total = 0;
    rowsBody.querySelectorAll('tr').forEach(tr => {
      const { obat, unit, qty, harga } = rowData(tr);
      const isi = Number(unit?.isi_per_satuan_dasar || 0);
      const baseQty = isi ? qty * isi : 0;
      const basePrice = isi ? harga / isi : 0;
      tr.querySelector('[data-base-qty]').textContent = isi ? `${angka(baseQty)} ${esc(obat.satuan_dasar)}` : '-';
      tr.querySelector('[data-base-price]').textContent = money(basePrice);
      total += qty * harga;
    });
    if (totalDisplay) totalDisplay.textContent = money(total);
    if (totalInput) totalInput.value = money(total);
    if (rowCount) rowCount.textContent = `${rowsBody.querySelectorAll('tr').length} Item`;
  }

  async function loadHistory() {
    if (!historyBody) return;
    try {
      const hasil = await api('/gudang/penerimaan?page=1&per_page=20');
      const daftar = hasil.data || [];
      historyBody.innerHTML = daftar.length ? daftar.map(item => `
        <tr>
          <td class="mono">${esc(item.no_faktur)}</td>
          <td>${tanggal(item.tgl_faktur)}</td>
          <td>${esc(item.nama_pbf)}</td>
          <td>${item.jumlah_item} item</td>
          <td><strong>${money(item.total)}</strong></td>
          <td>${esc(item.dicatat_oleh)}</td>
          <td><button class="btn btn-outline btn-xs" type="button" data-receiving-detail="${item.purchase_id}">Detail</button></td>
        </tr>`).join('') : '<tr><td colspan="7" class="muted">Belum ada penerimaan.</td></tr>';
      if (historyNote) historyNote.textContent = `Menampilkan ${daftar.length} dari ${hasil.meta?.total || daftar.length} penerimaan`;
    } catch (err) {
      if (historyBody) historyBody.innerHTML = `<tr><td colspan="7" class="muted">${esc(err.message)}</td></tr>`;
      if (historyNote) historyNote.textContent = 'Gagal memuat riwayat';
    }
  }

  async function openDetail(id) {
    if (!detailDialog || !detailBody) return;
    detailBody.innerHTML = '<p class="muted">Memuat detail...</p>';
    if (detailDialog.showModal) detailDialog.showModal();
    try {
      const detail = await api(`/gudang/penerimaan/${id}`);
      detailBody.innerHTML = `
        <div class="receiving-detail-meta">
          <div><span>No. Faktur</span><strong>${esc(detail.no_faktur)}</strong></div>
          <div><span>PBF</span><strong>${esc(detail.nama_pbf)}</strong></div>
          <div><span>Tanggal Faktur</span><strong>${tanggal(detail.tgl_faktur)}</strong></div>
          <div><span>Total</span><strong>${money(detail.total)}</strong></div>
          <div><span>Dicatat Oleh</span><strong>${esc(detail.dicatat_oleh)}</strong></div>
        </div>
        <div class="table-wrap receiving-detail-table-wrap">
          <table class="data-table receiving-detail-table">
            <colgroup><col style="width:30%"><col style="width:17%"><col style="width:14%"><col style="width:14%"><col style="width:11%"><col style="width:14%"></colgroup>
            <thead><tr><th>Obat</th><th>Batch</th><th>ED</th><th>Diterima</th><th>Sisa</th><th>Harga Beli/Dasar</th></tr></thead>
            <tbody>
              ${(detail.items || []).map(item => `<tr><td><strong>${esc(item.nama_obat)}</strong><small>${esc(item.kode_obat)}</small></td><td><span class="batch-chip">${esc(item.no_batch)}</span></td><td>${tanggal(item.tgl_kadaluarsa)}</td><td>${angka(item.qty_diterima)} ${esc(item.satuan_dasar)}</td><td>${angka(item.qty_sisa)} ${esc(item.satuan_dasar)}</td><td>${money(item.harga_beli_per_dasar)}</td></tr>`).join('')}
            </tbody>
          </table>
        </div>`;
    } catch (err) {
      detailBody.innerHTML = `<p class="muted">${esc(err.message)}</p>`;
    }
  }

  async function submit(event) {
    event.preventDefault();
    showError('');
    if (!form.reportValidity()) return;

    const rows = [...rowsBody.querySelectorAll('tr')];
    const items = rows.map(tr => {
      const { obat, unit, noBatch, tglKadaluarsa, qty, harga } = rowData(tr);
      return {
        medicine_id: Number(obat?.id || 0),
        unit_id: Number(unit?.id || 0),
        no_batch: noBatch,
        tgl_kadaluarsa: tglKadaluarsa,
        qty,
        harga_beli: harga,
      };
    }).filter(item => item.medicine_id || item.no_batch || item.qty);

    if (!items.length) {
      showError('Tambahkan minimal satu baris obat.');
      return;
    }
    const invalid = items.find(item => !item.medicine_id || !item.unit_id || !item.no_batch || !item.tgl_kadaluarsa || item.qty <= 0 || item.harga_beli <= 0);
    if (invalid) {
      showError('Lengkapi obat, batch, tanggal ED, satuan, qty, dan harga lebih dari 0 pada setiap baris.');
      return;
    }
    for (const tr of rows) {
      if (!validateBatch(tr, true)) {
        showError('Periksa kembali nomor batch dan tanggal ED.');
        return;
      }
    }

    try {
      const hasil = await api('/gudang/penerimaan', {
        method: 'POST',
        body: {
          supplier_id: Number(supplierSelect.value),
          no_faktur: invoiceInput.value.trim(),
          tgl_faktur: invoiceDate.value,
          tgl_terima: receiveDate.value,
          items,
        },
      });
      toast(`Penerimaan ${hasil.no_faktur} tersimpan (${hasil.items?.length || 0} item).`, 'Penerimaan');
      invoiceInput.value = '';
      setToday();
      rowsBody.innerHTML = '';
      addRow();
      await loadHistory();
    } catch (err) {
      showError(err.message);
      toast(err.message, 'Penerimaan gagal');
    }
  }

  document.addEventListener('change', event => {
    const tr = event.target.closest('#receiving-rows tr');
    if (!tr) return;
    if (event.target.matches('[data-medicine]')) {
      refreshUnits(tr);
      refreshBatches(tr);
      recalc();
    } else if (event.target.matches('[data-batch-select]')) {
      updateBatchUI(tr);
      recalc();
    } else if (event.target.matches('[data-unit]')) {
      updateUnitTitle(tr);
      recalc();
      updateStockHint(tr);
    }
  });

  document.addEventListener('input', event => {
    const tr = event.target.closest('#receiving-rows tr');
    if (!tr) return;
    if (event.target.matches('[data-batch-new]')) {
      event.target.dataset.manual = '1';
      validateBatch(tr);
      updateStockHint(tr);
      return;
    }
    if (event.target.matches('[data-expiry]')) {
      const select = tr.querySelector('[data-batch-select]');
      const codeInput = tr.querySelector('[data-batch-new]');
      if (select?.value === '__new__') {
        const hasDate = Boolean(event.target.value);
        const obat = obatById.get(tr.querySelector('[data-medicine]').value);
        codeInput.hidden = !hasDate;
        codeInput.disabled = !hasDate;
        if (hasDate && !codeInput.dataset.manual) codeInput.value = suggestBatchNo(obat, event.target.value);
        if (!hasDate && !codeInput.dataset.manual) codeInput.value = '';
        codeInput.placeholder = hasDate ? `Contoh: ${suggestBatchNo(obat, event.target.value)}` : 'Kode otomatis';
      }
      validateBatch(tr);
      updateStockHint(tr);
      return;
    }
    recalc();
  });

  document.addEventListener('click', event => {
    const remove = event.target.closest('[data-receiving-remove]');
    if (remove) {
      remove.closest('tr')?.remove();
      if (!rowsBody.querySelector('tr')) addRow();
      recalc();
      return;
    }
    const detail = event.target.closest('[data-receiving-detail]');
    if (detail) openDetail(detail.dataset.receivingDetail);
  });

  addButton?.addEventListener('click', () => addRow());
  form?.addEventListener('submit', submit);

  (async () => {
    setToday();
    try {
      await loadOptions();
      addRow();
      await loadHistory();
    } catch (err) {
      showError(err.message);
      toast(err.message, 'Gagal memuat data');
    }
  })();
})();
