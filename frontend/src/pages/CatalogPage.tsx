import React, { useEffect, useState } from 'react';
import { api } from '../api/client';
import { useAuth } from '../context/AuthContext';
import type { Course } from '../types/api';

interface CatalogPageProps {
  onSelectCourse: (course: Course, target: 'checkout' | 'learning' | 'live' | 'exam') => void;
}

export const CatalogPage: React.FC<CatalogPageProps> = ({ onSelectCourse }) => {
  const { user, setSession } = useAuth();
  const [courses, setCourses] = useState<Course[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const [authMode, setAuthMode] = useState<'login' | 'register'>('login');
  const [name, setName] = useState('');
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [authError, setAuthError] = useState<string | null>(null);
  const [authBusy, setAuthBusy] = useState(false);

  useEffect(() => {
    api
      .listCourses()
      .then((data) => setCourses(data || []))
      .catch((err: Error) => setError(err.message))
      .finally(() => setLoading(false));
  }, []);

  const handleAuthSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setAuthError(null);
    setAuthBusy(true);
    try {
      const res =
        authMode === 'login'
          ? await api.login({ email, password })
          : await api.register({ name, email, password });
      setSession(res);
      setPassword('');
    } catch (err) {
      setAuthError(err instanceof Error ? err.message : 'Autentikasi gagal');
    } finally {
      setAuthBusy(false);
    }
  };

  return (
    <div className="space-y-8">
      <section className="rounded-2xl bg-gradient-to-r from-indigo-700 to-blue-600 p-6 text-white shadow-sm md:p-8">
        <div className="grid gap-6 md:grid-cols-3 md:items-center">
          <div className="md:col-span-2">
            <h1 className="text-2xl font-bold md:text-3xl">
              Persiapan Masuk CPNS Terstruktur: Modul Asinkron, Kelas Live & Simulasi CAT
            </h1>
            <p className="mt-2 text-sm text-indigo-100 md:text-base">
              Pelajari materi TWK, TIU, dan TKP kapan saja, ikuti bedah soal live bersama mentor, dan
              latih kecepatan dengan simulasi tryout berwaktu.
            </p>
          </div>

          {!user && (
            <form
              onSubmit={handleAuthSubmit}
              className="rounded-xl bg-white p-4 text-slate-900 shadow"
            >
              <div className="mb-3 flex gap-2 text-sm font-semibold">
                <button
                  type="button"
                  onClick={() => setAuthMode('login')}
                  className={`flex-1 rounded-md py-1.5 ${
                    authMode === 'login' ? 'bg-indigo-600 text-white' : 'bg-slate-100 text-slate-600'
                  }`}
                >
                  Masuk
                </button>
                <button
                  type="button"
                  onClick={() => setAuthMode('register')}
                  className={`flex-1 rounded-md py-1.5 ${
                    authMode === 'register'
                      ? 'bg-indigo-600 text-white'
                      : 'bg-slate-100 text-slate-600'
                  }`}
                >
                  Daftar
                </button>
              </div>

              {authMode === 'register' && (
                <input
                  type="text"
                  required
                  placeholder="Nama lengkap"
                  value={name}
                  onChange={(e) => setName(e.target.value)}
                  className="mb-2 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                />
              )}
              <input
                type="email"
                required
                placeholder="Email"
                value={email}
                onChange={(e) => setEmail(e.target.value)}
                className="mb-2 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
              />
              <input
                type="password"
                required
                minLength={8}
                placeholder="Password (min. 8 karakter)"
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                className="mb-2 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
              />
              {authError && <p className="mb-2 text-xs text-rose-600">{authError}</p>}
              <button
                type="submit"
                disabled={authBusy}
                className="w-full rounded-lg bg-indigo-600 py-2 text-sm font-semibold text-white hover:bg-indigo-700 disabled:opacity-60"
              >
                {authBusy ? 'Memproses...' : authMode === 'login' ? 'Masuk' : 'Buat Akun Peserta'}
              </button>
            </form>
          )}
        </div>
      </section>

      <section>
        <div className="mb-4 flex items-center justify-between">
          <h2 className="text-xl font-bold text-slate-900">Katalog Kelas CPNS</h2>
          <span className="text-sm text-slate-500">{courses.length} kelas tersedia</span>
        </div>

        {loading && <p className="text-sm text-slate-500">Memuat katalog kelas...</p>}
        {error && <p className="rounded-lg bg-rose-50 p-3 text-sm text-rose-700">{error}</p>}

        {!loading && !error && courses.length === 0 && (
          <div className="rounded-xl border border-dashed border-slate-300 bg-white p-8 text-center text-sm text-slate-500">
            Belum ada kelas dipublikasikan. Masuk sebagai instructor/admin untuk membuat kelas pertama.
          </div>
        )}

        <div className="grid gap-5 md:grid-cols-2 lg:grid-cols-3">
          {courses.map((course) => (
            <article
              key={course.id}
              className="flex flex-col justify-between rounded-xl border border-slate-200 bg-white p-5 shadow-sm"
            >
              <div>
                <div className="flex items-center justify-between">
                  <span className="rounded-full bg-emerald-50 px-2.5 py-0.5 text-xs font-semibold text-emerald-700">
                    {course.price === 0
                      ? 'GRATIS'
                      : `Rp ${course.price.toLocaleString('id-ID')}`}
                  </span>
                  <span className="text-xs text-slate-400">#{course.slug}</span>
                </div>
                <h3 className="mt-3 text-lg font-bold text-slate-900">{course.title}</h3>
                <p className="mt-2 line-clamp-3 text-sm text-slate-600">{course.description}</p>
              </div>

              <div className="mt-5 grid grid-cols-2 gap-2">
                <button
                  type="button"
                  onClick={() => onSelectCourse(course, 'checkout')}
                  className="rounded-lg bg-indigo-600 px-3 py-2 text-xs font-semibold text-white hover:bg-indigo-700"
                >
                  Daftar / Checkout
                </button>
                <button
                  type="button"
                  onClick={() => onSelectCourse(course, 'learning')}
                  className="rounded-lg border border-slate-300 px-3 py-2 text-xs font-semibold text-slate-700 hover:bg-slate-50"
                >
                  Ruang Belajar
                </button>
                <button
                  type="button"
                  onClick={() => onSelectCourse(course, 'live')}
                  className="rounded-lg border border-slate-300 px-3 py-2 text-xs font-semibold text-slate-700 hover:bg-slate-50"
                >
                  Jadwal Live
                </button>
                <button
                  type="button"
                  onClick={() => onSelectCourse(course, 'exam')}
                  className="rounded-lg border border-indigo-200 bg-indigo-50 px-3 py-2 text-xs font-semibold text-indigo-700 hover:bg-indigo-100"
                >
                  Simulasi CAT
                </button>
              </div>
            </article>
          ))}
        </div>
      </section>
    </div>
  );
};
