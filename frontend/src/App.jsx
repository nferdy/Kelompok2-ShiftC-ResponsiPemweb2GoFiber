import { BrowserRouter, Routes, Route, Navigate } from 'react-router-dom'
import Login from './halaman/Login'
import Register from './halaman/Register'
import KategoriPage from './halaman/KategoriPage'
import AlatPage from './halaman/AlatPage'
import PeminjamanPage from './halaman/PeminjamanPage'
import RuteTerlindungi from './komponen/RuteTerlindungi'
import Navbar from './komponen/Navbar'

function LayoutUtama({ children }) {
  return (
    <RuteTerlindungi>
      <Navbar />
      <main className="container">{children}</main>
    </RuteTerlindungi>
  )
}

export default function App() {
  return (
    <BrowserRouter>
      <Routes>
        <Route path="/" element={<Navigate to="/alat" replace />} />
        <Route path="/login" element={<Login />} />
        <Route path="/register" element={<Register />} />
        <Route
          path="/kategori"
          element={
            <LayoutUtama>
              <KategoriPage />
            </LayoutUtama>
          }
        />
        <Route
          path="/alat"
          element={
            <LayoutUtama>
              <AlatPage />
            </LayoutUtama>
          }
        />
        <Route
          path="/peminjaman"
          element={
            <LayoutUtama>
              <PeminjamanPage />
            </LayoutUtama>
          }
        />
      </Routes>
    </BrowserRouter>
  )
}