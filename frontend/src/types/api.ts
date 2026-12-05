export type StockMovementType = 'in' | 'out';

export type OrderStatus = 'CREATED' | 'CANCELLED';

export interface Product {
  id: number;
  sku: string;
  name: string;
  price: number;
  stock: number;
  is_active: boolean;
  created_at: string;
  last_movement_at: string | null;
}

export interface ProductListResponse {
  data: Product[];
  page: number;
  limit: number;
  total: number;
}

export interface CreateProductPayload {
  sku: string;
  name: string;
  price: number;
  stock?: number;
  is_active?: boolean;
}

export interface UpdateProductPayload {
  sku: string;
  name: string;
  price: number;
  is_active?: boolean;
}

export interface AdjustStockPayload {
  type: StockMovementType;
  qty: number;
  note?: string;
}

export interface StockMovement {
  id: number;
  product_id: number;
  type: StockMovementType;
  qty: number;
  note: string | null;
  created_at: string;
}

export interface StockMovementListResponse {
  data: StockMovement[];
}

export interface CreateOrderItemPayload {
  sku: string;
  qty: number;
}

export interface CreateOrderPayload {
  customer: string;
  items: CreateOrderItemPayload[];
}

export interface SalesOrderItem {
  id: number;
  order_id: number;
  sku: string;
  qty: number;
  unit_price: number;
}

export interface SalesOrder {
  id: number;
  customer: string;
  status: OrderStatus;
  total: number;
  created_at: string;
  cancelled_at: string | null;
  items: SalesOrderItem[];
}

export interface SalesOrderListResponse {
  data: SalesOrder[];
}

export interface ApiErrorDetail {
  code: string;
  sku?: string;
  available?: number;
  message?: string;
}

export interface ApiErrorEnvelope {
  error: ApiErrorDetail;
}
