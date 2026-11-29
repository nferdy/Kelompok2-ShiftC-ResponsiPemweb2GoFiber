import { useEffect, useState } from 'react'
import klien from '../api/klien'

export default function KategoriPage() {
  const pengguna = JSON.parse(sessionStorage.getItem('pengguna') || '{}')
  const isAdmin = pengguna.peran === 'admin'

  const [daftar, setDaftar] = useState([])
  const [nama, setNama] = useState('')
  const [deskripsi, setDeskripsi] = useState('')
  const [idEdit, setIdEdit] = useState(null)
  const [sedangMemuat, setSedangMemuat] = useState(false)
  const [pesanSukses, setPesanSukses] = useState('')
  const [pesanGalat, setPesanGalat] = useState('')

  async function muatKategori() {
    setSedangMemuat(true)
    try {
      const res = await klien.get('/kategori')
      setDaftar(res.data.data || [])
    } catch (err) {
      setPesanGalat(err.response?.data?.pesan || 'Gagal memuat kategori')
    } finally {
      setSedangMemuat(false)
    }
  }

  useEffect(() => {
    muatKategori()
  }, [])

  async function tanganiSimpan(e) {
    e.preventDefault()
    setPesanSukses('')
    setPesanGalat('')
    try {
      if (idEdit) {
        const res = await klien.put(`/kategori/${idEdit}`, { nama, deskripsi })
        setPesanSukses(res.data.pesan)
      } else {
        const res = await klien.post('/kategori', { nama, deskripsi })
        setPesanSukses(res.data.pesan)
      }
      setNama('')
      setDeskripsi('')
      setIdEdit(null)
      muatKategori()
    } catch (err) {
      const detail = err.response?.data?.galat?.map((g) => `${g.field}: ${g.pesan}`).join(', ')
      setPesanGalat(detail || err.response?.data?.pesan || 'Gagal menyimpan kategori')
    }
  }

  function mulaiEdit(item) {
    setIdEdit(item.id)
    setNama(item.nama)
    setDeskripsi(item.deskripsi)
  }

  async function tanganiHapus(id) {
    if (!window.confirm('Yakin ingin menghapus kategori ini?')) return
    setPesanSukses('')
    setPesanGalat('')
    try {
      const res = await klien.delete(`/kategori/${id}`)
      setPesanSukses(res.data.pesan)
      muatKategori()
    } catch (err) {
      setPesanGalat(err.response?.data?.pesan || 'Gagal menghapus kategori')
    }
  }

  return (
    <div>
      <h2>Kategori Alat Laboratorium</h2>
      {pesanSukses && <div className="alert alert-success">{pesanSukses}</div>}
      {pesanGalat && <div className="alert alert-error">{pesanGalat}</div>}

      {isAdmin && (
        <div className="card">
          <h3>{idEdit ? 'Ubah Kategori' : 'Tambah Kategori Baru'}</h3>
          <form onSubmit={tanganiSimpan}>
            <div className="form-grid">
              <div className="form-group">
                <label>Nama Kategori</label>
                <input
                  type="text"
                  value={nama}
                  onChange={(e) => setNama(e.target.value)}
                  required
                />
              </div>
              <div className="form-group">
                <label>Deskripsi</label>
                <input
                  type="text"
                  value={deskripsi}
                  onChange={(e) => setDeskripsi(e.target.value)}
                />
              </div>
            </div>
            <div className="actions">
              <button type="submit" className="btn btn-primary">
                {idEdit ? 'Perbarui' : 'Simpan'}
              </button>
              {idEdit && (
                <button
                  type="button"
                  className="btn btn-secondary"
                  onClick={() => {
                    setIdEdit(null)
                    setNama('')
                    setDeskripsi('')
                  }}
                >
                  Batal
                </button>
              )}
            </div>
          </form>
        </div>
      )}

      <div className="card table-wrap">
        {sedangMemuat ? (
          <p>Memuat data kategori...</p>
        ) : (
          <table>
            <thead>
              <tr>
                <th>ID</th>
                <th>Nama Kategori</th>
                <th>Deskripsi</th>
                {isAdmin && <th>Aksi</th>}
              </tr>
            </thead>
            <tbody>
              {daftar.map((item) => (
                <tr key={item.id}>
                  <td>{item.id}</td>
                  <td>{item.nama}</td>
                  <td>{item.deskripsi || '-'}</td>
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
              ))}
            </tbody>
          </table>
        )}
      </div>
    </div>
  )
}