import { useState, type FormEvent } from 'react';
import { ApiError, apiClient } from '../api/client';
import type { Product, StockMovementType } from '../types/api';

interface AdjustStockModalProps {
  product: Product;
  onClose: () => void;
  onAdjusted: () => void;
}

export function AdjustStockModal({ product, onClose, onAdjusted }: AdjustStockModalProps) {
  const [moveType, setMoveType] = useState<StockMovementType>('in');
  const [qtyInput, setQtyInput] = useState('1');
  const [note, setNote] = useState('');
  const [errorMessage, setErrorMessage] = useState<string | null>(null);
  const [saving, setSaving] = useState(false);

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setErrorMessage(null);

    const parsedQty = Number(qtyInput);
    if (!Number.isInteger(parsedQty) || parsedQty <= 0) {
      setErrorMessage('Quantity must be a positive integer (> 0).');
      return;
    }

    setSaving(true);
    try {
      await apiClient.adjustStock(product.id, {
        type: moveType,
        qty: parsedQty,
        note: note.trim() || undefined,
      });
      onAdjusted();
    } catch (err) {
      if (err instanceof ApiError) {
        if (err.code === 'INSUFFICIENT_STOCK' && err.available !== undefined) {
          setErrorMessage(
            `Insufficient stock for ${product.sku}: only ${err.available} unit(s) available.`,
          );
        } else {
          setErrorMessage(err.message);
        }
      } else {
        setErrorMessage('Failed to adjust stock. Please try again.');
      }
    } finally {
      setSaving(false);
    }
  }

  return (
    <div className="modal-backdrop" role="dialog" aria-modal="true" aria-labelledby="adjust-stock-title">
      <div className="modal-card">
        <div className="modal-header">
          <h2 id="adjust-stock-title" className="modal-title">
            Adjust Stock: {product.sku}
          </h2>
          <button type="button" className="btn btn-secondary btn-sm" onClick={onClose} disabled={saving}>
            Close
          </button>
        </div>

        <form onSubmit={handleSubmit}>
          <div className="modal-body">
            <div style={{ fontSize: '0.88rem', color: 'var(--text-secondary)' }}>
              <strong>{product.name}</strong> (Current stock: <strong>{product.stock}</strong>)
            </div>

            {errorMessage && (
              <div className="alert-banner alert-error" role="alert">
                <span>{errorMessage}</span>
              </div>
            )}

            <div className="form-field">
              <label className="form-label" htmlFor="adjust-direction">
                Direction
              </label>
              <select
                id="adjust-direction"
                className="form-input"
                value={moveType}
                onChange={(e) => setMoveType(e.target.value as StockMovementType)}
                disabled={saving}
              >
                <option value="in">Stock In (+)</option>
                <option value="out">Stock Out (-)</option>
              </select>
            </div>

            <div className="form-field">
              <label className="form-label" htmlFor="adjust-qty">
                Quantity
              </label>
              <input
                id="adjust-qty"
                className="form-input"
                type="number"
                min={1}
                step={1}
                value={qtyInput}
                onChange={(e) => setQtyInput(e.target.value)}
                disabled={saving}
              />
            </div>

            <div className="form-field">
              <label className="form-label" htmlFor="adjust-note">
                Note (optional)
              </label>
              <input
                id="adjust-note"
                className="form-input"
                type="text"
                value={note}
                onChange={(e) => setNote(e.target.value)}
                placeholder="e.g. Restock from supplier or damaged goods"
                disabled={saving}
              />
            </div>
          </div>

          <div className="modal-footer">
            <button type="button" className="btn btn-secondary" onClick={onClose} disabled={saving}>
              Cancel
            </button>
            <button type="submit" className="btn btn-primary" disabled={saving}>
              {saving ? 'Saving...' : 'Apply Adjustment'}
            </button>
          </div>
        </form>
      </div>
    </div>
  );
}
