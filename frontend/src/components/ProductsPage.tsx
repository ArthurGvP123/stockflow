import { useCallback, useEffect, useMemo, useState } from 'react';
import { ApiError, apiClient } from '../api/client';
import { useDebounce } from '../hooks/useDebounce';
import type { Product } from '../types/api';
import { formatIDR, formatRelativeTime } from '../utils/format';
import { AdjustStockModal } from './AdjustStockModal';
import { ProductFormModal } from './ProductFormModal';
import { StockMovementsModal } from './StockMovementsModal';
import { SummaryCards } from './SummaryCards';

type ProductFilter = 'all' | 'active' | 'inactive' | 'low';

const PAGE_LIMIT = 10;

export function ProductsPage() {
  const [searchInput, setSearchInput] = useState('');
  const debouncedSearch = useDebounce(searchInput, 300);
  const [filter, setFilter] = useState<ProductFilter>('all');
  const [page, setPage] = useState(1);

  const [products, setProducts] = useState<Product[]>([]);
  const [total, setTotal] = useState(0);
  const [loading, setLoading] = useState(true);
  const [loadError, setLoadError] = useState<string | null>(null);

  const [summaryProducts, setSummaryProducts] = useState<Product[]>([]);
  const [summaryTotal, setSummaryTotal] = useState(0);
  const [summaryLoading, setSummaryLoading] = useState(true);

  const [actionError, setActionError] = useState<string | null>(null);
  const [modalOpen, setModalOpen] = useState(false);
  const [editingProduct, setEditingProduct] = useState<Product | null>(null);
  const [adjustingProduct, setAdjustingProduct] = useState<Product | null>(null);
  const [historyProduct, setHistoryProduct] = useState<Product | null>(null);
  const [deletingProduct, setDeletingProduct] = useState<Product | null>(null);
  const [deletingBusy, setDeletingBusy] = useState(false);

  const fetchSummary = useCallback(async () => {
    setSummaryLoading(true);
    try {
      const res = await apiClient.listProducts({ page: 1, limit: 100 });
      setSummaryProducts(res.data);
      setSummaryTotal(res.total);
    } catch {
      // Summary failure is surfaced alongside main table fetch if backend is down.
    } finally {
      setSummaryLoading(false);
    }
  }, []);

  const fetchProducts = useCallback(async () => {
    setLoading(true);
    setLoadError(null);
    try {
      const effectiveLimit = filter === 'all' ? PAGE_LIMIT : 100;
      const effectivePage = filter === 'all' ? page : 1;
      const res = await apiClient.listProducts({
        search: debouncedSearch.trim(),
        page: effectivePage,
        limit: effectiveLimit,
      });
      setProducts(res.data);
      setTotal(res.total);
    } catch (err) {
      if (err instanceof ApiError) {
        setLoadError(err.message);
      } else {
        setLoadError('Unable to reach the server. Please check if the backend is running.');
      }
    } finally {
      setLoading(false);
    }
  }, [debouncedSearch, filter, page]);

  useEffect(() => {
    void fetchProducts();
  }, [fetchProducts]);

  useEffect(() => {
    void fetchSummary();
  }, [fetchSummary]);

  const visibleProducts = useMemo(() => {
    switch (filter) {
      case 'active':
        return products.filter((p) => p.is_active);
      case 'inactive':
        return products.filter((p) => !p.is_active);
      case 'low':
        return products.filter((p) => p.stock <= 10);
      default:
        return products;
    }
  }, [products, filter]);

  const totalPages = Math.max(1, Math.ceil(total / PAGE_LIMIT));

  function handleSearchChange(value: string) {
    setSearchInput(value);
    setPage(1);
  }

  function handleFilterChange(nextFilter: ProductFilter) {
    setFilter(nextFilter);
    setPage(1);
  }

  function handleResetFilters() {
    setSearchInput('');
    setFilter('all');
    setPage(1);
  }

  function openCreateModal() {
    setActionError(null);
    setEditingProduct(null);
    setModalOpen(true);
  }

  function openEditModal(product: Product) {
    setActionError(null);
    setEditingProduct(product);
    setModalOpen(true);
  }

  function handleSaved() {
    setModalOpen(false);
    setEditingProduct(null);
    void fetchProducts();
    void fetchSummary();
  }

  async function confirmDelete() {
    if (!deletingProduct) {
      return;
    }
    setDeletingBusy(true);
    setActionError(null);
    try {
      await apiClient.deleteProduct(deletingProduct.id);
      setDeletingProduct(null);
      void fetchProducts();
      void fetchSummary();
    } catch (err) {
      setDeletingProduct(null);
      if (err instanceof ApiError) {
        if (err.code === 'PRODUCT_HAS_HISTORY') {
          setActionError(
            `Cannot delete ${deletingProduct.sku}: product has stock movement history.`,
          );
        } else {
          setActionError(err.message);
        }
      } else {
        setActionError('Failed to delete product.');
      }
    } finally {
      setDeletingBusy(false);
    }
  }

  return (
    <>
      <SummaryCards
        products={summaryProducts}
        totalProducts={summaryTotal}
        loading={summaryLoading}
      />

      {actionError && (
        <div className="alert-banner alert-error" role="alert">
          <span>{actionError}</span>
          <button
            type="button"
            className="btn btn-secondary btn-sm"
            onClick={() => setActionError(null)}
          >
            Dismiss
          </button>
        </div>
      )}

      <section className="panel" aria-label="Products catalog">
        <div className="toolbar">
          <div className="toolbar-left">
            <input
              type="search"
              className="search-input"
              placeholder="Search by SKU or product name..."
              value={searchInput}
              onChange={(e) => handleSearchChange(e.target.value)}
              aria-label="Search products"
            />

            <div className="filter-group" role="group" aria-label="Filter products">
              {(
                [
                  ['all', 'All'],
                  ['active', 'Active'],
                  ['inactive', 'Inactive'],
                  ['low', 'Low stock <= 10'],
                ] as const
              ).map(([key, label]) => (
                <button
                  key={key}
                  type="button"
                  className={`filter-pill ${filter === key ? 'active' : ''}`}
                  onClick={() => handleFilterChange(key)}
                >
                  {label}
                </button>
              ))}
            </div>
          </div>

          <button type="button" className="btn btn-primary" onClick={openCreateModal}>
            + Add Product
          </button>
        </div>

        {loading ? (
          <div className="table-wrap" role="status" aria-label="Loading products">
            <table className="data-table">
              <thead>
                <tr>
                  <th>SKU</th>
                  <th>Name</th>
                  <th className="left-num-col">Price</th>
                  <th className="left-num-col">Stock</th>
                  <th>Status</th>
                  <th>Last Movement</th>
                  <th>Actions</th>
                </tr>
              </thead>
              <tbody>
                {[1, 2, 3, 4, 5, 6].map((row) => (
                  <tr key={row}>
                    <td>
                      <span className="skeleton-bar" style={{ width: '72px' }} />
                    </td>
                    <td>
                      <span className="skeleton-bar" style={{ width: '180px' }} />
                    </td>
                    <td>
                      <span className="skeleton-bar" style={{ width: '88px' }} />
                    </td>
                    <td>
                      <span className="skeleton-bar" style={{ width: '36px' }} />
                    </td>
                    <td>
                      <span className="skeleton-bar" style={{ width: '62px' }} />
                    </td>
                    <td>
                      <span className="skeleton-bar" style={{ width: '68px' }} />
                    </td>
                    <td>
                      <span className="skeleton-bar" style={{ width: '160px' }} />
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        ) : loadError ? (
          <div className="state-box" role="alert">
            <span>{loadError}</span>
            <button type="button" className="btn btn-secondary" onClick={() => void fetchProducts()}>
              Retry
            </button>
          </div>
        ) : visibleProducts.length === 0 ? (
          <div className="state-box">
            <span>No products match your current search or filter.</span>
            {(searchInput !== '' || filter !== 'all') && (
              <button type="button" className="btn btn-secondary" onClick={handleResetFilters}>
                Reset Filters
              </button>
            )}
          </div>
        ) : (
          <>
            <div className="table-wrap">
              <table className="data-table">
                <thead>
                  <tr>
                    <th>SKU</th>
                    <th>Name</th>
                    <th className="left-num-col">Price</th>
                    <th className="left-num-col">Stock</th>
                    <th>Status</th>
                    <th>Last Movement</th>
                    <th>Actions</th>
                  </tr>
                </thead>
                <tbody>
                  {visibleProducts.map((product) => (
                    <tr key={product.id}>
                      <td>
                        <span className="sku-code">{product.sku}</span>
                      </td>
                      <td>{product.name}</td>
                      <td className="left-num-col">{formatIDR(product.price)}</td>
                      <td className={`left-num-col ${product.stock <= 10 ? 'stock-low' : ''}`}>
                        {product.stock}
                      </td>
                      <td>
                        <span
                          className={`badge ${product.is_active ? 'badge-active' : 'badge-inactive'}`}
                        >
                          {product.is_active ? 'Active' : 'Inactive'}
                        </span>
                      </td>
                      <td>{formatRelativeTime(product.last_movement_at)}</td>
                      <td>
                        <div className="actions-cell">
                          <button
                            type="button"
                            className="btn btn-secondary btn-sm"
                            onClick={() => {
                              setActionError(null);
                              setAdjustingProduct(product);
                            }}
                          >
                            Adjust
                          </button>
                          <button
                            type="button"
                            className="btn btn-secondary btn-sm"
                            onClick={() => {
                              setActionError(null);
                              setHistoryProduct(product);
                            }}
                          >
                            History
                          </button>
                          <button
                            type="button"
                            className="btn btn-secondary btn-sm"
                            onClick={() => openEditModal(product)}
                          >
                            Edit
                          </button>
                          <button
                            type="button"
                            className="btn btn-danger btn-sm"
                            onClick={() => {
                              setActionError(null);
                              setDeletingProduct(product);
                            }}
                          >
                            Delete
                          </button>
                        </div>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>

            {filter === 'all' && (
              <div className="pagination-bar">
                <span>
                  Page {page} of {totalPages} ({total} products)
                </span>
                <div className="pagination-controls">
                  <button
                    type="button"
                    className="btn btn-secondary btn-sm"
                    disabled={page <= 1}
                    onClick={() => setPage((prev) => Math.max(1, prev - 1))}
                  >
                    Previous
                  </button>
                  <button
                    type="button"
                    className="btn btn-secondary btn-sm"
                    disabled={page >= totalPages}
                    onClick={() => setPage((prev) => Math.min(totalPages, prev + 1))}
                  >
                    Next
                  </button>
                </div>
              </div>
            )}
          </>
        )}
      </section>

      {modalOpen && (
        <ProductFormModal
          product={editingProduct}
          onClose={() => {
            setModalOpen(false);
            setEditingProduct(null);
          }}
          onSaved={handleSaved}
        />
      )}

      {adjustingProduct && (
        <AdjustStockModal
          product={adjustingProduct}
          onClose={() => setAdjustingProduct(null)}
          onAdjusted={() => {
            setAdjustingProduct(null);
            void fetchProducts();
            void fetchSummary();
          }}
        />
      )}

      {historyProduct && (
        <StockMovementsModal
          product={historyProduct}
          onClose={() => setHistoryProduct(null)}
        />
      )}

      {deletingProduct && (
        <div className="modal-backdrop" role="dialog" aria-modal="true" aria-labelledby="delete-title">
          <div className="modal-card">
            <div className="modal-header">
              <h2 id="delete-title" className="modal-title">
                Delete Product
              </h2>
            </div>
            <div className="modal-body">
              <p style={{ margin: 0 }}>
                Delete <strong>{deletingProduct.name}</strong> ({deletingProduct.sku})? Products with
                existing stock movement history cannot be deleted.
              </p>
            </div>
            <div className="modal-footer">
              <button
                type="button"
                className="btn btn-secondary"
                onClick={() => setDeletingProduct(null)}
                disabled={deletingBusy}
              >
                Cancel
              </button>
              <button
                type="button"
                className="btn btn-danger"
                onClick={() => void confirmDelete()}
                disabled={deletingBusy}
              >
                {deletingBusy ? 'Deleting...' : 'Delete'}
              </button>
            </div>
          </div>
        </div>
      )}
    </>
  );
}
