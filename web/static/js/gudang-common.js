(() => {
  const esc = value => String(value ?? '').replace(/[&<>"']/g, char => ({
    '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;',
  }[char]));

  const angka = value => new Intl.NumberFormat('id-ID', { maximumFractionDigits: 3 }).format(Number(value || 0));
  const money = value => 'Rp' + new Intl.NumberFormat('id-ID', { maximumFractionDigits: 0 }).format(Number(value || 0));

  const tanggal = value => {
    if (!value) return '-';
    const parts = String(value).slice(0, 10).split('-');
    if (parts.length !== 3) return String(value);
    return new Date(Number(parts[0]), Number(parts[1]) - 1, Number(parts[2]))
      .toLocaleDateString('id-ID', { day: '2-digit', month: 'short', year: 'numeric' });
  };

  const waktu = value => {
    if (!value) return '-';
    const date = new Date(value);
    if (Number.isNaN(date.getTime())) return String(value);
    return date.toLocaleString('id-ID', { dateStyle: 'medium', timeStyle: 'short' });
  };

  const today = () => {
    const date = new Date();
    const pad = number => String(number).padStart(2, '0');
    return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}`;
  };

  async function api(url, options = {}) {
    const opts = { ...options };
    opts.headers = { Accept: 'application/json', ...(options.headers || {}) };
    if (options.body && !(options.body instanceof URLSearchParams) && typeof options.body !== 'string') {
      opts.headers['Content-Type'] = 'application/json';
      opts.body = JSON.stringify(options.body);
    }

    const res = await fetch(url, opts);
    if (res.redirected && new URL(res.url).pathname === '/login') {
      window.location.href = '/login';
      throw new Error('Sesi berakhir. Silakan login kembali.');
    }

    const isJSON = (res.headers.get('Content-Type') || '').includes('application/json');
    const body = isJSON ? await res.json().catch(() => null) : null;
    if (!res.ok) throw new Error(body?.error || `Permintaan gagal (${res.status}).`);
    if (body && Object.prototype.hasOwnProperty.call(body, 'data')) {
      return Object.prototype.hasOwnProperty.call(body, 'meta') ? body : body.data;
    }
    return body;
  }

  async function postForm(url, data) {
    const params = new URLSearchParams();
    Object.entries(data).forEach(([key, value]) => {
      if (value !== undefined && value !== null) params.append(key, String(value));
    });
    return api(url, {
      method: 'POST',
      headers: { 'Content-Type': 'application/x-www-form-urlencoded' },
      body: params,
    });
  }

  const statusMap = {
    BOLEH_DIJUAL: { label: 'Boleh Dijual', cls: 'active' },
    MENDEKATI_KEDALUWARSA: { label: 'Mendekati ED', cls: 'warning' },
    KEDALUWARSA: { label: 'Kedaluwarsa', cls: 'expired' },
    DIBLOKIR: { label: 'Diblokir', cls: 'blocked' },
  };

  const statusLabel = status => statusMap[status] || { label: status || '-', cls: '' };

  const toast = (message, title = 'Gudang') => window.apotekToast?.(message, title);

  window.Gudang = {
    api, postForm, esc, angka, money, tanggal, waktu, today, statusMap, statusLabel, toast,
  };
})();
