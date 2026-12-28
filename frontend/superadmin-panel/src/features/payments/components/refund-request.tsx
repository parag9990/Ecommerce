import { useState } from "react";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { formatMoney } from "../../../lib/format";
import { requestRefund } from "../api/payments-api";
import { usePaymentPermissions } from "../permissions";
import type { AdminPayment, Refund } from "../types";

export function refundableAmount(payment: AdminPayment, refunds: Refund[]) {
  if (!["captured", "partially_refunded"].includes(payment.status)) return 0;
  const used = refunds.reduce((sum, refund) =>
    ["failed", "rejected"].includes(refund.status) ? sum : sum + refund.amount.amount, 0);
  return Math.max(0, payment.amount.amount - used);
}

// The payment API accepts integer minor units. Avoid floating-point rounding.
export function refundMinorUnits(value: string) {
  if (!/^\d+(\.\d{1,2})?$/.test(value)) return 0;
  const [whole, fraction = ""] = value.split(".");
  const amount = Number(whole + fraction.padEnd(2, "0"));
  return Number.isSafeInteger(amount) ? amount : 0;
}

export function RefundRequest({ payment, refunds }: { payment: AdminPayment; refunds: Refund[] }) {
  const { canReviewRefunds } = usePaymentPermissions();
  const cache = useQueryClient();
  const [value, setValue] = useState("");
  const [reason, setReason] = useState("");
  const [key, setKey] = useState(() => crypto.randomUUID());
  const available = refundableAmount(payment, refunds);
  const amount = refundMinorUnits(value);
  const currency = payment.amount.currency;
  const valid = amount > 0 && amount <= available && reason.trim().length >= 8;
  const mutation = useMutation({
    mutationFn: () => requestRefund(payment.payment_id, { amount, currency }, reason.trim(), key),
    onSuccess: async () => {
      setValue("");
      setReason("");
      setKey(crypto.randomUUID());
      await Promise.all(["admin-refunds", "admin-payments", "admin-payment-detail"].map(name =>
        cache.invalidateQueries({ queryKey: [name] })));
    }
  });
  if (!canReviewRefunds || (!available && !mutation.isSuccess)) return null;
  const changed = () => {
    if (mutation.isError) setKey(crypto.randomUUID());
    mutation.reset();
  };
  return (
    <form className="space-y-3 rounded-lg border border-slate-200 bg-white p-4 text-sm"
      onSubmit={event => {
        event.preventDefault();
        if (valid && !mutation.isPending) mutation.mutate();
      }}>
      <h3 className="font-semibold">Request refund</h3>
      <p>Available to refund {formatMoney({ amount: available, currency })}</p>
      <label className="block">Refund amount ({currency})
        <input className="mt-1 block w-full rounded border p-2" inputMode="decimal"
          value={value} disabled={mutation.isPending}
          onChange={event => { changed(); setValue(event.target.value); }} />
      </label>
      {value && (!amount || amount > available) && <p role="alert">Enter a positive amount within the available balance, using up to two decimal places.</p>}
      <label className="block">Reason for refund (at least 8 characters)
        <textarea className="mt-1 block w-full rounded border p-2" maxLength={250}
          value={reason} disabled={mutation.isPending}
          onChange={event => { changed(); setReason(event.target.value); }} />
      </label>
      <button className="rounded bg-slate-900 px-4 py-2 text-white disabled:opacity-50" type="submit"
        disabled={!valid || mutation.isPending}>Submit refund request</button>
      {mutation.isError && <p role="alert">{mutation.error.message}</p>}
      {mutation.isSuccess && <p role="status">Refund request submitted.</p>}
    </form>
  );
}
