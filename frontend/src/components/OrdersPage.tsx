import { useCallback, useEffect, useMemo, useState, type FormEvent } from 'react';
import { ApiError, apiClient } from '../api/client';
import type { Product, SalesOrder } from '../types/api';
import { formatIDR, formatRelativeTime } from '../utils/format';
import { OrderDetail } from './OrderDetail';

interface OrderDraftRow {
  key: number;
  sku: string;
  qtyInput: string;
}

interface InsufficientSkuInfo {
  sku: string;
  available: number;
}

export function OrdersPage() {
  const [products, setProducts] = useState<Product[]>([]);
  const [productsLoading, setProductsLoading] = useState(true);

  const [customer, setCustomer] = useState('');
  const [rows, setRows] = useState<OrderDraftRow[]>([{ key: 1, sku: '', qtyInput: '1' }]);
  const [nextKey, setNextKey] = useState(2);

  const [submitting, setSubmitting] = useState(false);
  const [idempotencyKey, setIdempotencyKey] = useState(() => crypto.randomUUID());
  const [formError, setFormError] = useState<string | null>(null);
  const [insufficientSku, setInsufficientSku] = useState<InsufficientSkuInfo | null>(null);
  const [successMessage, setSuccessMessage] = useState<string | null>(null);

  const [orders, setOrders] = useState<SalesOrder[]>([]);
  const [ordersLoading, setOrdersLoading] = useState(true);
  const [ordersError, setOrdersError] = useState<string | null>(null);
  const [sortOrder, setSortOrder] = useState<'desc' | 'asc'>('desc');

  const [activeOrder, setActiveOrder] = useState<SalesOrder | null>(null);
  const [orderLoading, setOrderLoading] = useState(false);
  const [lookupError, setLookupError] = useState<string | null>(null);

  const loadProducts = useCallback(async () => {
    setProductsLoading(true);
    try {
      const res = await apiClient.listProducts({ page: 1, limit: 100 });
      setProducts(res.data);
      setRows((prev) =>
        prev.map((row, idx) =>
          idx === 0 && row.sku === '' && res.data.length > 0
            ? { ...row, sku: res.data[0].sku }
            : row,
        ),
      );
    } catch {
      // Product list error will be visible if user submits or retries.
    } finally {
      setProductsLoading(false);
    }
  }, []);

  const fetchOrderById = useCallback(async (id: number) => {
    setOrderLoading(true);
    setLookupError(null);
    try {
      const order = await apiClient.getOrder(id);
      setActiveOrder(order);
    } catch (err) {
      setActiveOrder(null);
      if (err instanceof ApiError) {
        setLookupError(err.status === 404 ? `Order #${id} not found.` : err.message);
      } else {
        setLookupError('Failed to load order details.');
      }
    } finally {
      setOrderLoading(false);
    }
  }, []);

  const loadOrders = useCallback(
    async (selectFirstIfEmpty: boolean = false) => {
      setOrdersLoading(true);
      setOrdersError(null);
      try {
        const res = await apiClient.listOrders();
        setOrders(res.data);
        if (selectFirstIfEmpty && res.data.length > 0) {
          const newest = [...res.data].sort((a, b) => b.id - a.id)[0];
          void fetchOrderById(newest.id);
        }
      } catch (err) {
        if (err instanceof ApiError) {
          setOrdersError(err.message);
        } else {
          setOrdersError('Failed to load sales orders.');
        }
      } finally {
        setOrdersLoading(false);
      }
    },
    [fetchOrderById],
  );

  useEffect(() => {
    void loadProducts();
    void loadOrders(true);
  }, [loadProducts, loadOrders]);

  const sortedOrders = useMemo(
    () => [...orders].sort((a, b) => (sortOrder === 'desc' ? b.id - a.id : a.id - b.id)),
    [orders, sortOrder],
  );

  function addRow() {
    const defaultSku = products[0]?.sku ?? '';
    setRows((prev) => [...prev, { key: nextKey, sku: defaultSku, qtyInput: '1' }]);
    setNextKey((k) => k + 1);
    setIdempotencyKey(crypto.randomUUID());
  }

  function removeRow(key: number) {
    setRows((prev) => prev.filter((r) => r.key !== key));
    setIdempotencyKey(crypto.randomUUID());
  }

  function updateRow(key: number, patch: Partial<Pick<OrderDraftRow, 'sku' | 'qtyInput'>>) {
    setInsufficientSku(null);
    setRows((prev) => prev.map((r) => (r.key === key ? { ...r, ...patch } : r)));
    setIdempotencyKey(crypto.randomUUID());
  }

  async function handleCreateOrder(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setFormError(null);
    setInsufficientSku(null);
    setSuccessMessage(null);

    const trimmedCustomer = customer.trim();
    if (!trimmedCustomer) {
      setFormError('Customer name is required.');
      return;
    }
    if (rows.length === 0) {
      setFormError('Add at least one order item.');
      return;
    }

    const itemsPayload: { sku: string; qty: number }[] = [];
    for (let i = 0; i < rows.length; i += 1) {
      const row = rows[i];
      const sku = row.sku.trim();
      if (!sku) {
        setFormError(`Row ${i + 1}: SKU is required.`);
        return;
      }
      const parsedQty = Number(row.qtyInput);
      if (!Number.isInteger(parsedQty) || parsedQty <= 0) {
        setFormError(`Row ${i + 1} (${sku}): quantity must be a positive integer.`);
        return;
      }
      itemsPayload.push({ sku, qty: parsedQty });
    }

    setSubmitting(true);
    try {
      const created = await apiClient.createOrder(
        {
          customer: trimmedCustomer,
          items: itemsPayload,
        },
        idempotencyKey,
      );
      setActiveOrder(created);
      setLookupError(null);
      setCustomer('');
      setRows([{ key: nextKey, sku: products[0]?.sku ?? '', qtyInput: '1' }]);
      setNextKey((k) => k + 1);
      setIdempotencyKey(crypto.randomUUID());
      setSuccessMessage(`Order #${created.id} created (Total: ${formatIDR(created.total)}).`);
      void loadProducts();
      void loadOrders(false);
    } catch (err) {
      if (err instanceof ApiError) {
        if (err.code === 'INSUFFICIENT_STOCK' && err.sku && err.available !== undefined) {
          setInsufficientSku({ sku: err.sku, available: err.available });
          setFormError(
            `Insufficient stock for ${err.sku}: only ${err.available} unit(s) available.`,
          );
        } else {
          setFormError(err.message);
        }
      } else {
        setFormError('Failed to create order. Please try again.');
      }
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <div className="orders-grid">
      <section className="panel" aria-label="Create sales order">
        <div className="panel-header">
          <h2 className="panel-title">Create Sales Order</h2>
          <button
            type="button"
            className="btn btn-secondary btn-sm"
            onClick={addRow}
            disabled={submitting}
          >
            + Add Item
          </button>
        </div>

        <form onSubmit={handleCreateOrder}>
          <div className="panel-body">
            {formError && (
              <div className="alert-banner alert-error" role="alert">
                <span>{formError}</span>
              </div>
            )}

            {successMessage && (
              <div
                className="alert-banner"
                style={{
                  backgroundColor: 'var(--success-bg)',
                  color: 'var(--success-text)',
                  border: '1px solid #bbf7d0',
                }}
                role="status"
              >
                <span>{successMessage}</span>
              </div>
            )}

            <div className="form-field">
              <label className="form-label" htmlFor="order-customer">
                Customer Name
              </label>
              <input
                id="order-customer"
                className="form-input"
                type="text"
                value={customer}
                onChange={(e) => {
                  setCustomer(e.target.value);
                  setIdempotencyKey(crypto.randomUUID());
                }}
                placeholder="e.g. Acme Logistics Ltd."
                disabled={submitting}
              />
            </div>

            <div className="form-field">
              <span className="form-label">Order Items</span>
              <div style={{ display: 'flex', flexDirection: 'column', gap: '0.55rem' }}>
                {rows.map((row) => {
                  const isRowFailed =
                    insufficientSku !== null && insufficientSku.sku === row.sku.trim();

                  return (
                    <div
                      key={row.key}
                      className={`order-item-row ${isRowFailed ? 'row-error' : ''}`}
                    >
                      {products.length > 0 ? (
                        <select
                          className="form-input"
                          value={row.sku}
                          onChange={(e) => updateRow(row.key, { sku: e.target.value })}
                          disabled={submitting || productsLoading}
                          aria-label="Product SKU"
                        >
                          {products.map((p) => (
                            <option key={p.id} value={p.sku}>
                              {p.sku} - {p.name}
                            </option>
                          ))}
                        </select>
                      ) : (
                        <input
                          className="form-input"
                          type="text"
                          value={row.sku}
                          onChange={(e) => updateRow(row.key, { sku: e.target.value })}
                          placeholder="SKU (e.g. SKU-001)"
                          disabled={submitting}
                        />
                      )}

                      <input
                        className="form-input"
                        type="number"
                        min={1}
                        step={1}
                        value={row.qtyInput}
                        onChange={(e) => updateRow(row.key, { qtyInput: e.target.value })}
                        disabled={submitting}
                        aria-label="Quantity"
                      />

                      <button
                        type="button"
                        className="btn btn-secondary btn-sm"
                        onClick={() => removeRow(row.key)}
                        disabled={submitting || rows.length <= 1}
                      >
                        Remove
                      </button>

                      {isRowFailed && insufficientSku && (
                        <div className="order-item-error-hint">
                          Failed SKU {insufficientSku.sku}: only {insufficientSku.available} available
                        </div>
                      )}
                    </div>
                  );
                })}
              </div>
            </div>

            <div style={{ display: 'flex', justifyContent: 'flex-end' }}>
              <button type="submit" className="btn btn-primary" disabled={submitting}>
                {submitting ? 'Submitting Order...' : 'Create Order'}
              </button>
            </div>
          </div>
        </form>
      </section>

      <section className="panel" aria-label="Sales orders list">
        <div className="panel-header">
          <h2 className="panel-title">Sales Orders History</h2>
          <div style={{ display: 'flex', gap: '0.45rem', alignItems: 'center' }}>
            <button
              type="button"
              className="btn btn-secondary btn-sm"
              onClick={() => setSortOrder((prev) => (prev === 'desc' ? 'asc' : 'desc'))}
              disabled={ordersLoading}
            >
              {sortOrder === 'desc' ? 'Sort: Desc' : 'Sort: Asc'}
            </button>
            <button
              type="button"
              className="btn btn-secondary btn-sm"
              onClick={() => void loadOrders(false)}
              disabled={ordersLoading}
            >
              Refresh
            </button>
          </div>
        </div>

        {ordersLoading ? (
          <div className="state-box" role="status">
            <span>Loading sales orders...</span>
          </div>
        ) : ordersError ? (
          <div className="state-box" role="alert">
            <span>{ordersError}</span>
            <button
              type="button"
              className="btn btn-secondary btn-sm"
              onClick={() => void loadOrders(false)}
            >
              Retry
            </button>
          </div>
        ) : orders.length === 0 ? (
          <div className="state-box">
            <span>No sales orders recorded yet.</span>
          </div>
        ) : (
          <div className="table-wrap">
            <table className="data-table">
              <thead>
                <tr>
                  <th>Order</th>
                  <th>Customer</th>
                  <th>Status</th>
                  <th>Total</th>
                  <th>Created</th>
                  <th>Action</th>
                </tr>
              </thead>
              <tbody>
                {sortedOrders.map((order) => {
                  const isSelected = activeOrder?.id === order.id;
                  return (
                    <tr
                      key={order.id}
                      className={`order-row-clickable ${isSelected ? 'order-row-selected' : ''}`}
                      onClick={() => void fetchOrderById(order.id)}
                    >
                      <td>
                        <span className="sku-code">#{order.id}</span>
                      </td>
                      <td>{order.customer}</td>
                      <td>
                        <span
                          className={`badge ${order.status === 'CREATED' ? 'badge-active' : 'badge-inactive'}`}
                        >
                          {order.status}
                        </span>
                      </td>
                      <td style={{ fontVariantNumeric: 'tabular-nums', whiteSpace: 'nowrap' }}>
                        {formatIDR(order.total)}
                      </td>
                      <td title={new Date(order.created_at).toLocaleString()}>
                        {formatRelativeTime(order.created_at)}
                      </td>
                      <td>
                        <button
                          type="button"
                          className={`btn btn-sm ${isSelected ? 'btn-primary' : 'btn-secondary'}`}
                          onClick={(e) => {
                            e.stopPropagation();
                            void fetchOrderById(order.id);
                          }}
                        >
                          {isSelected ? 'Viewing' : 'View'}
                        </button>
                      </td>
                    </tr>
                  );
                })}
              </tbody>
            </table>
          </div>
        )}
      </section>

      <section className="panel" aria-label="Order detail">
        <div className="panel-header">
          <h2 className="panel-title">
            {activeOrder ? `Order Detail (#${activeOrder.id})` : 'Order Detail'}
          </h2>
        </div>

        <div className="panel-body">
          <OrderDetail
            order={activeOrder}
            loading={orderLoading}
            lookupError={lookupError}
            onOrderUpdated={(updated) => {
              setActiveOrder(updated);
              void loadProducts();
              void loadOrders(false);
            }}
          />
        </div>
      </section>
    </div>
  );
}
