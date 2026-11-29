import { Link, useNavigate, useLocation } from 'react-router-dom'
import klien from '../api/klien'

export default function Navbar() {
  const navigasi = useNavigate()
  const lokasi = useLocation()
  const pengguna = JSON.parse(sessionStorage.getItem('pengguna') || 'null')

  async function tanganiLogout() {
    try {
      await klien.post('/auth/logout')
    } catch (_) {
      // Tetap hapus token lokal meskipun request gagal
    } finally {
      sessionStorage.removeItem('token')
      sessionStorage.removeItem('pengguna')
      navigasi('/login')
    }
  }

  return (
    <nav className="navbar">
      <div className="navbar-inner">
        <div className="nav-brand">LabKom UNSOED</div>
        <div className="nav-links">
          <Link className={lokasi.pathname === '/alat' ? 'active' : ''} to="/alat">
            Daftar Alat
          </Link>
          <Link className={lokasi.pathname === '/peminjaman' ? 'active' : ''} to="/peminjaman">
            Peminjaman
          </Link>
          <Link className={lokasi.pathname === '/kategori' ? 'active' : ''} to="/kategori">
            Kategori
          </Link>
        </div>
        <div className="nav-user">
          {pengguna && (
            <span className="badge-role">
              {pengguna.nama} ({pengguna.peran})
            </span>
          )}
          <button onClick={tanganiLogout} className="btn btn-danger btn-sm">
            Keluar
          </button>
        </div>
      </div>
    </nav>
  )
}