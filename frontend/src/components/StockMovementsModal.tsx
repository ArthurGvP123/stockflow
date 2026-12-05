import { useCallback, useEffect, useState } from 'react';
import { ApiError, apiClient } from '../api/client';
import type { Product, StockMovement } from '../types/api';
import { formatRelativeTime } from '../utils/format';

interface StockMovementsModalProps {
  product: Product;
  onClose: () => void;
}

export function StockMovementsModal({ product, onClose }: StockMovementsModalProps) {
  const [movements, setMovements] = useState<StockMovement[]>([]);
  const [loading, setLoading] = useState(true);
  const [errorMessage, setErrorMessage] = useState<string | null>(null);

  const loadMovements = useCallback(async () => {
    setLoading(true);
    setErrorMessage(null);
    try {
      const res = await apiClient.listMovements(product.id);
      setMovements(res.data);
    } catch (err) {
      if (err instanceof ApiError) {
        setErrorMessage(err.message);
      } else {
        setErrorMessage('Failed to load stock movement history.');
      }
    } finally {
      setLoading(false);
    }
  }, [product.id]);

  useEffect(() => {
    void loadMovements();
  }, [loadMovements]);

  return (
    <div className="modal-backdrop" role="dialog" aria-modal="true" aria-labelledby="history-modal-title">
      <div className="modal-card" style={{ maxWidth: '640px' }}>
        <div className="modal-header">
          <h2 id="history-modal-title" className="modal-title">
            Stock History: {product.sku}
          </h2>
          <button type="button" className="btn btn-secondary btn-sm" onClick={onClose}>
            Close
          </button>
        </div>

        <div className="modal-body" style={{ maxHeight: '65vh', overflowY: 'auto' }}>
          <div style={{ fontSize: '0.88rem', color: 'var(--text-secondary)' }}>
            <strong>{product.name}</strong> (Current stock: <strong>{product.stock}</strong>)
          </div>

          {loading ? (
            <div className="state-box" role="status">
              <span>Loading movement history...</span>
            </div>
          ) : errorMessage ? (
            <div className="state-box" role="alert">
              <span>{errorMessage}</span>
              <button type="button" className="btn btn-secondary btn-sm" onClick={() => void loadMovements()}>
                Retry
              </button>
            </div>
          ) : movements.length === 0 ? (
            <div className="state-box">
              <span>No stock movements recorded for this product yet.</span>
            </div>
          ) : (
            <div className="table-wrap">
              <table className="data-table">
                <thead>
                  <tr>
                    <th>Type</th>
                    <th className="center-num-col" style={{ textAlign: 'center' }}>Qty</th>
                    <th>Note</th>
                    <th>Time</th>
                  </tr>
                </thead>
                <tbody>
                  {movements.map((m) => (
                    <tr key={m.id}>
                      <td>
                        <span
                          className={`badge ${m.type === 'in' ? 'badge-active' : 'badge-inactive'}`}
                        >
                          {m.type === 'in' ? 'IN (+)' : 'OUT (-)'}
                        </span>
                      </td>
                      <td className="center-num-col">{m.qty}</td>
                      <td>{m.note ?? '-'}</td>
                      <td title={new Date(m.created_at).toLocaleString()}>
                        {formatRelativeTime(m.created_at)}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </div>

        <div className="modal-footer">
          <button type="button" className="btn btn-secondary" onClick={onClose}>
            Close
          </button>
        </div>
      </div>
    </div>
  );
}
