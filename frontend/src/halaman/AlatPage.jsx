import { useEffect, useState } from 'react'
import klien from '../api/klien'

export default function AlatPage() {
  const pengguna = JSON.parse(sessionStorage.getItem('pengguna') || '{}')
  const isAdmin = pengguna.peran === 'admin'

  const [daftarAlat, setDaftarAlat] = useState([])
  const [daftarKategori, setDaftarKategori] = useState([])
  const [meta, setMeta] = useState(null)
  const [halaman, setHalaman] = useState(1)
  const [cari, setCari] = useState('')
  const [filterKategori, setFilterKategori] = useState('')

  const [form, setForm] = useState({
    kategori_id: '',
    kode_alat: '',
    nama_alat: '',
    stok: 1,
    kondisi: 'Baik',
  })
  const [idEdit, setIdEdit] = useState(null)
  const [sedangMemuat, setSedangMemuat] = useState(false)
  const [pesanSukses, setPesanSukses] = useState('')
  const [pesanGalat, setPesanGalat] = useState('')

  async function muatData() {
    setSedangMemuat(true)
    try {
      const [resAlat, resKat] = await Promise.all([
        klien.get('/alat', {
          params: {
            halaman,
            per_halaman: 5,
            cari,
            kategori_id: filterKategori || undefined,
          },
        }),
        klien.get('/kategori'),
      ])
      setDaftarAlat(resAlat.data.data || [])
      setMeta(resAlat.data.meta)
      setDaftarKategori(resKat.data.data || [])
    } catch (err) {
      setPesanGalat(err.response?.data?.pesan || 'Gagal memuat data alat')
    } finally {
      setSedangMemuat(false)
    }
  }

  useEffect(() => {
    const jeda = setTimeout(muatData, 300)
    return () => clearTimeout(jeda)
  }, [halaman, cari, filterKategori])

  async function tanganiSimpan(e) {
    e.preventDefault()
    setPesanSukses('')
    setPesanGalat('')
    const payload = {
      ...form,
      kategori_id: Number(form.kategori_id),
      stok: Number(form.stok),
    }
    try {
      if (idEdit) {
        const res = await klien.put(`/alat/${idEdit}`, payload)
        setPesanSukses(res.data.pesan)
      } else {
        const res = await klien.post('/alat', payload)
        setPesanSukses(res.data.pesan)
      }
      setForm({ kategori_id: '', kode_alat: '', nama_alat: '', stok: 1, kondisi: 'Baik' })
      setIdEdit(null)
      muatData()
    } catch (err) {
      const detail = err.response?.data?.galat?.map((g) => `${g.field}: ${g.pesan}`).join(', ')
      setPesanGalat(detail || err.response?.data?.pesan || 'Gagal menyimpan data alat')
    }
  }

  function mulaiEdit(item) {
    setIdEdit(item.id)
    setForm({
      kategori_id: item.kategori_id,
      kode_alat: item.kode_alat,
      nama_alat: item.nama_alat,
      stok: item.stok,
      kondisi: item.kondisi,
    })
  }

  async function tanganiHapus(id) {
    if (!window.confirm('Hapus alat ini dari inventaris?')) return
    setPesanSukses('')
    setPesanGalat('')
    try {
      const res = await klien.delete(`/alat/${id}`)
      setPesanSukses(res.data.pesan)
      muatData()
    } catch (err) {
      setPesanGalat(err.response?.data?.pesan || 'Gagal menghapus alat')
    }
  }

  return (
    <div>
      <h2>Inventaris Alat Laboratorium</h2>
      {pesanSukses && <div className="alert alert-success">{pesanSukses}</div>}
      {pesanGalat && <div className="alert alert-error">{pesanGalat}</div>}

      {isAdmin && (
        <div className="card">
          <h3>{idEdit ? 'Ubah Data Alat' : 'Tambah Alat Baru'}</h3>
          <form onSubmit={tanganiSimpan}>
            <div className="form-grid">
              <div className="form-group">
                <label>Kategori</label>
                <select
                  value={form.kategori_id}
                  onChange={(e) => setForm({ ...form, kategori_id: e.target.value })}
                  required
                >
                  <option value="">-- Pilih Kategori --</option>
                  {daftarKategori.map((k) => (
                    <option key={k.id} value={k.id}>{k.nama}</option>
                  ))}
                </select>
              </div>
              <div className="form-group">
                <label>Kode Alat</label>
                <input
                  type="text"
                  value={form.kode_alat}
                  onChange={(e) => setForm({ ...form, kode_alat: e.target.value })}
                  placeholder="LAB-IOT-02"
                  required
                />
              </div>
              <div className="form-group">
                <label>Nama Alat</label>
                <input
                  type="text"
                  value={form.nama_alat}
                  onChange={(e) => setForm({ ...form, nama_alat: e.target.value })}
                  required
                />
              </div>
              <div className="form-group">
                <label>Stok</label>
                <input
                  type="number"
                  min="0"
                  value={form.stok}
                  onChange={(e) => setForm({ ...form, stok: e.target.value })}
                  required
                />
              </div>
              <div className="form-group">
                <label>Kondisi</label>
                <select
                  value={form.kondisi}
                  onChange={(e) => setForm({ ...form, kondisi: e.target.value })}
                >
                  <option value="Baik">Baik</option>
                  <option value="Rusak Ringan">Rusak Ringan</option>
                  <option value="Perbaikan">Perbaikan</option>
                </select>
              </div>
            </div>
            <div className="actions">
              <button type="submit" className="btn btn-primary">
                {idEdit ? 'Perbarui Alat' : 'Tambah Alat'}
              </button>
              {idEdit && (
                <button
                  type="button"
                  className="btn btn-secondary"
                  onClick={() => {
                    setIdEdit(null)
                    setForm({ kategori_id: '', kode_alat: '', nama_alat: '', stok: 1, kondisi: 'Baik' })
                  }}
                >
                  Batal
                </button>
              )}
            </div>
          </form>
        </div>
      )}

      <div className="card">
        <div className="toolbar">
          <input
            type="search"
            placeholder="Cari nama atau kode alat..."
            value={cari}
            onChange={(e) => {
              setHalaman(1)
              setCari(e.target.value)
            }}
            style={{ maxWidth: 260 }}
          />
          <select
            value={filterKategori}
            onChange={(e) => {
              setHalaman(1)
              setFilterKategori(e.target.value)
            }}
            style={{ maxWidth: 220 }}
          >
            <option value="">Semua Kategori</option>
            {daftarKategori.map((k) => (
              <option key={k.id} value={k.id}>{k.nama}</option>
            ))}
          </select>
        </div>

        <div className="table-wrap">
          {sedangMemuat ? (
            <p>Memuat daftar alat...</p>
          ) : (
            <table>
              <thead>
                <tr>
                  <th>Kode</th>
                  <th>Nama Alat</th>
                  <th>Kategori</th>
                  <th>Stok</th>
                  <th>Kondisi</th>
                  {isAdmin && <th>Aksi</th>}
                </tr>
              </thead>
              <tbody>
                {daftarAlat.length === 0 ? (
                  <tr><td colSpan={isAdmin ? 6 : 5}>Tidak ada data alat</td></tr>
                ) : (
                  daftarAlat.map((item) => (
                    <tr key={item.id}>
                      <td>{item.kode_alat}</td>
                      <td>{item.nama_alat}</td>
                      <td>{item.kategori?.nama || '-'}</td>
                      <td>{item.stok}</td>
                      <td>{item.kondisi}</td>
                      {isAdmin && (
                        <td className="actions">
                          <button className="btn btn-secondary btn-sm" onClick={() => mulaiEdit(item)}>
                            Ubah
                          </button>
                          <button className="btn btn-danger btn-sm" onClick={() => tanganiHapus(item.id)}>
                            Hapus
                          </button>
                        </td>
                      )}
                    </tr>
                  ))
                )}
              </tbody>
            </table>
          )}
        </div>

        {meta && (
          <div className="pagination">
            <button
              className="btn btn-secondary btn-sm"
              disabled={halaman <= 1}
              onClick={() => setHalaman(halaman - 1)}
            >
              Sebelumnya
            </button>
            <span>Halaman {meta.halaman} dari {meta.total_halaman || 1} (Total: {meta.total})</span>
            <button
              className="btn btn-secondary btn-sm"
              disabled={halaman >= meta.total_halaman}
              onClick={() => setHalaman(halaman + 1)}
            >
              Berikutnya
            </button>
          </div>
        )}
      </div>
    </div>
  )
}