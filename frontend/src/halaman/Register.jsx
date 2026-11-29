import { useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import klien from '../api/klien'

export default function Register() {
  const [form, setForm] = useState({
    nama: '',
    nim: '',
    email: '',
    kata_sandi: '',
  })
  const [pesanGalat, setPesanGalat] = useState('')
  const [daftarGalat, setDaftarGalat] = useState([])
  const [sedangMemuat, setSedangMemuat] = useState(false)
  const navigasi = useNavigate()

  async function tanganiSubmit(e) {
    e.preventDefault()
    setPesanGalat('')
    setDaftarGalat([])
    setSedangMemuat(true)

    try {
      await klien.post('/auth/register', form)
      navigasi('/login')
    } catch (err) {
      setPesanGalat(err.response?.data?.pesan || 'Registrasi gagal')
      setDaftarGalat(err.response?.data?.galat || [])
    } finally {
      setSedangMemuat(false)
    }
  }

  return (
    <div className="auth-container">
      <div className="card">
        <h2>Registrasi Peminjam</h2>
        <p className="subtitle">Akun baru otomatis terdaftar sebagai Peminjam</p>

        {pesanGalat && (
          <div className="alert alert-error">
            <strong>{pesanGalat}</strong>
            {daftarGalat.length > 0 && (
              <ul>
                {daftarGalat.map((g, idx) => (
                  <li key={idx}>{g.field}: {g.pesan}</li>
                ))}
              </ul>
            )}
          </div>
        )}

        <form onSubmit={tanganiSubmit}>
          <div className="form-group">
            <label>Nama Lengkap</label>
            <input
              type="text"
              value={form.nama}
              onChange={(e) => setForm({ ...form, nama: e.target.value })}
              required
            />
          </div>
          <div className="form-group">
            <label>NIM</label>
            <input
              type="text"
              value={form.nim}
              onChange={(e) => setForm({ ...form, nim: e.target.value })}
              placeholder="Contoh: H1H024001"
              required
            />
          </div>
          <div className="form-group">
            <label>Email</label>
            <input
              type="email"
              value={form.email}
              onChange={(e) => setForm({ ...form, email: e.target.value })}
              required
            />
          </div>
          <div className="form-group">
            <label>Kata Sandi</label>
            <input
              type="password"
              value={form.kata_sandi}
              onChange={(e) => setForm({ ...form, kata_sandi: e.target.value })}
              placeholder="Minimal 8 karakter"
              required
            />
          </div>
          <button type="submit" className="btn btn-primary w-full" disabled={sedangMemuat}>
            {sedangMemuat ? 'Mendaftarkan...' : 'Daftar'}
          </button>
        </form>

        <p className="auth-footer">
          Sudah punya akun? <Link to="/login">Masuk</Link>
        </p>
      </div>
    </div>
  )
}