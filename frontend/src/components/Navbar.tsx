import React from 'react';
import { useAuth } from '../context/AuthContext';

export type ActiveView = 'catalog' | 'checkout' | 'learning' | 'live' | 'exam' | 'admin';

interface NavbarProps {
  activeView: ActiveView;
  onNavigate: (view: ActiveView) => void;
}

export const Navbar: React.FC<NavbarProps> = ({ activeView, onNavigate }) => {
  const { user, logout } = useAuth();

  const navItems: { id: ActiveView; label: string; adminOnly?: boolean }[] = [
    { id: 'catalog', label: 'Katalog Kelas' },
    { id: 'checkout', label: 'Checkout & Bayar' },
    { id: 'learning', label: 'Ruang Belajar' },
    { id: 'live', label: 'Jadwal Live' },
    { id: 'exam', label: 'Simulasi CPNS' },
    { id: 'admin', label: 'Admin Verifikasi', adminOnly: true },
  ];

  return (
    <header className="sticky top-0 z-20 border-b border-slate-200 bg-white/95 backdrop-blur">
      <div className="mx-auto flex max-w-6xl flex-wrap items-center justify-between gap-3 px-4 py-3">
        <button
          type="button"
          onClick={() => onNavigate('catalog')}
          className="text-left text-lg font-bold tracking-tight text-indigo-700"
        >
          Kelas CPNS Nusantara
        </button>

        <nav className="flex flex-wrap items-center gap-1">
          {navItems
            .filter((item) => !item.adminOnly || user?.role === 'admin')
            .map((item) => (
              <button
                key={item.id}
                type="button"
                onClick={() => onNavigate(item.id)}
                className={`rounded-lg px-3 py-1.5 text-sm font-medium transition ${
                  activeView === item.id
                    ? 'bg-indigo-600 text-white'
                    : 'text-slate-600 hover:bg-slate-100 hover:text-slate-900'
                }`}
              >
                {item.label}
              </button>
            ))}
        </nav>

        <div className="flex items-center gap-3 text-sm">
          {user ? (
            <>
              <span className="rounded-full bg-indigo-50 px-3 py-1 font-medium text-indigo-700">
                {user.name} ({user.role})
              </span>
              <button
                type="button"
                onClick={logout}
                className="rounded-lg border border-slate-300 px-3 py-1.5 text-slate-700 hover:bg-slate-100"
              >
                Keluar
              </button>
            </>
          ) : (
            <span className="text-slate-500">Mode Tamu</span>
          )}
        </div>
      </div>
    </header>
  );
};
