import React, { useEffect, useState } from 'react';
import { api } from '../api/client';
import { useAuth } from '../context/AuthContext';
import type { Payment, Role, User } from '../types/api';

export const AdminPaymentsPage: React.FC = () => {
  const { token, user } = useAuth();
  const [payments, setPayments] = useState<Payment[]>([]);
  const [users, setUsers] = useState<User[]>([]);
  const [error, setError] = useState<string | null>(null);
  const [busyId, setBusyId] = useState<number | null>(null);

  const loadData = async () => {
    if (!token) return;
    setError(null);
    try {
      const [payList, userList] = await Promise.all([
        api.adminListPayments(token),
        api.adminListUsers(token),
      ]);
      setPayments(payList || []);
      setUsers(userList || []);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Gagal memuat data admin');
    }
  };

  useEffect(() => {
    if (token && user?.role === 'admin') {
      void loadData();
    }
  }, [token, user?.role]);

  const handleVerify = async (paymentId: number, approve: boolean) => {
    if (!token) return;
    setBusyId(paymentId);
    setError(null);
    try {
      await api.adminVerifyPayment(paymentId, approve, token);
      await loadData();
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Verifikasi gagal');
    } finally {
      setBusyId(null);
    }
  };

  const handleRoleChange = async (userId: number, role: Role) => {
    if (!token) return;
    setError(null);
    try {
      await api.adminUpdateUserRole(userId, role, token);
      await loadData();
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Gagal mengubah role');
    }
  };

  if (!token || user?.role !== 'admin') {
    return (
      <div className="rounded-xl border border-rose-200 bg-rose-50 p-5 text-sm text-rose-700">
        Halaman ini khusus untuk pengguna dengan role <strong>admin</strong>.
      </div>
    );
  }

  return (
    <div className="space-y-8">
      {error && <p className="rounded-lg bg-rose-50 p-3 text-sm text-rose-700">{error}</p>}

      <section className="rounded-xl border border-slate-200 bg-white p-6 shadow-sm">
        <div className="mb-4 flex items-center justify-between">
          <h2 className="text-lg font-bold">Dashboard Verifikasi Pembayaran</h2>
          <button
            type="button"
            onClick={() => void loadData()}
            className="rounded-lg border border-slate-300 px-3 py-1.5 text-xs font-semibold hover:bg-slate-50"
          >
            Muat Ulang
          </button>
        </div>

        <div className="overflow-x-auto">
          <table className="w-full text-left text-sm">
            <thead className="border-b border-slate-200 text-xs uppercase text-slate-500">
              <tr>
                <th className="py-2 pr-4">Invoice</th>
                <th className="py-2 pr-4">Nominal</th>
                <th className="py-2 pr-4">Bukti</th>
                <th className="py-2 pr-4">Status</th>
                <th className="py-2">Aksi</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-100">
              {payments.map((p) => (
                <tr key={p.id}>
                  <td className="py-3 pr-4 font-mono text-xs font-semibold">{p.invoice_code}</td>
                  <td className="py-3 pr-4">Rp {p.amount.toLocaleString('id-ID')}</td>
                  <td className="py-3 pr-4">
                    {p.proof_url ? (
                      <a
                        href={p.proof_url}
                        target="_blank"
                        rel="noreferrer"
                        className="text-indigo-600 underline"
                      >
                        Lihat Bukti
                      </a>
                    ) : (
                      <span className="text-slate-400">-</span>
                    )}
                  </td>
                  <td className="py-3 pr-4">
                    <span className="rounded-full bg-slate-100 px-2.5 py-0.5 text-xs font-semibold">
                      {p.status}
                    </span>
                  </td>
                  <td className="py-3">
                    {p.status === 'waiting_verification' ? (
                      <div className="flex gap-2">
                        <button
                          type="button"
                          disabled={busyId === p.id}
                          onClick={() => void handleVerify(p.id, true)}
                          className="rounded bg-emerald-600 px-2.5 py-1 text-xs font-semibold text-white hover:bg-emerald-700"
                        >
                          Setujui
                        </button>
                        <button
                          type="button"
                          disabled={busyId === p.id}
                          onClick={() => void handleVerify(p.id, false)}
                          className="rounded bg-rose-600 px-2.5 py-1 text-xs font-semibold text-white hover:bg-rose-700"
                        >
                          Tolak
                        </button>
                      </div>
                    ) : (
                      <span className="text-xs text-slate-400">Selesai</span>
                    )}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </section>

      <section className="rounded-xl border border-slate-200 bg-white p-6 shadow-sm">
        <h2 className="mb-4 text-lg font-bold">Manajemen Pengguna & Role</h2>
        <div className="overflow-x-auto">
          <table className="w-full text-left text-sm">
            <thead className="border-b border-slate-200 text-xs uppercase text-slate-500">
              <tr>
                <th className="py-2 pr-4">Nama</th>
                <th className="py-2 pr-4">Email</th>
                <th className="py-2">Role</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-100">
              {users.map((u) => (
                <tr key={u.id}>
                  <td className="py-2.5 pr-4 font-medium">{u.name}</td>
                  <td className="py-2.5 pr-4 text-slate-600">{u.email}</td>
                  <td className="py-2.5">
                    <select
                      value={u.role}
                      onChange={(e) => void handleRoleChange(u.id, e.target.value as Role)}
                      className="rounded-md border border-slate-300 px-2 py-1 text-xs"
                    >
                      <option value="student">student</option>
                      <option value="instructor">instructor</option>
                      <option value="admin">admin</option>
                    </select>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </section>
    </div>
  );
};
