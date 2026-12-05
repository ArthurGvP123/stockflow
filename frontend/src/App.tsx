import { useState } from 'react';
import { OrdersPage } from './components/OrdersPage';
import { ProductsPage } from './components/ProductsPage';

type ActiveTab = 'products' | 'orders';

export function App() {
  const [activeTab, setActiveTab] = useState<ActiveTab>('products');

  return (
    <div className="app-shell">
      <header className="topbar">
        <div className="topbar-inner">
          <div className="brand">
            <h1 className="brand-title">StockFlow</h1>
            <span className="brand-subtitle">Warehouse Inventory &amp; Sales</span>
          </div>

          <nav className="nav-tabs" aria-label="Main navigation">
            <button
              type="button"
              className={`nav-tab ${activeTab === 'products' ? 'active' : ''}`}
              onClick={() => setActiveTab('products')}
            >
              Products
            </button>
            <button
              type="button"
              className={`nav-tab ${activeTab === 'orders' ? 'active' : ''}`}
              onClick={() => setActiveTab('orders')}
            >
              Sales Orders
            </button>
          </nav>
        </div>
      </header>

      <main className="main-content">
        {activeTab === 'products' ? <ProductsPage /> : <OrdersPage />}
      </main>
    </div>
  );
}

export default App;
