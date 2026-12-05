import { useState } from 'react';
import { ApiError, apiClient } from '../api/client';
import type { SalesOrder } from '../types/api';
import { formatIDR } from '../utils/format';

interface OrderDetailProps {
  order: SalesOrder | null;
  loading: boolean;
  lookupError: string | null;
  onOrderUpdated: (updated: SalesOrder) => void;
}

export function OrderDetail({ order, loading, lookupError, onOrderUpdated }: OrderDetailProps) {
  const [confirmOpen, setConfirmOpen] = useState(false);
  const [cancelling, setCancelling] = useState(false);
  const [cancelError, setCancelError] = useState<string | null>(null);

  async function handleConfirmCancel() {
    if (!order) {
      return;
    }
    setCancelling(true);
    setCancelError(null);
    try {
      const updated = await apiClient.cancelOrder(order.id);
      setConfirmOpen(false);
      onOrderUpdated(updated);
    } catch (err) {
      setConfirmOpen(false);
      if (err instanceof ApiError) {
        setCancelError(err.message);
      } else {
        setCancelError('Failed to cancel order.');
      }
    } finally {
      setCancelling(false);
    }
  }

  if (loading) {
    return (
      <div className="state-box" role="status">
        <span>Loading order details...</span>
      </div>
    );
  }

  if (lookupError) {
    return (
      <div className="alert-banner alert-error" role="alert">
        <span>{lookupError}</span>
      </div>
    );
  }

  if (!order) {
    return (
      <div className="state-box">
        <span>Create a new order or enter an order ID above to view its details.</span>
      </div>
    );
  }

  return (
    <>
      {cancelError && (
        <div className="alert-banner alert-error" role="alert">
          <span>{cancelError}</span>
        </div>
      )}

      <div className="order-meta-grid">
        <div>
          <span className="order-meta-label">Order ID</span>
          <strong>#{order.id}</strong>
        </div>
        <div>
          <span className="order-meta-label">Status</span>
          <span className={`badge ${order.status === 'CREATED' ? 'badge-active' : 'badge-inactive'}`}>
            {order.status}
          </span>
        </div>
        <div>
          <span className="order-meta-label">Customer</span>
          <strong>{order.customer}</strong>
        </div>
        <div>
          <span className="order-meta-label">Created At</span>
          <span>{new Date(order.created_at).toLocaleString()}</span>
        </div>
      </div>

      <div className="table-wrap">
        <table className="data-table">
          <thead>
            <tr>
              <th>SKU</th>
              <th className="num-col">Qty</th>
              <th className="num-col">Unit Price</th>
              <th className="num-col">Subtotal</th>
            </tr>
          </thead>
          <tbody>
            {order.items.map((item) => (
              <tr key={item.id}>
                <td>
                  <span className="sku-code">{item.sku}</span>
                </td>
                <td className="num-col">{item.qty}</td>
                <td className="num-col">{formatIDR(item.unit_price)}</td>
                <td className="num-col">{formatIDR(item.qty * item.unit_price)}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      <div className="order-total-bar">
        <span>Server Total</span>
        <span>{formatIDR(order.total)}</span>
      </div>

      {order.status === 'CREATED' && (
        <div style={{ display: 'flex', justifyContent: 'flex-end' }}>
          <button
            type="button"
            className="btn btn-danger"
            onClick={() => {
              setCancelError(null);
              setConfirmOpen(true);
            }}
          >
            Cancel Order
          </button>
        </div>
      )}

      {confirmOpen && (
        <div className="modal-backdrop" role="dialog" aria-modal="true" aria-labelledby="cancel-order-title">
          <div className="modal-card">
            <div className="modal-header">
              <h2 id="cancel-order-title" className="modal-title">
                Cancel Order #{order.id}
              </h2>
            </div>
            <div className="modal-body">
              <p style={{ margin: 0 }}>
                Cancel this order for <strong>{order.customer}</strong>? Stock for all items in this
                order will be restored to inventory.
              </p>
            </div>
            <div className="modal-footer">
              <button
                type="button"
                className="btn btn-secondary"
                onClick={() => setConfirmOpen(false)}
                disabled={cancelling}
              >
                Keep Order
              </button>
              <button
                type="button"
                className="btn btn-danger"
                onClick={() => void handleConfirmCancel()}
                disabled={cancelling}
              >
                {cancelling ? 'Cancelling...' : 'Confirm Cancel'}
              </button>
            </div>
          </div>
        </div>
      )}
    </>
  );
}
