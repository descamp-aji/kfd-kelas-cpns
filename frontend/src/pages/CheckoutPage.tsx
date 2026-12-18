import React, { useState } from 'react';
import { api } from '../api/client';
import { useAuth } from '../context/AuthContext';
import type { CheckoutResponse, Course, Payment } from '../types/api';

interface CheckoutPageProps {
  selectedCourse: Course | null;
}

export const CheckoutPage: React.FC<CheckoutPageProps> = ({ selectedCourse }) => {
  const { token } = useAuth();
  const [checkoutRes, setCheckoutRes] = useState<CheckoutResponse | null>(null);
  const [invoiceInput, setInvoiceInput] = useState('');
  const [proofUrl, setProofUrl] = useState('');
  const [confirmedPayment, setConfirmedPayment] = useState<Payment | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  const handleCheckout = async () => {
    if (!token || !selectedCourse) return;
    setError(null);
    setBusy(true);
    try {
      const res = await api.checkoutCourse(selectedCourse.id, token);
      setCheckoutRes(res);
      if (res.payment?.invoice_code) {
        setInvoiceInput(res.payment.invoice_code);
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Checkout gagal');
    } finally {
      setBusy(false);
    }
  };

  const handleConfirm = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!token) return;
    setError(null);
    setBusy(true);
    try {
      const payment = await api.confirmPayment(invoiceInput.trim(), proofUrl.trim(), token);
      setConfirmedPayment(payment);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Konfirmasi gagal');
    } finally {
      setBusy(false);
    }
  };

  if (!token) {
    return (
      <div className="rounded-xl border border-amber-200 bg-amber-50 p-5 text-sm text-amber-800">
        Silakan masuk terlebih dahulu pada halaman Katalog untuk melakukan checkout dan konfirmasi pembayaran.
      </div>
    );
  }

  return (
    <div className="grid gap-6 md:grid-cols-2">
      <section className="rounded-xl border border-slate-200 bg-white p-6 shadow-sm">
        <h2 className="text-lg font-bold">Checkout Kelas</h2>
        {selectedCourse ? (
          <div className="mt-4 space-y-3">
            <p className="font-semibold text-slate-900">{selectedCourse.title}</p>
            <p className="text-sm text-slate-600">{selectedCourse.description}</p>
            <p className="text-lg font-bold text-indigo-700">
              {selectedCourse.price === 0
                ? 'Gratis (Aktivasi Instan)'
                : `Rp ${selectedCourse.price.toLocaleString('id-ID')}`}
            </p>
            <button
              type="button"
              disabled={busy}
              onClick={handleCheckout}
              className="rounded-lg bg-indigo-600 px-4 py-2 text-sm font-semibold text-white hover:bg-indigo-700 disabled:opacity-60"
            >
              {busy ? 'Memproses...' : 'Buat Pendaftaran / Invoice'}
            </button>
          </div>
        ) : (
          <p className="mt-3 text-sm text-slate-500">
            Pilih kelas dari Katalog terlebih dahulu untuk memulai checkout.
          </p>
        )}

        {checkoutRes && (
          <div className="mt-5 rounded-lg bg-slate-50 p-4 text-sm">
            <p className="font-semibold">
              Status Enrollment:{' '}
              <span className="uppercase text-indigo-700">{checkoutRes.enrollment.status}</span>
            </p>
            {checkoutRes.payment && (
              <>
                <p className="mt-1">
                  Kode Invoice: <code className="font-mono font-bold">{checkoutRes.payment.invoice_code}</code>
                </p>
                <p className="mt-1 text-slate-600">{checkoutRes.instructions}</p>
              </>
            )}
          </div>
        )}
      </section>

      <section className="rounded-xl border border-slate-200 bg-white p-6 shadow-sm">
        <h2 className="text-lg font-bold">Konfirmasi Transfer Manual</h2>
        <p className="mt-1 text-sm text-slate-500">
          Masukkan kode invoice Anda dan tautan bukti transfer agar admin dapat memverifikasi pembayaran.
        </p>

        <form onSubmit={handleConfirm} className="mt-4 space-y-3">
          <div>
            <label className="block text-xs font-semibold text-slate-600">Kode Invoice</label>
            <input
              type="text"
              required
              placeholder="INV-20261216-XXXX"
              value={invoiceInput}
              onChange={(e) => setInvoiceInput(e.target.value)}
              className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
            />
          </div>
          <div>
            <label className="block text-xs font-semibold text-slate-600">URL Bukti Transfer</label>
            <input
              type="url"
              required
              placeholder="https://storage.example.com/bukti-transfer.jpg"
              value={proofUrl}
              onChange={(e) => setProofUrl(e.target.value)}
              className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
            />
          </div>
          {error && <p className="text-xs text-rose-600">{error}</p>}
          <button
            type="submit"
            disabled={busy}
            className="rounded-lg bg-emerald-600 px-4 py-2 text-sm font-semibold text-white hover:bg-emerald-700 disabled:opacity-60"
          >
            Kirim Bukti Pembayaran
          </button>
        </form>

        {confirmedPayment && (
          <div className="mt-4 rounded-lg bg-emerald-50 p-4 text-sm text-emerald-800">
            Konfirmasi diterima untuk <strong>{confirmedPayment.invoice_code}</strong>. Status saat ini:{' '}
            <strong>{confirmedPayment.status}</strong>.
          </div>
        )}
      </section>
    </div>
  );
};
