import type { Product } from '../types/api';
import { formatIDR } from '../utils/format';

interface SummaryCardsProps {
  products: Product[];
  totalProducts: number;
  loading: boolean;
}

export function SummaryCards({ products, totalProducts, loading }: SummaryCardsProps) {
  const activeCount = products.filter((p) => p.is_active).length;
  const totalValue = products.reduce((sum, p) => sum + p.price * p.stock, 0);
  const lowStockCount = products.filter((p) => p.stock <= 10).length;

  return (
    <section className="summary-grid" aria-label="Inventory summary">
      <div className="summary-card">
        <span className="summary-label">Total Products</span>
        <span className="summary-value">{loading ? '...' : totalProducts}</span>
      </div>

      <div className="summary-card">
        <span className="summary-label">Active Products</span>
        <span className="summary-value">{loading ? '...' : activeCount}</span>
      </div>

      <div className="summary-card">
        <span className="summary-label">Total Stock Value</span>
        <span className="summary-value">{loading ? '...' : formatIDR(totalValue)}</span>
      </div>

      <div className="summary-card">
        <span className="summary-label">Low Stock (&le; 10)</span>
        <span className={`summary-value ${lowStockCount > 0 ? 'warn' : ''}`}>
          {loading ? '...' : lowStockCount}
        </span>
      </div>
    </section>
  );
}
