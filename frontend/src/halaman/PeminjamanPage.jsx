import { useEffect, useState } from 'react'
import klien from '../api/klien'

export default function PeminjamanPage() {
  const pengguna = JSON.parse(sessionStorage.getItem('pengguna') || '{}')
  const isAdmin = pengguna.peran === 'admin'

  const [daftarPinjam, setDaftarPinjam] = useState([])
  const [daftarAlat, setDaftarAlat] = useState([])
  const [form, setForm] = useState({
    alat_id: '',
    jumlah: 1,
    tanggal_pinjam: '',
    tanggal_kembali: '',
    keperluan: '',
  })
  const [sedangMemuat, setSedangMemuat] = useState(false)
  const [pesanSukses, setPesanSukses] = useState('')
  const [pesanGalat, setPesanGalat] = useState('')

  async function muatData() {
    setSedangMemuat(true)
    try {
      const [resPinjam, resAlat] = await Promise.all([
        klien.get('/peminjaman'),
        klien.get('/alat', { params: { per_halaman: 100 } }),
      ])
      setDaftarPinjam(resPinjam.data.data || [])
      setDaftarAlat(resAlat.data.data || [])
    } catch (err) {
      setPesanGalat(err.response?.data?.pesan || 'Gagal memuat data peminjaman')
    } finally {
      setSedangMemuat(false)
    }
  }

  useEffect(() => {
    muatData()
  }, [])

  async function tanganiAjukan(e) {
    e.preventDefault()
    setPesanSukses('')
    setPesanGalat('')
    try {
      const res = await klien.post('/peminjaman', {
        ...form,
        alat_id: Number(form.alat_id),
        jumlah: Number(form.jumlah),
      })
      setPesanSukses(res.data.pesan)
      setForm({ alat_id: '', jumlah: 1, tanggal_pinjam: '', tanggal_kembali: '', keperluan: '' })
      muatData()
    } catch (err) {
      const detail = err.response?.data?.galat?.map((g) => `${g.field}: ${g.pesan}`).join(', ')
      setPesanGalat(detail || err.response?.data?.pesan || 'Gagal mengajukan peminjaman')
    }
  }

  async function tandaiDikembalikan(id) {
    setPesanSukses('')
    setPesanGalat('')
    try {
      const res = await klien.put(`/peminjaman/${id}`, { status: 'dikembalikan' })
      setPesanSukses(res.data.pesan)
      muatData()
    } catch (err) {
      setPesanGalat(err.response?.data?.pesan || 'Gagal memperbarui status')
    }
  }

  async function tanganiHapus(id) {
    if (!window.confirm('Hapus riwayat peminjaman ini?')) return
    setPesanSukses('')
    setPesanGalat('')
    try {
      const res = await klien.delete(`/peminjaman/${id}`)
      setPesanSukses(res.data.pesan)
      muatData()
    } catch (err) {
      setPesanGalat(err.response?.data?.pesan || 'Gagal menghapus data')
    }
  }

  return (
    <div>
      <h2>Transaksi Peminjaman Alat</h2>
      {pesanSukses && <div className="alert alert-success">{pesanSukses}</div>}
      {pesanGalat && <div className="alert alert-error">{pesanGalat}</div>}

      <div className="card">
        <h3>Form Peminjaman Alat</h3>
        <form onSubmit={tanganiAjukan}>
          <div className="form-grid">
            <div className="form-group">
              <label>Pilih Alat</label>
              <select
                value={form.alat_id}
                onChange={(e) => setForm({ ...form, alat_id: e.target.value })}
                required
              >
                <option value="">-- Pilih Alat --</option>
                {daftarAlat.map((a) => (
                  <option key={a.id} value={a.id} disabled={a.stok < 1}>
                    {a.nama_alat} (Stok: {a.stok})
                  </option>
                ))}
              </select>
            </div>
            <div className="form-group">
              <label>Jumlah</label>
              <input
                type="number"
                min="1"
                value={form.jumlah}
                onChange={(e) => setForm({ ...form, jumlah: e.target.value })}
                required
              />
            </div>
            <div className="form-group">
              <label>Tanggal Pinjam</label>
              <input
                type="date"
                value={form.tanggal_pinjam}
                onChange={(e) => setForm({ ...form, tanggal_pinjam: e.target.value })}
                required
              />
            </div>
            <div className="form-group">
              <label>Tanggal Kembali</label>
              <input
                type="date"
                value={form.tanggal_kembali}
                onChange={(e) => setForm({ ...form, tanggal_kembali: e.target.value })}
                required
              />
            </div>
          </div>
          <div className="form-group">
            <label>Keperluan Praktikum / Proyek</label>
            <input
              type="text"
              value={form.keperluan}
              onChange={(e) => setForm({ ...form, keperluan: e.target.value })}
              placeholder="Contoh: Praktikum Sistem Tertanam Modul 3"
              required
            />
          </div>
          <button type="submit" className="btn btn-primary">Ajukan Peminjaman</button>
        </form>
      </div>

      <div className="card table-wrap">
        <h3>Riwayat Peminjaman</h3>
        {sedangMemuat ? (
          <p>Memuat data peminjaman...</p>
        ) : (
          <table>
            <thead>
              <tr>
                <th>Peminjam</th>
                <th>Alat</th>
                <th>Jumlah</th>
                <th>Tgl Pinjam - Kembali</th>
                <th>Keperluan</th>
                <th>Status</th>
                {isAdmin && <th>Aksi Admin</th>}
              </tr>
            </thead>
            <tbody>
              {daftarPinjam.length === 0 ? (
                <tr><td colSpan={isAdmin ? 7 : 6}>Belum ada data peminjaman</td></tr>
              ) : (
                daftarPinjam.map((p) => (
                  <tr key={p.id}>
                    <td>{p.user?.nama} ({p.user?.nim})</td>
                    <td>{p.alat?.nama_alat}</td>
                    <td>{p.jumlah}</td>
                    <td>{p.tanggal_pinjam} s/d {p.tanggal_kembali}</td>
                    <td>{p.keperluan}</td>
                    <td><strong>{p.status}</strong></td>
                    {isAdmin && (
                      <td className="actions">
                        {p.status === 'dipinjam' && (
                          <button
                            className="btn btn-success btn-sm"
                            onClick={() => tandaiDikembalikan(p.id)}
                          >
                            Kembalikan
                          </button>
                        )}
                        <button
                          className="btn btn-danger btn-sm"
                          onClick={() => tanganiHapus(p.id)}
                        >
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
    </div>
  )
}