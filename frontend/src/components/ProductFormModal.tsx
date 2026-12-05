import { useState, type FormEvent } from 'react';
import { ApiError, apiClient } from '../api/client';
import type { Product } from '../types/api';
import { formatDigitsWithDots, parseFormattedInt } from '../utils/format';

interface ProductFormModalProps {
  product: Product | null;
  onClose: () => void;
  onSaved: () => void;
}

export function ProductFormModal({ product, onClose, onSaved }: ProductFormModalProps) {
  const isEdit = product !== null;

  const [sku, setSku] = useState(product?.sku ?? '');
  const [name, setName] = useState(product?.name ?? '');
  const [priceInput, setPriceInput] = useState(
    product ? formatDigitsWithDots(String(product.price)) : '',
  );
  const [stockInput, setStockInput] = useState(product ? String(product.stock) : '0');
  const [isActive, setIsActive] = useState(product?.is_active ?? true);
  const [errorMessage, setErrorMessage] = useState<string | null>(null);
  const [saving, setSaving] = useState(false);

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setErrorMessage(null);

    const trimmedSku = sku.trim();
    const trimmedName = name.trim();
    if (!trimmedSku) {
      setErrorMessage('SKU is required.');
      return;
    }
    if (!trimmedName) {
      setErrorMessage('Product name is required.');
      return;
    }

    const parsedPrice = parseFormattedInt(priceInput);
    if (parsedPrice === null || !Number.isInteger(parsedPrice) || parsedPrice < 0) {
      setErrorMessage('Price must be a non-negative integer (IDR).');
      return;
    }

    let parsedStock = 0;
    if (!isEdit) {
      parsedStock = Number(stockInput);
      if (!Number.isInteger(parsedStock) || parsedStock < 0) {
        setErrorMessage('Initial stock must be a non-negative integer.');
        return;
      }
    }

    setSaving(true);
    try {
      if (isEdit) {
        await apiClient.updateProduct(product.id, {
          sku: trimmedSku,
          name: trimmedName,
          price: parsedPrice,
          is_active: isActive,
        });
      } else {
        await apiClient.createProduct({
          sku: trimmedSku,
          name: trimmedName,
          price: parsedPrice,
          stock: parsedStock,
          is_active: isActive,
        });
      }
      onSaved();
    } catch (err) {
      if (err instanceof ApiError) {
        setErrorMessage(err.message);
      } else {
        setErrorMessage('Failed to save product. Please try again.');
      }
    } finally {
      setSaving(false);
    }
  }

  return (
    <div className="modal-backdrop" role="dialog" aria-modal="true" aria-labelledby="product-modal-title">
      <div className="modal-card">
        <div className="modal-header">
          <h2 id="product-modal-title" className="modal-title">
            {isEdit ? 'Edit Product' : 'Add Product'}
          </h2>
          <button type="button" className="btn btn-secondary btn-sm" onClick={onClose} disabled={saving}>
            Close
          </button>
        </div>

        <form onSubmit={handleSubmit}>
          <div className="modal-body">
            {errorMessage && (
              <div className="alert-banner alert-error" role="alert">
                <span>{errorMessage}</span>
              </div>
            )}

            <div className="form-field">
              <label className="form-label" htmlFor="product-sku">
                SKU
              </label>
              <input
                id="product-sku"
                className="form-input"
                type="text"
                value={sku}
                onChange={(e) => setSku(e.target.value)}
                placeholder="e.g. SKU-015"
                disabled={saving}
              />
            </div>

            <div className="form-field">
              <label className="form-label" htmlFor="product-name">
                Product Name
              </label>
              <input
                id="product-name"
                className="form-input"
                type="text"
                value={name}
                onChange={(e) => setName(e.target.value)}
                placeholder="e.g. Brown Packing Tape 48mm"
                disabled={saving}
              />
            </div>

            <div className="form-field">
              <label className="form-label" htmlFor="product-price">
                Price (IDR)
              </label>
              <input
                id="product-price"
                className="form-input"
                type="text"
                inputMode="numeric"
                value={priceInput}
                onChange={(e) => setPriceInput(formatDigitsWithDots(e.target.value))}
                placeholder="e.g. 1.000.000"
                disabled={saving}
              />
            </div>

            {!isEdit && (
              <div className="form-field">
                <label className="form-label" htmlFor="product-stock">
                  Initial Stock
                </label>
                <input
                  id="product-stock"
                  className="form-input"
                  type="number"
                  min={0}
                  step={1}
                  value={stockInput}
                  onChange={(e) => setStockInput(e.target.value)}
                  disabled={saving}
                />
              </div>
            )}

            <label className="checkbox-row">
              <input
                type="checkbox"
                checked={isActive}
                onChange={(e) => setIsActive(e.target.checked)}
                disabled={saving}
              />
              <span>Active product</span>
            </label>
          </div>

          <div className="modal-footer">
            <button type="button" className="btn btn-secondary" onClick={onClose} disabled={saving}>
              Cancel
            </button>
            <button type="submit" className="btn btn-primary" disabled={saving}>
              {saving ? 'Saving...' : isEdit ? 'Save Changes' : 'Create Product'}
            </button>
          </div>
        </form>
      </div>
    </div>
  );
}
