import { useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import klien from '../api/klien'

export default function Login() {
  const [email, setEmail] = useState('')
  const [kataSandi, setKataSandi] = useState('')
  const [pesanGalat, setPesanGalat] = useState('')
  const [sedangMemuat, setSedangMemuat] = useState(false)
  const navigasi = useNavigate()

  async function tanganiSubmit(e) {
    e.preventDefault()
    setPesanGalat('')
    setSedangMemuat(true)

    try {
      const res = await klien.post('/auth/login', {
        email,
        kata_sandi: kataSandi,
      })
      sessionStorage.setItem('token', res.data.data.token)
      sessionStorage.setItem('pengguna', JSON.stringify(res.data.data.pengguna))
      navigasi('/alat')
    } catch (err) {
      setPesanGalat(err.response?.data?.pesan || 'Gagal terhubung ke server')
    } finally {
      setSedangMemuat(false)
    }
  }

  return (
    <div className="auth-container">
      <div className="card">
        <h2>Masuk Sistem Lab</h2>
        <p className="subtitle">Peminjaman Alat Laboratorium Teknik Komputer</p>

        {pesanGalat && <div className="alert alert-error">{pesanGalat}</div>}

        <form onSubmit={tanganiSubmit}>
          <div className="form-group">
            <label>Email</label>
            <input
              type="email"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              placeholder="nama@unsoed.ac.id"
              required
            />
          </div>
          <div className="form-group">
            <label>Kata Sandi</label>
            <input
              type="password"
              value={kataSandi}
              onChange={(e) => setKataSandi(e.target.value)}
              placeholder="Minimal 8 karakter"
              required
            />
          </div>
          <button type="submit" className="btn btn-primary w-full" disabled={sedangMemuat}>
            {sedangMemuat ? 'Memproses...' : 'Masuk'}
          </button>
        </form>

        <p className="auth-footer">
          Belum punya akun mahasiswa? <Link to="/register">Daftar di sini</Link>
        </p>
      </div>
    </div>
  )
}